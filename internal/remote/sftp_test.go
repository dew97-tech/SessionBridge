package remote

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
)

func startMockSFTPServer(t *testing.T, rootDir, wantUser, wantPass string) (string, int) {
	t.Helper()
	hostKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}

	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == wantUser && string(pass) == wantPass {
				return nil, nil
			}
			return nil, fmt.Errorf("bad credentials")
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(nc net.Conn) {
				defer nc.Close()
				_, chans, reqs, err := ssh.NewServerConn(nc, srvCfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for ch := range chans {
					if ch.ChannelType() != "session" {
						_ = ch.Reject(ssh.UnknownChannelType, "only session")
						continue
					}
					channel, requests, err := ch.Accept()
					if err != nil {
						continue
					}
					go func(in <-chan *ssh.Request) {
						for req := range in {
							ok := req.Type == "subsystem" && len(req.Payload) >= 4 && string(req.Payload[4:]) == "sftp"
							if req.WantReply {
								_ = req.Reply(ok, nil)
							}
							if ok {
								srv, err := sftp.NewServer(channel, sftp.WithServerWorkingDirectory(rootDir))
								if err == nil {
									_ = srv.Serve()
									_ = srv.Close()
								}
								return
							}
						}
					}(requests)
				}
			}(conn)
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return host, port
}

func TestSFTPUploadListDownloadAndDelete(t *testing.T) {
	remoteRoot := t.TempDir()
	host, port := startMockSFTPServer(t, remoteRoot, "david", "hosttier-pw")

	localStage := t.TempDir()
	p := filepath.Join(localStage, "p", "r", "hello.txt")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte("hello hosttier"), 0o644)
	sz, h, _ := archive.HashFile(p)
	m := &archive.Manifest{
		Format:     archive.Format,
		CreatedUTC: time.Now().UTC(),
		Host:       "winbox",
		OS:         "windows",
		Files:      []archive.FileEntry{{Path: "p/r/hello.txt", Size: sz, SHA256: h, Kind: archive.KindFile, ModTime: time.Now().UTC()}},
	}
	archDir := t.TempDir()
	archPath := filepath.Join(archDir, "test-archive"+archive.Ext)
	if err := archive.Write(archPath, localStage, m); err != nil {
		t.Fatal(err)
	}

	knownHosts := filepath.Join(t.TempDir(), "known_hosts")
	remoteSubdir := filepath.ToSlash(filepath.Join(remoteRoot, "shared"))
	c, err := NewClient(config.RemoteConfig{
		Enabled:   true,
		Provider:  "HOSTTIER",
		Protocol:  "sftp",
		Host:      host,
		Port:      port,
		User:      "david",
		Auth:      "password",
		RemoteDir: remoteSubdir,
		Encrypt:   true,
	}, config.Secrets{RemotePassword: "hosttier-pw", ArchivePassphrase: "vpc-pass"}, knownHosts)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	tr, err := c.TestConnection(ctx)
	if err != nil || !tr.Writable || tr.Fingerprint == "" {
		t.Fatalf("TestConnection failed: %+v %v", tr, err)
	}

	if _, err := c.Upload(ctx, archPath, nil); err != nil {
		t.Fatal(err)
	}

	cacheDir := t.TempDir()
	list, err := c.List(ctx, cacheDir)
	if err != nil || len(list) != 1 || !list[0].Encrypted || list[0].Manifest == nil {
		t.Fatalf("List unexpected: %+v %v", list, err)
	}

	gotPath, err := c.Download(ctx, list[0].Name, cacheDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	gotM, err := archive.Verify(gotPath)
	if err != nil || len(gotM.Files) != 1 {
		t.Fatalf("downloaded verify failed: %v", err)
	}

	if err := c.Delete(ctx, list[0].Name); err != nil {
		t.Fatal(err)
	}
	list2, err := c.List(ctx, cacheDir)
	if err != nil || len(list2) != 0 {
		t.Fatalf("expected empty after delete, got %+v %v", list2, err)
	}
	_ = io.EOF
}

func TestValidateRemoteNameRejectsTraversal(t *testing.T) {
	c, err := NewClient(config.RemoteConfig{
		Host:      "127.0.0.1",
		Port:      22,
		User:      "david",
		RemoteDir: "/backups/sessionbridge",
	}, config.Secrets{RemotePassword: "pw"}, "")
	if err != nil {
		t.Fatal(err)
	}
	badNames := []string{"", ".", "..", "../evil.tar.zst", "sub/file.tar.zst", `sub\file.tar.zst`, "bad\x00.tar.zst"}
	ctx := context.Background()
	cacheDir := t.TempDir()
	for _, name := range badNames {
		if _, err := c.Download(ctx, name, cacheDir, nil); err == nil {
			t.Errorf("Download accepted invalid remote name %q", name)
		}
		if err := c.Delete(ctx, name); err == nil {
			t.Errorf("Delete accepted invalid remote name %q", name)
		}
	}
}

func TestSFTPSharedPathMapRoundTrip(t *testing.T) {
	remoteRoot := t.TempDir()
	host, port := startMockSFTPServer(t, remoteRoot, "david", "hosttier-pw")
	knownHosts := filepath.Join(t.TempDir(), "known_hosts")
	c, err := NewClient(config.RemoteConfig{
		Enabled:   true,
		Provider:  "HOSTTIER",
		Protocol:  "sftp",
		Host:      host,
		Port:      port,
		User:      "david",
		Auth:      "password",
		RemoteDir: filepath.ToSlash(filepath.Join(remoteRoot, "shared")),
	}, config.Secrets{RemotePassword: "hosttier-pw"}, knownHosts)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pm0, err := c.ReadPathMap(ctx)
	if err != nil || pm0 != nil {
		t.Fatalf("expected nil,nil on missing shared-pathmap.json, got %+v %v", pm0, err)
	}
	want := pathmap.Map{
		{Windows: `C:\Users\David\Projects\App`, Linux: "/home/david/Documents/projects/App"},
	}
	if err := c.WritePathMap(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := c.ReadPathMap(ctx)
	if err != nil || len(got) != 1 || got[0] != want[0] {
		t.Fatalf("ReadPathMap got %+v (err=%v), want %+v", got, err, want)
	}
}

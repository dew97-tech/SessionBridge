package remote

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	if tr.ClockAhead > 2 || tr.ClockAhead < -2 {
		t.Fatalf("same clock, but ClockAhead = %d", tr.ClockAhead)
	}
	localNow = func() time.Time { return time.Now().Add(-time.Hour) }
	defer func() { localNow = time.Now }()
	if tr, err := c.TestConnection(ctx); err != nil || tr.ClockAhead > -3590 || tr.ClockAhead < -3610 {
		t.Fatalf("clock an hour behind not noticed: %+v %v", tr, err)
	}

	if _, err := c.Upload(ctx, archPath, nil); err != nil {
		t.Fatal(err)
	}

	names, err := os.ReadDir(remoteSubdir)
	if err != nil || len(names) != 2 {
		t.Fatalf("server folder: %v %v", names, err)
	}
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(remoteSubdir, n.Name()))
		if err != nil || strings.Contains(string(b), "winbox") || strings.Contains(string(b), "hello.txt") {
			t.Fatalf("%s is readable on the server (err=%v)", n.Name(), err)
		}
		if st, _ := n.Info(); runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode %v", n.Name(), st.Mode())
		}
	}
	wrong := *c
	wrong.secrets.ArchivePassphrase = "other"
	if l, err := wrong.List(ctx, t.TempDir()); err != nil || len(l) != 1 || !l[0].Locked || l[0].Manifest != nil {
		t.Fatalf("wrong passphrase: %+v %v", l, err)
	}
	if _, err := c.Upload(ctx, archPath, nil); err != nil {
		t.Fatalf("upload over an existing archive: %v", err)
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
	pm0, _, err := c.ReadPathMap(ctx)
	if err != nil || pm0 != nil {
		t.Fatalf("expected nil,nil on missing shared-pathmap.json, got %+v %v", pm0, err)
	}
	want := pathmap.Map{
		{Windows: `C:\Users\David\Projects\App`, Linux: "/home/david/Documents/projects/App"},
	}
	if err := c.WritePathMap(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, stale, err := c.ReadPathMap(ctx)
	if err != nil || stale || len(got) != 1 || got[0] != want[0] {
		t.Fatalf("ReadPathMap got %+v (stale=%v err=%v), want %+v", got, stale, err, want)
	}

	// Turning encryption on: the plain copy still reads, is reported as stale, and is unreadable once rewritten.
	c.cfg.Encrypt, c.secrets.ArchivePassphrase = true, "vpc-pass"
	if got, stale, err := c.ReadPathMap(ctx); err != nil || !stale || len(got) != 1 {
		t.Fatalf("plain copy with encryption on: %+v stale=%v err=%v", got, stale, err)
	}
	if err := c.WritePathMap(ctx, want); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(remoteRoot, "shared", SharedPathMapName))
	if err != nil || strings.Contains(string(b), "David") || strings.Contains(string(b), "linux") {
		t.Fatalf("path map is readable on the server (err=%v): %q", err, b)
	}
	if got, stale, err := c.ReadPathMap(ctx); err != nil || stale || len(got) != 1 || got[0] != want[0] {
		t.Fatalf("encrypted path map: %+v stale=%v err=%v", got, stale, err)
	}
	c.secrets.ArchivePassphrase = "other"
	if _, _, err := c.ReadPathMap(ctx); err == nil {
		t.Fatal("wrong passphrase opened the path map")
	}
}

func TestValidateRemoteDir(t *testing.T) {
	for _, bad := range []string{"", "/", "relative/dir", "/a/../b", "/..", "/a/b/..", `/bad\path`} {
		if got, err := validateRemoteDir(bad); err == nil {
			t.Errorf("accepted %q as %q", bad, got)
		}
	}
	for in, want := range map[string]string{"/srv/chats/": "/srv/chats", " /srv//chats ": "/srv/chats", "/srv/a..b": "/srv/a..b"} {
		if got, err := validateRemoteDir(in); err != nil || got != want {
			t.Errorf("validateRemoteDir(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestSFTPRenameDir(t *testing.T) {
	remoteRoot := t.TempDir()
	host, port := startMockSFTPServer(t, remoteRoot, "david", "hosttier-pw")
	knownHosts := filepath.Join(t.TempDir(), "known_hosts")
	oldDir := filepath.ToSlash(filepath.Join(remoteRoot, "old-backups"))
	newDir := filepath.ToSlash(filepath.Join(remoteRoot, "SessionBridge"))

	if err := os.MkdirAll(oldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "keep.txt"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}

	c, err := NewClient(config.RemoteConfig{
		Enabled:   true,
		Provider:  "HOSTTIER",
		Protocol:  "sftp",
		Host:      host,
		Port:      port,
		User:      "david",
		Auth:      "password",
		RemoteDir: oldDir,
	}, config.Secrets{RemotePassword: "hosttier-pw"}, knownHosts)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// Invalid paths rejected before dial.
	for _, bad := range []string{"", "/", "relative/dir", `/a/../b`, `/bad\path`} {
		if _, err := c.RenameDir(ctx, bad); err == nil {
			t.Errorf("RenameDir accepted invalid path %q", bad)
		}
	}

	renamed, err := c.RenameDir(ctx, newDir)
	if err != nil || renamed != newDir {
		t.Fatalf("RenameDir failed: %q %v", renamed, err)
	}
	if _, err := os.Stat(filepath.Join(newDir, "keep.txt")); err != nil {
		t.Fatalf("expected contents preserved in renamed dir: %v", err)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Fatalf("expected old dir %s moved away", oldDir)
	}

	// Collision check: renaming old (missing) -> existing newDir fails cleanly.
	if _, err := c.RenameDir(ctx, newDir); err == nil {
		t.Fatal("expected error when target folder already exists")
	}

	// Creating fresh folder when previous RemoteDir doesn't exist yet.
	freshDir := filepath.ToSlash(filepath.Join(remoteRoot, "BrandNew"))
	c.cfg.RemoteDir = filepath.ToSlash(filepath.Join(remoteRoot, "nonexistent"))
	if _, err := c.RenameDir(ctx, freshDir); err != nil {
		t.Fatalf("expected RenameDir to create missing folder: %v", err)
	}
	if st, err := os.Stat(freshDir); err != nil || !st.IsDir() {
		t.Fatalf("expected %s directory created", freshDir)
	}
}

func TestPrunableKeepsSessionsOnlyInOldArchives(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	m := func(keys ...string) *archive.Manifest {
		var ss []archive.SessionEntry
		for _, k := range keys {
			ss = append(ss, archive.SessionEntry{Key: k, Updated: t0, Files: []string{k}})
		}
		return &archive.Manifest{Sessions: ss}
	}
	got := Prunable([]RetainItem{
		{Name: "new", Time: t0.Add(4 * time.Hour), Manifest: m("linux:a")},
		{Name: "dup", Time: t0.Add(3 * time.Hour), Manifest: m("linux:a")},              // superseded -> prune
		{Name: "windows", Time: t0.Add(2 * time.Hour), Manifest: m("win:b", "linux:a")}, // only copy of win:b -> keep
		{Name: "nomanifest", Time: t0.Add(time.Hour)},                                   // unknown -> keep
		{Name: "win-old", Time: t0, Manifest: m("win:b")},                               // covered by "windows" -> prune
	}, 1)
	if strings.Join(got, ",") != "dup,win-old" {
		t.Fatalf("Prunable = %v", got)
	}
}

// A chat an older version failed to read never covers another copy; what was saved of it stays
// until a complete copy exists.
func TestPrunableIgnoresUnreadChats(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	item := func(name string, age int, files ...string) RetainItem {
		at := t0.Add(-time.Duration(age) * time.Hour)
		return RetainItem{Name: name, Time: at, Manifest: &archive.Manifest{Sessions: []archive.SessionEntry{
			{Key: "antigravity:c", ID: "c", Format: "db", Updated: at, Files: files}}}}
	}
	chat, notes := "antigravity/data/conversations/c.db", "antigravity/data/brain/c/task.md"
	for _, tc := range []struct {
		name  string
		archs []RetainItem
		want  string
	}{
		{"empty entry covers nothing", []RetainItem{item("empty", 0), item("good", 1, chat)}, ""},
		{"empty entry is worthless", []RetainItem{item("good", 0, chat), item("empty", 1)}, "empty"},
		{"notes alone cover nothing", []RetainItem{item("notes", 0, notes), item("good", 1, chat)}, ""},
		{"only copy of the notes stays", []RetainItem{item("empty", 0), item("notes", 1, notes)}, ""},
		{"complete copy replaces the notes", []RetainItem{item("good", 0, chat, notes), item("notes", 1, notes)}, "notes"},
	} {
		if got := strings.Join(Prunable(tc.archs, 1), ","); got != tc.want {
			t.Errorf("%s: deleted %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestHostKeyRejectsOtherKeyTypes(t *testing.T) {
	rk, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsaKey, _ := ssh.NewPublicKey(&rk.PublicKey)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	edKey, _ := ssh.NewPublicKey(pub)
	kh := filepath.Join(t.TempDir(), "known_hosts")
	for i := 0; i < 2; i++ {
		if err := verifyOrRecordHostKey(kh, "h:22", edKey); err != nil {
			t.Fatal(err)
		}
	}
	if err := verifyOrRecordHostKey(kh, "h:22", rsaKey); err == nil {
		t.Fatal("a different key type was accepted for a known server")
	}
	if err := verifyOrRecordHostKey(kh, "other:22", rsaKey); err != nil {
		t.Fatalf("new server refused: %v", err)
	}
	known, _ := readHostKeys(kh, "h:22")
	if len(known) != 1 || hostKeyAlgorithms(known)[0] != ssh.KeyAlgoED25519 {
		t.Fatalf("known type not asked for first: %v", known)
	}
	if err := verifyOrRecordHostKey(t.TempDir(), "h:22", edKey); err == nil {
		t.Fatal("unreadable known_hosts was ignored")
	}
}

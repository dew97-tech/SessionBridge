package app

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/remote"
)

func startTestSFTP(t *testing.T, rootDir, wantUser, wantPass string) (string, int) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == wantUser && string(pass) == wantPass {
				return nil, nil
			}
			return nil, fmt.Errorf("bad auth")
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
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, chans, reqs, err := ssh.NewServerConn(c, srvCfg)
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
			}(nc)
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return host, port
}

func TestMergePathMapsPrecedenceAndDedup(t *testing.T) {
	loc := pathmap.Map{
		{Windows: `C:\Users\David\Proj`, Linux: "/home/david/proj"},
	}
	rem := pathmap.Map{
		{Windows: `c:/users/david/proj/`, Linux: "/home/david/other"}, // collides on Windows
		{Windows: `C:\Other`, Linux: "/home/david/proj/"},            // collides on Linux
		{Windows: `D:\Work`, Linux: "/home/david/work"},              // distinct new pair
	}
	merged, added := MergePathMaps(loc, rem)
	if added != 1 || len(merged) != 2 {
		t.Fatalf("expected 1 added and 2 total, got added=%d merged=%+v", added, merged)
	}
	if merged[1].Linux != "/home/david/work" {
		t.Fatalf("unexpected merged pair: %+v", merged[1])
	}
}

func TestSyncPathMapAndPushPullSync(t *testing.T) {
	remoteRoot := t.TempDir()
	host, port := startTestSFTP(t, remoteRoot, "deploy", "pw")
	remoteShared := filepath.ToSlash(filepath.Join(remoteRoot, "sync"))

	// Machine A (has session A + PathMap A)
	rootA := t.TempDir()
	homeA, xdgA := filepath.Join(rootA, "home"), filepath.Join(rootA, "xdg")
	t.Setenv("HOME", homeA)
	t.Setenv("USERPROFILE", homeA)
	t.Setenv("XDG_CONFIG_HOME", xdgA)
	t.Setenv("CLAUDE_CONFIG_DIR", "")

	projDir := filepath.Join(homeA, "projA")
	_ = os.MkdirAll(projDir, 0o755)
	writeFile(t, filepath.Join(homeA, ".claude", "projects", "-tmp-projA", "sessA.jsonl"),
		`{"type":"custom-title","customTitle":"Machine A Chat"}`+"\n"+
			`{"type":"user","cwd":"`+filepath.ToSlash(projDir)+`","message":{"content":"hello"}}`+"\n")

	svcA, err := New(filepath.Join(xdgA, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svcA.procsLister = func() ([]proc.Process, error) { return nil, nil }
	cfgA := svcA.Config()
	cfgA.Dest = filepath.Join(homeA, "backups")
	cfgA.PathMap = pathmap.Map{{Windows: `C:\Work\A`, Linux: projDir}}
	cfgA.Remote = config.RemoteConfig{
		Enabled:   true,
		Provider:  "HOSTTIER",
		Protocol:  "sftp",
		Host:      host,
		Port:      port,
		User:      "deploy",
		Auth:      "password",
		RemoteDir: remoteShared,
	}
	if err := svcA.SaveConfig(cfgA); err != nil {
		t.Fatal(err)
	}
	pw := "pw"
	if err := svcA.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	stA, err := svcA.SyncStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !stA.Configured || !stA.FolderLive || !stA.FolderWritable || stA.InSync || stA.BackedUpCount != 0 || stA.TotalLocal != 1 {
		t.Fatalf("unexpected stA: %+v", stA)
	}

	// Machine A syncs -> uploads PathMap and session A.
	resA, err := svcA.RunSync(ctx, SyncRequest{Pull: true, Push: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !resA.Pushed || resA.PushedArchive == "" || resA.PathMap == nil || resA.PathMap.AddedRemote != 1 {
		t.Fatalf("unexpected resA: %+v", resA)
	}

	// Second status check on Machine A shows InSync == true, BackedUpCount == 1, and "synced" badge status.
	stA2, err := svcA.SyncStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !stA2.InSync || stA2.BackedUpCount != 1 || stA2.BackedUpStatus["claude-code:sessA"] != "synced" || stA2.LatestArchive == "" {
		t.Fatalf("expected InSync=true & synced badge after push, got %+v", stA2)
	}

	// Rename remote folder in place and verify config updates + folder stays live with archives intact.
	newRemoteDir := filepath.ToSlash(filepath.Join(remoteRoot, "SessionBridgeRenamed"))
	renamed, err := svcA.RenameRemoteFolder(ctx, newRemoteDir)
	if err != nil || renamed != newRemoteDir {
		t.Fatalf("RenameRemoteFolder failed: %q %v", renamed, err)
	}
	if svcA.Config().Remote.RemoteDir != newRemoteDir {
		t.Fatalf("config RemoteDir not updated: %q", svcA.Config().Remote.RemoteDir)
	}
	cfgA.Remote.RemoteDir = newRemoteDir
	stA3, err := svcA.SyncStatus(ctx)
	if err != nil || !stA3.FolderLive || stA3.BackedUpCount != 1 {
		t.Fatalf("expected renamed folder live with existing backup, got %+v %v", stA3, err)
	}

	// Machine B (empty local sessions & empty PathMap) pulls from Machine A archive.
	rootB := t.TempDir()
	homeB, xdgB := filepath.Join(rootB, "home"), filepath.Join(rootB, "xdg")
	t.Setenv("HOME", homeB)
	t.Setenv("USERPROFILE", homeB)
	t.Setenv("XDG_CONFIG_HOME", xdgB)

	_ = os.MkdirAll(filepath.Join(homeB, ".claude", "projects"), 0o755)
	svcB, err := New(filepath.Join(xdgB, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svcB.procsLister = func() ([]proc.Process, error) { return nil, nil }
	cfgB := svcB.Config()
	cfgB.Dest = filepath.Join(homeB, "backups")
	cfgB.Remote = cfgA.Remote
	if err := svcB.SaveConfig(cfgB); err != nil {
		t.Fatal(err)
	}
	if err := svcB.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}

	// While Claude Code runs on Machine B, sync must skip its pull with a warning instead of failing.
	svcB.procsLister = func() ([]proc.Process, error) {
		return []proc.Process{{PID: 999999, Name: "claude", Exe: "/usr/lib/claude-code/claude"}}, nil
	}
	resBusy, err := svcB.RunSync(ctx, SyncRequest{Pull: true, Push: false}, nil)
	if err != nil || resBusy.PulledSessions != 0 || !strings.Contains(strings.Join(resBusy.Warnings, "\n"), "skipped pulling 1 claude-code") {
		t.Fatalf("expected skipped pull while claude-code runs, got %+v %v", resBusy, err)
	}
	svcB.procsLister = func() ([]proc.Process, error) { return nil, nil }

	// Sync on Machine B should pull both PathMap and sessA!
	resB, err := svcB.RunSync(ctx, SyncRequest{Pull: true, Push: false}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resBusy.PathMap == nil || resBusy.PathMap.AddedLocal != 1 || resB.PathMap == nil || len(resB.PathMap.Pairs) != 1 {
		t.Fatalf("expected PathMap merged into Machine B, got %+v / %+v", resBusy.PathMap, resB.PathMap)
	}
	if resB.PulledSessions != 1 || resB.PulledAdded < 1 {
		t.Fatalf("expected Machine B to pull sessA, got %+v", resB)
	}
	encCfg := svcB.Config()
	encCfg.Remote.Encrypt = true
	if err := svcB.SaveConfig(encCfg); err != nil {
		t.Fatal(err)
	}
	phrase := "phrase"
	if err := svcB.UpdateSecrets(nil, nil, &phrase); err != nil {
		t.Fatal(err)
	}
	plainName := filepath.Base(resA.PushedArchive)
	if _, err := svcB.RemoteDownload(ctx, plainName, false, nil); !errors.Is(err, remote.ErrPlainArchive) {
		t.Fatalf("plain archive accepted: %v", err)
	}
	if _, err := svcB.RemoteDownload(ctx, plainName, true, nil); err != nil {
		t.Fatalf("confirmed plain archive refused: %v", err)
	}
	chat := filepath.Join(homeB, ".claude", "projects")
	if err := os.Rename(chat, chat+"-away"); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(chat, 0o755)
	resSkip, err := svcB.RunSync(ctx, SyncRequest{Pull: true}, nil)
	if err != nil || resSkip.PulledSessions != 0 || !strings.Contains(strings.Join(resSkip.Warnings, "\n"), "unencrypted") {
		t.Fatalf("expected plain backup skipped with a warning, got %+v %v", resSkip, err)
	}
	_ = os.RemoveAll(chat)
	if err := os.Rename(chat+"-away", chat); err != nil {
		t.Fatal(err)
	}
	resEnc, err := svcB.RunSync(ctx, SyncRequest{Pull: true, Push: true}, nil)
	if err != nil || !strings.HasSuffix(resEnc.PushedArchive, ".enc") {
		t.Fatalf("expected encrypted re-upload, got %+v %v", resEnc, err)
	}
	if st, err := svcB.SyncStatus(ctx); err != nil || !st.InSync {
		t.Fatalf("expected in sync after encrypted upload, got %+v %v", st, err)
	}

	// Make sure pulled session is now discoverable on Machine B.
	ssB, err := svcB.ScanSessions(nil)
	if err != nil || len(ssB) != 1 || ssB[0].Key != "claude-code:sessA" {
		t.Fatalf("expected pulled sessA on Machine B, got %+v (err=%v)", ssB, err)
	}
	_ = time.Second
}

func TestAnnotateDeleteArchiveAndScopedSync(t *testing.T) {
	remoteRoot := t.TempDir()
	remoteShared := filepath.ToSlash(filepath.Join(remoteRoot, "SessionBridge"))
	if err := os.MkdirAll(remoteShared, 0o755); err != nil {
		t.Fatal(err)
	}
	host, port := startTestSFTP(t, remoteRoot, "deploy", "pw")

	root := t.TempDir()
	homeDir, xdgDir := filepath.Join(root, "home"), filepath.Join(root, "xdg")
	t.Setenv("HOME", homeDir)
	t.Setenv("USERPROFILE", homeDir)
	t.Setenv("XDG_CONFIG_HOME", xdgDir)

	claudeProj := filepath.Join(homeDir, ".claude", "projects", "-tmp-proj")
	if err := os.MkdirAll(claudeProj, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"sess1", "sess2"} {
		body := fmt.Sprintf(`{"type":"user","timestamp":"2026-11-29T10:00:00Z","cwd":"/tmp/proj","message":{"role":"user","content":"hello %s"}}`+"\n", id)
		if err := os.WriteFile(filepath.Join(claudeProj, id+".jsonl"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	svc, err := New(filepath.Join(xdgDir, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.procsLister = func() ([]proc.Process, error) { return nil, nil }
	cfg := svc.Config()
	cfg.Dest = filepath.Join(homeDir, "backups")
	cfg.Remote = config.RemoteConfig{
		Enabled:   true,
		Provider:  "HOSTTIER",
		Protocol:  "sftp",
		Host:      host,
		Port:      port,
		User:      "deploy",
		Auth:      "password",
		RemoteDir: remoteShared,
	}
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	pw := "pw"
	if err := svc.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Scoped sync pushing only sess1.
	res, err := svc.RunSync(ctx, SyncRequest{Pull: false, Push: true, Sessions: []string{"claude-code:sess1"}}, nil)
	if err != nil {
		t.Fatalf("scoped RunSync failed: %v", err)
	}
	if !res.Pushed || res.PushedSessions != 1 {
		t.Fatalf("expected 1 pushed session, got %+v", res)
	}

	// Second backup local-only (not uploaded to VPS).
	verify := false
	localOnlySum, err := svc.RunBackup(ctx, BackupRequest{
		Sessions: []string{"claude-code:sess2"},
		Label:    "localonly",
		Verify:   &verify,
		Upload:   false,
	}, nil)
	if err != nil {
		t.Fatalf("local backup failed: %v", err)
	}

	list, err := svc.ListLocalArchives("")
	if err != nil {
		t.Fatal(err)
	}
	list = svc.AnnotateLocalArchivesWithVPS(ctx, list)
	if len(list) != 2 {
		t.Fatalf("expected 2 local archives, got %d", len(list))
	}

	var syncedArch, localArch LocalArchive
	for _, a := range list {
		if a.Path == localOnlySum.ArchivePath {
			localArch = a
		} else {
			syncedArch = a
		}
	}
	if !syncedArch.OnVPS || syncedArch.RemoteName == "" {
		t.Fatalf("expected synced archive annotated OnVPS=true, got %+v", syncedArch)
	}
	if localArch.OnVPS || localArch.RemoteName != "" {
		t.Fatalf("expected local-only archive OnVPS=false, got %+v", localArch)
	}

	// Reject path outside cfg.Dest.
	outside := filepath.Join(homeDir, "escape.tar.zst")
	_ = os.WriteFile(outside, []byte("x"), 0o600)
	if _, err := svc.DeleteLocalArchive(ctx, DeleteArchiveRequest{Path: outside}); err == nil {
		t.Fatal("expected error deleting archive outside dest")
	}

	// Delete local-only archive.
	dres1, err := svc.DeleteLocalArchive(ctx, DeleteArchiveRequest{Path: localArch.Path, DeleteRemote: false})
	if err != nil || !dres1.LocalDeleted || dres1.RemoteDeleted {
		t.Fatalf("local delete failed: %+v %v", dres1, err)
	}
	if _, err := os.Stat(localArch.Path); !os.IsNotExist(err) {
		t.Fatalf("expected local archive removed, stat err=%v", err)
	}

	// Delete synced archive + VPS copy.
	dres2, err := svc.DeleteLocalArchive(ctx, DeleteArchiveRequest{
		Path:         syncedArch.Path,
		DeleteRemote: true,
		RemoteName:   syncedArch.RemoteName,
	})
	if err != nil || !dres2.LocalDeleted || !dres2.RemoteDeleted {
		t.Fatalf("local+remote delete failed: %+v %v", dres2, err)
	}
	remAfter, err := svc.RemoteList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(remAfter) != 0 {
		t.Fatalf("expected VPS copy removed, still found %+v", remAfter)
	}
}

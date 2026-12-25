package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/config"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/sftptest"
)

type testMachine struct {
	t    *testing.T
	home string
	svc  *Service
}

const conflictKey = "claude-code:chat1"

func (m *testMachine) chatPath() string {
	return filepath.Join(m.home, ".claude", "projects", "-w-app", "chat1.jsonl")
}

// use points the process at this machine's home folder.
func (m *testMachine) use() *Service {
	m.t.Setenv("HOME", m.home)
	m.t.Setenv("USERPROFILE", m.home)
	m.t.Setenv("XDG_CONFIG_HOME", filepath.Join(m.home, ".config"))
	return m.svc
}

func newTestMachine(t *testing.T, host string, port int, remoteDir string) *testMachine {
	t.Helper()
	m := &testMachine{t: t, home: t.TempDir()}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	m.use()
	if err := os.MkdirAll(filepath.Join(m.home, ".claude", "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	svc, err := New(filepath.Join(m.home, ".config", "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.procsLister = func() ([]proc.Process, error) { return nil, nil }
	cfg := svc.Config()
	cfg.Dest = filepath.Join(m.home, "backups")
	cfg.Remote = config.RemoteConfig{Enabled: true, Provider: "HOSTTIER", Protocol: "sftp", Host: host, Port: port, User: "u", Auth: "password", RemoteDir: remoteDir}
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	pw := "pw"
	if err := svc.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}
	m.svc = svc
	return m
}

// write stores a chat of n messages: the first 4 are shared, the rest carry tag.
func (m *testMachine) write(n int, tag string, updated time.Time) {
	m.t.Helper()
	var b strings.Builder
	for i := 0; i < n; i++ {
		role, text := "user", fmt.Sprintf("shared %d", i)
		if i%2 == 1 {
			role = "assistant"
		}
		if i >= 4 {
			text = fmt.Sprintf("%s %d", tag, i)
		}
		line, _ := json.Marshal(map[string]any{"type": role, "cwd": "/w/app", "message": map[string]any{"role": role, "content": text}})
		b.Write(line)
		b.WriteByte('\n')
	}
	writeFile(m.t, m.chatPath(), b.String())
	if err := os.Chtimes(m.chatPath(), updated, updated); err != nil {
		m.t.Fatal(err)
	}
}

func (m *testMachine) lines() int {
	b, err := os.ReadFile(m.chatPath())
	if err != nil {
		m.t.Fatal(err)
	}
	return strings.Count(string(b), "\n")
}

func (m *testMachine) sync() *SyncResult {
	m.t.Helper()
	res, err := m.use().RunSync(context.Background(), SyncRequest{Pull: true, Push: true}, nil)
	if err != nil {
		m.t.Fatal(err)
	}
	return res
}

// diverge leaves B with a longer chat than the newer one A has put on the server, and syncs B.
func diverge(t *testing.T) (a, b *testMachine) {
	t.Helper()
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	dir := filepath.ToSlash(filepath.Join(root, "sync"))
	a, b = newTestMachine(t, host, port, dir), newTestMachine(t, host, port, dir)
	now := time.Now().Truncate(time.Second)
	a.write(4, "", now.Add(-10*time.Hour))
	a.sync()
	if res := b.sync(); res.PulledSessions != 1 || b.lines() != 4 {
		t.Fatalf("plain sync failed: %+v", res)
	}
	if st, err := b.svc.SyncStatus(context.Background()); err != nil || !st.InSync {
		t.Fatalf("a chat just brought in must not look changed: %+v %v", st, err)
	}
	b.write(12, "from B", now.Add(-time.Hour))
	a.write(5, "from A", now.Add(-10*time.Minute))
	a.sync()

	res := b.sync()
	if got := b.lines(); got != 12 {
		t.Fatalf("a shorter server copy replaced the longer local chat: %d messages left of 12", got)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0].Key != conflictKey || res.PulledSessions != 0 || len(res.Warnings) == 0 {
		t.Fatalf("conflict not reported: %+v", res)
	}
	return a, b
}

func TestSyncKeepsLongerChatAndReportsConflict(t *testing.T) {
	_, b := diverge(t)
	ctx := context.Background()

	st, err := b.use().SyncStatus(ctx)
	if err != nil || len(st.RemoteNewer) != 1 || !st.RemoteNewer[0].Conflict || st.InSync {
		t.Fatalf("status should keep asking: %+v %v", st, err)
	}
	// The record survives a restart, and syncing again neither replaces the chat nor claims success.
	svc, err := New(b.svc.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	svc.procsLister = b.svc.procsLister
	b.svc = svc
	if res := b.sync(); len(res.Conflicts) != 1 || b.lines() != 12 {
		t.Fatalf("second sync: %+v, %d messages", res, b.lines())
	}

	c, err := b.use().CompareConflict(ctx, conflictKey)
	if err != nil {
		t.Fatal(err)
	}
	if c.Shared != 4 || c.Local.Total != 8 || c.Server.Total != 1 || c.Server.Messages[0].Text != "from A 4" {
		t.Fatalf("comparison wrong: %+v", c)
	}
}

func TestResolveConflictKeepLocal(t *testing.T) {
	a, b := diverge(t)
	if err := b.use().ResolveConflict(context.Background(), conflictKey, "local", nil); err != nil {
		t.Fatal(err)
	}
	if st, err := b.svc.SyncStatus(context.Background()); err != nil || !st.InSync {
		t.Fatalf("B should be in sync: %+v %v", st, err)
	}
	a.sync()
	if a.lines() != 12 || b.lines() != 12 {
		t.Fatalf("both should hold B's 12 messages, got %d and %d", a.lines(), b.lines())
	}
}

func TestResolveConflictUseServer(t *testing.T) {
	_, b := diverge(t)
	if err := b.use().ResolveConflict(context.Background(), conflictKey, "server", nil); err != nil {
		t.Fatal(err)
	}
	if b.lines() != 5 {
		t.Fatalf("want the server's 5 messages, got %d", b.lines())
	}
	if st, err := b.svc.SyncStatus(context.Background()); err != nil || !st.InSync {
		t.Fatalf("B should be in sync: %+v %v", st, err)
	}
	js, err := b.svc.ListJournals()
	if err != nil || len(js) == 0 {
		t.Fatalf("no undo record: %v", err)
	}
	if _, err := b.svc.Rollback(js[0].Path, true, nil); err != nil {
		t.Fatal(err)
	}
	if b.lines() != 12 {
		t.Fatalf("undo should bring back 12 messages, got %d", b.lines())
	}
}

func TestPreviewChatFromDiskAndBackup(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	m := newTestMachine(t, host, port, filepath.ToSlash(filepath.Join(root, "sync")))
	m.write(300, "x", time.Now())
	verify := false
	sum, err := m.svc.RunBackup(context.Background(), BackupRequest{Sessions: []string{conflictKey}, Verify: &verify}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, from := range []string{"", sum.ArchivePath} {
		p, err := m.svc.PreviewChat(conflictKey, from)
		if err != nil || !p.Available || p.Total != 300 || len(p.Messages) != previewLimit || p.Skipped != 100 {
			t.Fatalf("preview from %q: %+v %v", from, p, err)
		}
	}
	if _, err := m.svc.PreviewChat("claude-code:nope", sum.ArchivePath); err == nil {
		t.Fatal("unknown chat accepted")
	}
}

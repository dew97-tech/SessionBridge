package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/config"
)

func TestCleanArchiveGuardrailsAndLocalPrune(t *testing.T) {
	dir := t.TempDir()
	xdg := filepath.Join(dir, "xdg")
	dest := filepath.Join(dir, "backups")
	t.Setenv("XDG_CONFIG_HOME", xdg)

	svc, err := New(filepath.Join(xdg, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := svc.Config()
	cfg.Dest = dest
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	// Reject paths outside configured destination.
	if _, err := svc.CleanArchive(context.Background(), CleanArchiveRequest{
		Path:       filepath.Join(dir, "outside.tar.zst"),
		RemoveKeys: []string{"claude-code:s2"},
	}, nil); err == nil {
		t.Fatal("expected error for archive outside destination")
	}

	// Build a local archive inside dest with 1 real chat + 1 probe chat.
	stage := filepath.Join(dir, "stage")
	writeStaged := func(rel, content string) archive.FileEntry {
		p := filepath.Join(stage, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o700)
		_ = os.WriteFile(p, []byte(content), 0o600)
		sum := sha256.Sum256([]byte(content))
		return archive.FileEntry{
			Path:    rel,
			Size:    int64(len(content)),
			SHA256:  hex.EncodeToString(sum[:]),
			Kind:    archive.KindFile,
			ModTime: time.Now().UTC().Truncate(time.Second),
		}
	}
	f1 := writeStaged("claude-code/home/projects/p/s1.jsonl", strings.Repeat("real conversation\n", 30))
	f2 := writeStaged("claude-code/home/projects/p/s2.jsonl", strings.Repeat("Reply with exactly OK\n", 60))
	archPath := filepath.Join(dest, "sample.tar.zst")
	m := &archive.Manifest{
		Format:      archive.Format,
		ToolVersion: "0.1.0-test",
		CreatedUTC:  time.Now().UTC().Truncate(time.Second),
		Host:        "omarchy",
		OS:          "linux",
		Arch:        "amd64",
		Partial:     true,
		Profiles:    []archive.ProfileEntry{{Name: "claude-code", Counts: map[string]int{"sessions": 2}}},
		Sessions: []archive.SessionEntry{
			{Key: "claude-code:s1", Profile: "claude-code", ID: "s1", Title: "Real chat", Project: "p", Files: []string{f1.Path}},
			{Key: "claude-code:s2", Profile: "claude-code", ID: "s2", Title: "Reply with exactly OK", Project: "p", Files: []string{f2.Path}},
		},
		Files: []archive.FileEntry{f1, f2},
	}
	if err := archive.Write(archPath, stage, m); err != nil {
		t.Fatal(err)
	}

	res, err := svc.CleanArchive(context.Background(), CleanArchiveRequest{
		Path:       archPath,
		RemoveKeys: []string{"claude-code:s2"},
	}, nil)
	if err != nil {
		t.Fatalf("CleanArchive failed: %v", err)
	}
	if !res.Verified || res.BeforeSessions != 2 || res.AfterSessions != 1 || res.RemovedSessions != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.AfterBytes >= res.BeforeBytes {
		t.Fatalf("expected smaller archive after pruning: before=%d after=%d", res.BeforeBytes, res.AfterBytes)
	}
	hist, err := svc.History(5)
	if err != nil || len(hist) == 0 || hist[0].Kind != "clean-archive" || hist[0].Status != "ok" {
		t.Fatalf("expected clean-archive history entry, got %+v (err=%v)", hist, err)
	}
	_ = config.DefaultPath()
}

package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPruneArchiveRemovesSessionsAndVerifies(t *testing.T) {
	dir := t.TempDir()
	stage := filepath.Join(dir, "stage")

	writeStaged := func(rel, content string) FileEntry {
		p := filepath.Join(stage, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(content))
		return FileEntry{
			Path:    rel,
			Size:    int64(len(content)),
			SHA256:  hex.EncodeToString(sum[:]),
			Kind:    KindFile,
			ModTime: time.Now().UTC().Truncate(time.Second),
		}
	}

	f1 := writeStaged("claude-code/home/projects/p1/s1.jsonl", strings.Repeat("real chat line\n", 40))
	f2 := writeStaged("claude-code/home/projects/p1/s2.jsonl", strings.Repeat("Reply with exactly OK\n", 80))
	f3 := writeStaged("antigravity/home/conversations/s3.db", strings.Repeat("ag real data\n", 20))

	m := &Manifest{
		Format:      Format,
		ToolVersion: "0.1.0-test",
		CreatedUTC:  time.Now().UTC().Truncate(time.Second),
		Host:        "omarchy",
		OS:          "linux",
		Arch:        "amd64",
		Partial:     true,
		Profiles: []ProfileEntry{
			{Name: "claude-code", Counts: map[string]int{"sessions": 2}},
			{Name: "antigravity", Counts: map[string]int{"sessions": 1}},
		},
		Sessions: []SessionEntry{
			{Key: "claude-code:s1", Profile: "claude-code", ID: "s1", Title: "Real chat", Project: "p1", Files: []string{f1.Path}},
			{Key: "claude-code:s2", Profile: "claude-code", ID: "s2", Title: "Reply with exactly OK", Project: "p1", Files: []string{f2.Path}},
			{Key: "antigravity:s3", Profile: "antigravity", ID: "s3", Title: "AG chat", Project: "p2", Files: []string{f3.Path}},
		},
		Files: []FileEntry{f1, f2, f3},
	}

	archPath := filepath.Join(dir, "test.tar.zst")
	if err := Write(archPath, stage, m); err != nil {
		t.Fatal(err)
	}

	// Reject removing all sessions.
	if _, err := Prune(archPath, dir, map[string]bool{
		"claude-code:s1": true,
		"claude-code:s2": true,
		"antigravity:s3": true,
	}, nil); err == nil {
		t.Fatal("expected error when removing every session")
	}

	// Prune the probe session + antigravity session to test profile cleanup too.
	res, err := Prune(archPath, dir, map[string]bool{
		"claude-code:s2": true,
		"antigravity:s3": true,
	}, nil)
	if err != nil {
		t.Fatalf("Prune failed: %v", err)
	}
	if res.BeforeSessions != 3 || res.AfterSessions != 1 || res.RemovedSessions != 2 {
		t.Fatalf("unexpected counts: %+v", res)
	}
	if len(res.Manifest.Files) != 1 || res.Manifest.Files[0].Path != f1.Path {
		t.Fatalf("unexpected kept files: %+v", res.Manifest.Files)
	}
	if len(res.Manifest.Profiles) != 1 || res.Manifest.Profiles[0].Name != "claude-code" {
		t.Fatalf("expected only claude-code profile to remain, got %+v", res.Manifest.Profiles)
	}
	if res.Manifest.Profiles[0].Counts["sessions"] != 1 {
		t.Fatalf("expected updated session count 1, got %d", res.Manifest.Profiles[0].Counts["sessions"])
	}

	// Verify sidecar and archive both reflect pruned contents.
	sidecar, fromSidecar, err := ReadSidecarOrManifest(archPath)
	if err != nil || !fromSidecar {
		t.Fatalf("ReadSidecarOrManifest failed: fromSidecar=%v err=%v", fromSidecar, err)
	}
	if len(sidecar.Sessions) != 1 || sidecar.Sessions[0].Key != "claude-code:s1" {
		t.Fatalf("sidecar not updated: %+v", sidecar.Sessions)
	}
	if _, err := Verify(archPath); err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
}

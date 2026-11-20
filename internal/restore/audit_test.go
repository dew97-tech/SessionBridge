package restore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/sqlitesnap"
)

// Audit #2: a WAL database whose -wal is newer than the archive counts as newer.
func TestShouldReplaceSeesWAL(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "a.db")
	write(t, db, "x")
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(db, old, old)
	archived := archive.FileEntry{ModTime: old.Add(time.Hour)}
	if ok, _ := shouldReplace(db, archived); !ok {
		t.Fatal("older db without wal should be replaced")
	}
	write(t, db+"-wal", "new frames")
	if ok, reason := shouldReplace(db, archived); ok || reason == "" {
		t.Fatal("db with newer -wal must be kept")
	}
}

// Audit #1: a kept (newer) conversation keeps its live index row.
func TestKeptConversationKeepsIndexRow(t *testing.T) {
	e := setupSessions(t)
	arch, _, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	sdb := filepath.Join(e.ag, "conversation_summaries.db")
	execDB(t, sdb, "UPDATE conversation_summaries SET title='Newer title', step_count=40 WHERE conversation_id='a'")
	future := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(e.ag, "conversations", "a.db"), future, future)

	if _, err := Run(Options{Archive: arch, Yes: true, SafetyDest: e.dest, Procs: noProcs}); err != nil {
		t.Fatal(err)
	}
	rows, _ := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id")
	if rows["a"]["title"].V != "Newer title" || rows["a"]["step_count"].V != "40" {
		t.Fatalf("live index row overwritten: %+v", rows["a"])
	}
}

// Audit #5 and #6: an app reopened mid-restore aborts before any swap; session restores
// take no full safety backup.
func TestRecheckAppsBeforeSwapAndNoSafetyBackup(t *testing.T) {
	e := setupSessions(t)
	arch, _, err := backup.Run(backup.Options{Sessions: []string{"claude-code:s1"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	s1 := filepath.Join(e.cc, "projects", "C--", "s1.jsonl")
	write(t, s1, "live\n")
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(s1, old, old)

	calls := 0
	reopened := func() ([]proc.Process, error) {
		calls++
		if calls == 1 {
			return nil, nil
		}
		return []proc.Process{{PID: 999998, Name: "claude", Exe: "/home/u/.local/share/claude/versions/2.1.326", Args: []string{"claude"}}}, nil
	}
	if _, err := Run(Options{Archive: arch, Yes: true, SafetyDest: e.dest, Procs: reopened}); err == nil || !strings.Contains(err.Error(), "nothing changed") {
		t.Fatalf("want abort before swap, got %v", err)
	}
	if read(t, s1) != "live\n" {
		t.Fatal("file changed although restore aborted")
	}
	res, err := Run(Options{Archive: arch, Yes: true, SafetyDest: e.dest, Procs: noProcs})
	if err != nil {
		t.Fatal(err)
	}
	if res.SafetyBackup != "" {
		t.Errorf("session restore took a full safety backup: %s", res.SafetyBackup)
	}
}

// Audit #3: across OSes the archive's recorded app folder is never used.
func TestFallbackDir(t *testing.T) {
	home, _ := os.UserHomeDir()
	if _, err := fallbackDir(filepath.Join(home, ".gemini", "antigravity"), true); err == nil {
		t.Error("cross-OS fallback accepted")
	}
	if _, err := fallbackDir(filepath.Join(home, ".gemini", "antigravity"), false); err != nil {
		t.Errorf("same-OS home path refused: %v", err)
	}
	outside := filepath.Join(filepath.VolumeName(home)+string(filepath.Separator), "Windows", "System32")
	if _, err := fallbackDir(outside, false); err == nil {
		t.Error("path outside home accepted")
	}
}

// Destination picker: each session goes to the project folder the user chose.
func TestSessionsGoToChosenFolders(t *testing.T) {
	e := setupSessions(t)
	arch, _, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a", "claude-code:s1"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(e.cc, "projects", "C--", "s1.jsonl"))
	toCC := filepath.Join(t.TempDir(), "rig nexus")
	toAG := filepath.Join(t.TempDir(), "jb-site")
	os.MkdirAll(toCC, 0o755)
	os.MkdirAll(toAG, 0o755)
	_, err = Run(Options{Archive: arch, Yes: true, SafetyDest: e.dest, Procs: noProcs,
		Targets: map[string]string{"claude-code:s1": toCC, "antigravity:a": toAG}})
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(e.cc, "projects", pathmap.ProjectDir(toCC), "s1.jsonl")
	body := read(t, moved)
	if !strings.Contains(body, strings.ReplaceAll(toCC, `\`, `\\`)) || !strings.Contains(body, "First task") {
		t.Fatalf("transcript not in chosen project: %s", body)
	}
	rows, _ := sqlitesnap.ReadRows(filepath.Join(e.ag, "conversation_summaries.db"), "conversation_summaries", "conversation_id")
	uris := rows["a"]["workspace_uris"].V
	if strings.Contains(uris, "Office%20Work") || !strings.Contains(uris, "jb-site") {
		t.Fatalf("workspace not moved: %s", uris)
	}
}

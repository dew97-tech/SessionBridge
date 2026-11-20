package restore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sessionbridge/internal/backup"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/sqlitesnap"
)

func TestCrossOSSessionRestoreRewritesPaths(t *testing.T) {
	e := setupSessions(t)
	arch, m, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a", "claude-code:s1"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	src := m.OS
	hostOS = map[string]string{"windows": "linux", "linux": "windows"}[src] // pretend we are on the other OS
	defer func() { hostOS = src }()
	os.Remove(filepath.Join(e.cc, "projects", "C--", "s1.jsonl"))
	execDB(t, filepath.Join(e.ag, "conversation_summaries.db"), "DELETE FROM conversation_summaries WHERE conversation_id='a'")

	opts := Options{Archive: arch, Yes: true, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions}
	if _, err := Run(opts); err == nil || !strings.Contains(err.Error(), "pathmap") {
		t.Fatalf("want refusal without pathmap, got %v", err)
	}

	opts.PathMap = pathmap.Map{{Windows: `C:\work`, Linux: "/home/u/work"}, {Windows: `G:\Office Work`, Linux: "/home/u/ow"}}
	if hostOS == "windows" {
		t.Skip("archive made on Linux; this test checks Windows -> Linux")
	}
	if _, err := Run(opts); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(e.cc, "projects", "-home-u-work-proj", "s1.jsonl")
	body := read(t, moved)
	if !strings.Contains(body, `"cwd":"/home/u/work/proj"`) || !strings.Contains(body, "First task") {
		t.Fatalf("transcript not moved/rewritten: %s", body)
	}
	if _, err := os.Stat(filepath.Join(e.cc, "projects", "C--", "s1.jsonl")); err == nil {
		t.Error("transcript also written under the Windows project folder")
	}
	rows, _ := sqlitesnap.ReadRows(filepath.Join(e.ag, "conversation_summaries.db"), "conversation_summaries", "conversation_id")
	if got := rows["a"]["workspace_uris"].V; got != `["file:///home/u/ow/JB%20Site"]` {
		t.Errorf("workspace_uris = %s", got)
	}
}

package restore

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/sqlitesnap"
)

func write(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func makeDB(t *testing.T, p, val string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	db, err := sql.Open("sqlite", sqlitesnap.URI(p, ""))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{"PRAGMA journal_mode=WAL", "CREATE TABLE IF NOT EXISTS t(v)", "DELETE FROM t"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO t VALUES (?)", val); err != nil {
		t.Fatal(err)
	}
}

func dbVal(t *testing.T, p string) string {
	t.Helper()
	db, _ := sql.Open("sqlite", sqlitesnap.URI(p, "mode=ro"))
	defer db.Close()
	var v string
	if err := db.QueryRow("SELECT v FROM t").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func noProcs() ([]proc.Process, error)            { return nil, nil }
func noVersions([]proc.Process) map[string]string { return map[string]string{} }

type env struct{ home, ag, cc, dest string }

func setup(t *testing.T) env {
	root := t.TempDir()
	e := env{home: filepath.Join(root, "home"), dest: filepath.Join(root, "backups")}
	for k, v := range map[string]string{"HOME": e.home, "USERPROFILE": e.home, "LOCALAPPDATA": filepath.Join(root, "local"),
		"APPDATA": filepath.Join(root, "roaming"), "XDG_CONFIG_HOME": filepath.Join(root, "xdg"), "CLAUDE_CONFIG_DIR": ""} {
		t.Setenv(k, v)
	}
	e.ag = filepath.Join(e.home, ".gemini", "antigravity")
	e.cc = filepath.Join(e.home, ".claude")
	makeDB(t, filepath.Join(e.ag, "conversations", "a.db"), "original")
	makeDB(t, filepath.Join(e.ag, "conversation_summaries.db"), "index")
	write(t, filepath.Join(e.ag, "conversations", "b.pb"), "\x00encrypted")
	write(t, filepath.Join(e.ag, "conversations", "a.db.bak-20261118"), "old manual backup")
	write(t, filepath.Join(e.ag, "brain", "a", "x.md"), "artifact")
	write(t, filepath.Join(e.ag, "bin", "language_server.exe"), "binary")
	write(t, filepath.Join(e.ag, "installation_id"), "machine-id")
	write(t, filepath.Join(e.cc, "settings.json"), `{"env":{"ANTHROPIC_API_KEY":"sk-ant-SOURCE"},"model":"opus"}`)
	write(t, filepath.Join(e.cc, "projects", "C--", "s1.jsonl"), "{\"a\":1}\n")
	write(t, filepath.Join(e.cc, ".credentials.json"), `{"token":"x"}`)
	write(t, filepath.Join(e.cc, "plugins", "big.bin"), "cache")
	return e
}

func TestBackupThenCleanRestore(t *testing.T) {
	e := setup(t)
	arch, m, err := backup.Run(backup.Options{Profiles: []string{"antigravity", "claude-code"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}

	// Archive contents: selected files only, secrets redacted.
	var paths []string
	for _, f := range m.Files {
		paths = append(paths, f.Path)
	}
	joined := strings.Join(paths, "\n")
	for _, bad := range []string{".credentials.json", "installation_id", ".bak-", "bin/", "plugins/", "-wal"} {
		if strings.Contains(joined, bad) {
			t.Errorf("archive contains %q:\n%s", bad, joined)
		}
	}
	for _, good := range []string{"antigravity/data/conversations/a.db", "antigravity/data/conversations/b.pb", "antigravity/data/brain/a/x.md", "claude-code/home/projects/C--/s1.jsonl", "claude-code/home/settings.json"} {
		if !strings.Contains(joined, good) {
			t.Errorf("archive missing %q", good)
		}
	}
	all := t.TempDir()
	if _, err := archive.Extract(arch, all, func(archive.FileEntry) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(all, "claude-code", "home", "settings.json")); bytes.Contains(b, []byte("sk-ant-SOURCE")) {
		t.Fatal("API key leaked into archive")
	}

	// Diverge the live state.
	write(t, filepath.Join(e.cc, "settings.json"), `{"env":{"ANTHROPIC_API_KEY":"sk-ant-TARGET"},"model":"sonnet"}`)
	write(t, filepath.Join(e.cc, "projects", "C--", "s1.jsonl"), "{\"a\":1}\n{\"b\":2}\n")
	write(t, filepath.Join(e.cc, "projects", "C--", "s2.jsonl"), "{\"new\":true}\n")
	os.Remove(filepath.Join(e.ag, "brain", "a", "x.md"))
	makeDB(t, filepath.Join(e.ag, "conversations", "a.db"), "diverged")
	write(t, filepath.Join(e.ag, "conversations", "a.db-wal"), "stale wal that would corrupt the restored db")

	opts := Options{Archive: arch, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions, Now: func() time.Time { return time.Now().Add(2 * time.Second) }}
	res, err := Run(opts) // dry run
	if err != nil {
		t.Fatal(err)
	}
	var add, rem int
	for _, rp := range res.Plan {
		add += len(rp.Add)
		rem += len(rp.Remove)
	}
	if add != 1 || rem != 1 {
		t.Fatalf("plan add=%d remove=%d, want 1/1: %+v", add, rem, res.Plan)
	}
	if _, err := os.Stat(filepath.Join(e.cc, "projects", "C--", "s2.jsonl")); err != nil {
		t.Fatal("dry run changed files")
	}

	opts.Yes = true
	if res, err = Run(opts); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(e.cc, "projects", "C--", "s1.jsonl")); got != "{\"a\":1}\n" {
		t.Errorf("s1 not restored: %q", got)
	}
	if _, err := os.Stat(filepath.Join(e.cc, "projects", "C--", "s2.jsonl")); err == nil {
		t.Error("s2 (not in archive) should be quarantined")
	}
	if read(t, filepath.Join(e.ag, "brain", "a", "x.md")) != "artifact" {
		t.Error("deleted brain file not restored")
	}
	if v := dbVal(t, filepath.Join(e.ag, "conversations", "a.db")); v != "original" {
		t.Errorf("db value %q, want original", v)
	}
	if _, err := os.Stat(filepath.Join(e.ag, "conversations", "a.db-wal")); err == nil {
		t.Error("stale -wal left next to restored db")
	}
	s := read(t, filepath.Join(e.cc, "settings.json"))
	if !strings.Contains(s, "sk-ant-TARGET") || strings.Contains(s, "<chatvault") || !strings.Contains(s, `"opus"`) {
		t.Errorf("settings.json after restore: %s", s)
	}
	for _, untouched := range []string{filepath.Join(e.ag, "bin", "language_server.exe"), filepath.Join(e.ag, "conversations", "a.db.bak-20261118"), filepath.Join(e.cc, ".credentials.json"), filepath.Join(e.cc, "plugins", "big.bin")} {
		if _, err := os.Stat(untouched); err != nil {
			t.Errorf("unselected file disturbed: %s", untouched)
		}
	}
	if res.SafetyBackup == "" || res.Journal == "" || len(res.Quarantine) == 0 {
		t.Fatalf("missing safety artifacts: %+v", res)
	}
	found := false
	for _, q := range res.Quarantine { // one folder per app root, in different parents
		filepath.Walk(q, func(p string, _ os.FileInfo, _ error) error {
			if strings.HasSuffix(p, "s2.jsonl") {
				found = true
			}
			return nil
		})
	}
	if !found {
		t.Error("s2.jsonl not found in quarantine")
	}
	if _, err := archive.Verify(res.SafetyBackup); err != nil {
		t.Errorf("safety backup invalid: %v", err)
	}
}

func TestRestoreRefusesWhileAppRuns(t *testing.T) {
	e := setup(t)
	arch, _, err := backup.Run(backup.Options{Profiles: []string{"antigravity"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	running := func() ([]proc.Process, error) {
		return []proc.Process{{PID: 999999, Name: "Antigravity.exe", Exe: `C:\Users\x\AppData\Local\Programs\antigravity\Antigravity.exe`}}, nil
	}
	_, err = Run(Options{Archive: arch, Yes: true, SafetyDest: e.dest, Procs: running, Versions: noVersions})
	if err == nil || !strings.Contains(err.Error(), "close these apps") {
		t.Fatalf("want refusal, got %v", err)
	}
}

func TestRestoreRefusesOtherOS(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "x"+archive.Ext)
	if err := archive.Write(out, dir, &archive.Manifest{Format: archive.Format, OS: "plan9"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{Archive: out, Procs: noProcs}); err == nil || !strings.Contains(err.Error(), "across OSes") {
		t.Fatalf("want cross-OS refusal, got %v", err)
	}
}

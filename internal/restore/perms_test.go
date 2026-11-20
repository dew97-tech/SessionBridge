package restore

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"sessionbridge/internal/backup"
)

// Restored files keep the mode of the file they replace; files with no live copy and the
// quarantine folders are owner-only. Unix modes only: Windows has no group/other bits.
func TestRestoreFileModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permission bits")
	}
	e := setup(t)
	arch, _, err := backup.Run(backup.Options{Profiles: []string{"antigravity", "claude-code"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(e.cc, "settings.json")
	if err := os.Chmod(settings, 0o640); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(e.ag, "brain", "a", "x.md")
	os.Remove(artifact) // restored as a new file

	res, err := Run(Options{Archive: arch, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions, Yes: true,
		Now: func() time.Time { return time.Now().Add(2 * time.Second) }})
	if err != nil {
		t.Fatal(err)
	}
	mode := func(p string) os.FileMode {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return st.Mode().Perm()
	}
	if got := mode(settings); got != 0o640 {
		t.Errorf("replaced settings.json mode %o, want 640 (the live file's)", got)
	}
	if got := mode(artifact); got != 0o600 {
		t.Errorf("new file mode %o, want 600", got)
	}
	for _, q := range res.Quarantine {
		if got := mode(q); got != 0o700 {
			t.Errorf("quarantine %s mode %o, want 700", q, got)
		}
	}
	if len(res.Quarantine) == 0 {
		t.Fatal("no quarantine folder to check")
	}
}

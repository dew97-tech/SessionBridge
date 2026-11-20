package restore

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
)

// A name archive.SafeRel rejects (':' here) must be skipped with a reason, not archived:
// otherwise Verify and Restore refuse the whole archive. Windows cannot create such names.
func TestBackupSkipsNamesTheArchiveReaderRejects(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file names with ':' only exist on Linux")
	}
	e := setup(t)
	write(t, filepath.Join(e.cc, "skills", "a:b.md"), "x")
	arch, m, err := backup.Run(backup.Options{Profiles: []string{"claude-code"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Verify(arch); err != nil {
		t.Fatalf("archive must verify: %v", err)
	}
	skipped := false
	for _, pe := range m.Profiles {
		for _, s := range pe.Skipped {
			skipped = skipped || strings.Contains(s.Path, "a:b.md")
		}
	}
	if !skipped {
		t.Fatal("a:b.md not reported as skipped")
	}
}

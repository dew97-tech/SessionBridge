package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClampAutoSyncIntervalAndSystemdRender(t *testing.T) {
	if got := clampAutoSyncInterval(0); got != 30 {
		t.Fatalf("clampAutoSyncInterval(0) = %d, want 30", got)
	}
	if got := clampAutoSyncInterval(2); got != 5 {
		t.Fatalf("clampAutoSyncInterval(2) = %d, want 5", got)
	}
	if got := clampAutoSyncInterval(5000); got != 1440 {
		t.Fatalf("clampAutoSyncInterval(5000) = %d, want 1440", got)
	}

	svc, timer := renderSystemdUnits(`/home/david/my "bin"/sessionbridge`, 45)
	if !strings.Contains(svc, `ExecStart="/home/david/my \"bin\"/sessionbridge" sync --yes --push-only --confirm`) {
		t.Fatalf("unexpected ExecStart in unit:\n%s", svc)
	}
	if !strings.Contains(timer, "OnUnitActiveSec=45min") {
		t.Fatalf("unexpected timer content:\n%s", timer)
	}

	dir := t.TempDir()
	st0 := readSystemdAutoSyncStatus(dir, false)
	if st0.Installed {
		t.Fatal("expected Installed=false on empty dir")
	}
	if err := os.WriteFile(filepath.Join(dir, systemdTimerName), []byte(timer), 0o644); err != nil {
		t.Fatal(err)
	}
	st1 := readSystemdAutoSyncStatus(dir, false)
	if !st1.Installed || st1.IntervalMinutes != 45 {
		t.Fatalf("unexpected parsed status: %+v", st1)
	}
}

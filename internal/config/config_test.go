package config

import (
	"path/filepath"
	"testing"
	"time"
)

func TestConfigSecretsStateHistoryRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")

	// Missing file returns defaults.
	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.EffectiveUIMode() != UIModeGUI || cfg.EffectiveConflict() != ConflictSmart || !cfg.ShouldAutoVerify() {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}

	cfg.UIMode = UIModeTUI
	cfg.Remote.Host = "198.51.100.10"
	cfg.Remote.Enabled = true
	cfg.Presets["win-to-arch"] = Preset{Name: "win-to-arch", Direction: "backup", Upload: true, Verify: true}
	if err := Save(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}

	got, err := Load(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.EffectiveUIMode() != UIModeTUI || got.Remote.Host != "198.51.100.10" || !got.Presets["win-to-arch"].Upload {
		t.Fatalf("config roundtrip failed: %+v", got)
	}

	secPath := SecretsPath(cfgPath)
	if err := SaveSecrets(secPath, Secrets{RemotePassword: "pw!", ArchivePassphrase: "enc!"}); err != nil {
		t.Fatal(err)
	}
	sec, err := LoadSecrets(secPath)
	if err != nil || sec.RemotePassword != "pw!" || sec.ArchivePassphrase != "enc!" {
		t.Fatalf("secrets roundtrip failed: %+v %v", sec, err)
	}

	stPath := StatePath(cfgPath)
	st, err := LoadState(stPath)
	if err != nil {
		t.Fatal(err)
	}
	st.RecentDests = AddRecent(st.RecentDests, "/mnt/usb", 5)
	st.RecentDests = AddRecent(st.RecentDests, "/home/u/backups", 5)
	st.RecentDests = AddRecent(st.RecentDests, "/mnt/usb", 5)
	st.VerifiedArchives["/home/u/backups/a.tar.zst"] = time.Now().UTC()
	if err := SaveState(stPath, st); err != nil {
		t.Fatal(err)
	}
	st2, err := LoadState(stPath)
	if err != nil || len(st2.RecentDests) != 2 || st2.RecentDests[0] != "/mnt/usb" {
		t.Fatalf("state roundtrip failed: %+v %v", st2, err)
	}

	hPath := HistoryPath(cfgPath)
	_ = AppendHistory(hPath, HistoryEntry{Kind: "backup", Status: "ok", Archive: "a.tar.zst"})
	_ = AppendHistory(hPath, HistoryEntry{Kind: "restore", Status: "ok", Archive: "a.tar.zst"})
	hist, err := ReadHistory(hPath, 10)
	if err != nil || len(hist) != 2 || hist[0].Kind != "restore" || hist[1].Kind != "backup" {
		t.Fatalf("history roundtrip failed: %+v %v", hist, err)
	}
	if err := ClearHistory(hPath); err != nil {
		t.Fatalf("ClearHistory failed: %v", err)
	}
	if err := ClearHistory(hPath); err != nil {
		t.Fatalf("ClearHistory idempotent call failed: %v", err)
	}
	hist, err = ReadHistory(hPath, 10)
	if err != nil || len(hist) != 0 {
		t.Fatalf("expected empty history after clear, got: %+v %v", hist, err)
	}
}

func TestAcquireLock(t *testing.T) {
	dir := t.TempDir()
	l1, err := AcquireLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := AcquireLock(dir); err == nil {
		t.Fatal("expected second lock acquisition in same process to fail")
	}
	l1.Release()
	l2, err := AcquireLock(dir)
	if err != nil {
		t.Fatalf("lock after release failed: %v", err)
	}
	l2.Release()
}

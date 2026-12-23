package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sessionbridge/internal/config"
)

func TestServiceConfigSecretsAndBrowse(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	svc, err := New(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if svc.OSInfo().OS == "" {
		t.Fatal("expected OSInfo")
	}

	// Secrets never leak via SecretFlags.
	pw := "my-secret"
	if err := svc.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}
	flags := svc.SecretFlags()
	if !flags.HasRemotePassword || flags.HasArchivePassphrase {
		t.Fatalf("unexpected secret flags: %+v", flags)
	}

	// BrowseDir quick roots & specific folder.
	sub := filepath.Join(dir, "projects", "demo")
	_ = os.MkdirAll(sub, 0o755)
	ents, cur, err := svc.BrowseDir(filepath.Join(dir, "projects"))
	if err != nil || cur == "" || len(ents) != 1 || ents[0].Name != "demo" {
		t.Fatalf("BrowseDir unexpected: %+v %q %v", ents, cur, err)
	}
	roots, _, err := svc.BrowseDir("")
	if err != nil || len(roots) == 0 {
		t.Fatalf("quickRoots unexpected: %+v %v", roots, err)
	}

	// Preset error on missing preset.
	if _, err := svc.RunPreset(context.Background(), "missing", nil); err == nil {
		t.Fatal("expected unknown preset error")
	}
}

func TestStateAndConfigAreCopies(t *testing.T) {
	svc, err := New(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.State().VerifiedArchives["x"] = time.Now()
	svc.Config().Overrides["x"] = "y"
	svc.Config().Presets["x"] = config.Preset{}
	if len(svc.State().VerifiedArchives)+len(svc.Config().Overrides)+len(svc.Config().Presets) != 0 {
		t.Fatal("callers share the service's maps")
	}
}

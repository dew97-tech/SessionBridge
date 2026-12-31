package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

func TestFriendlyGoogleErrors(t *testing.T) {
	for raw, want := range map[string]string{
		`Google Drive answered 403 accessNotConfigured: Google Drive API has not been used in project 1, visit https://console.developers.google.com/apis/api/drive.googleapis.com`: "not enabled",
		`reach Google Drive at www.googleapis.com: dial tcp: lookup failed`:                "Can’t reach Google Drive",
		`Google Drive is full: this backup needs 5.0 MB, 1.0 MB are free`:                  "full",
		`the Google Drive backup folder was deleted or moved to the trash`:                 "gone",
		`read the Google sign-in: the system keyring could not be read: it did not answer`: "system keyring",
		`Google sign-in was cancelled`:                                                     "not connected",
		`Google no longer accepts the saved sign-in: connect Google Drive again`:           "sign in again",
		`this build has no Google client: put google-client.json in the ... config folder`: "can’t sign in to Google yet",
	} {
		if got := FriendlyError(errors.New(raw)); !strings.Contains(got.Summary, want) || got.Hint == "" || got.Detail != raw {
			t.Errorf("%s\n -> %+v", raw, got)
		}
	}
}

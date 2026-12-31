//go:build browser

package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"sessionbridge/internal/app"
	"sessionbridge/internal/config"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/googletest"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/sftptest"
)

// Drives the real UI, backend and an SFTP server through testdata/browser.mjs.
// Needs Node with Playwright: go test -tags browser -run TestBrowser ./internal/gui
func TestBrowser(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	remote := config.RemoteConfig{Enabled: true, Provider: "HOSTTIER", Protocol: "sftp", Host: host, Port: port, User: "u", Auth: "password", RemoteDir: filepath.ToSlash(filepath.Join(root, "sync"))}
	now := time.Now().Truncate(time.Second)

	t.Setenv("CLAUDE_CONFIG_DIR", "")
	other := browserMachine(t, remote)
	writeChat(t, "both", "Chat changed twice", 5, "other", now.Add(-10*time.Minute))
	writeChat(t, "incoming", "Chat from the other computer", 6, "other", now.Add(-2*time.Hour))
	if _, err := other.RunSync(context.Background(), app.SyncRequest{Push: true}, nil); err != nil {
		t.Fatal(err)
	}

	here := browserMachine(t, remote) // HOME now points here for the rest of the test
	writeChat(t, "both", "Chat changed twice", 14, "here", now.Add(-time.Hour))
	writeChat(t, "local", "Chat only on this computer", 8, "here", now.Add(-30*time.Minute))

	s := newServer(here, "")
	srv := httptest.NewServer(s.routes())
	defer srv.Close()

	runInBrowser(t, "testdata/browser.mjs", srv.URL+"/?token="+s.token)
}

func runInBrowser(t *testing.T, script string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), "SB_SHOTS="+os.Getenv("SB_SHOTS"))
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	if err != nil {
		t.Fatal(err)
	}
}

// Walks through Google Drive against the fake Google: joining the folder of another computer, sync,
// a sign-in that ended, disconnecting, and the setup of a first computer.
func TestBrowserDrive(t *testing.T) {
	g := googletest.Start(t)
	keyring.MockInit()
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)
	client := fmt.Sprintf(`{"installed":{"client_id":%q,"client_secret":%q}}`, googletest.Client.ID, googletest.Client.Secret)
	allow := func(svc *app.Service) *app.Service {
		if err := os.WriteFile(filepath.Join(filepath.Dir(svc.ConfigPath()), googleauth.ClientFile), []byte(client), 0o600); err != nil {
			t.Fatal(err)
		}
		return svc
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")

	other := allow(browserMachine(t, config.RemoteConfig{}))
	writeChat(t, "incoming", "Chat from the other computer", 6, "other", now.Add(-2*time.Hour))
	if _, err := other.ConnectDrive(ctx, googletest.Browse); err != nil {
		t.Fatal(err)
	}
	folder, err := other.CreateDriveFolder(ctx, "Work")
	if err != nil {
		t.Fatal(err)
	}
	pass := "correct horse battery"
	if _, err := other.UseDriveFolder(ctx, folder.ID, &pass); err != nil {
		t.Fatal(err)
	}
	if _, err := other.RunSync(ctx, app.SyncRequest{Push: true}, nil); err != nil {
		t.Fatal(err)
	}

	here := allow(browserMachine(t, config.RemoteConfig{}))
	writeChat(t, "local", "Chat only on this computer", 8, "here", now.Add(-30*time.Minute))
	first, err := app.New(filepath.Join(t.TempDir(), "config.json")) // same home folder, nothing set up
	if err != nil {
		t.Fatal(err)
	}
	first.SetProcHooks(func() ([]proc.Process, error) { return nil, nil }, func(int) error { return nil })
	allow(first)

	var args []string
	for _, svc := range []*app.Service{here, first} {
		s := newServer(svc, "")
		s.openPage = func(page string) error { googletest.Browse(page); return nil }
		mux := http.NewServeMux()
		mux.Handle("/", s.routes())
		mux.HandleFunc("/test/sign-out", func(http.ResponseWriter, *http.Request) { g.SignOut() })
		mux.HandleFunc("/test/new-account", func(http.ResponseWriter, *http.Request) {
			g.Lock()
			defer g.Unlock()
			g.Account = "new@example.com"
		})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		args = append(args, srv.URL+"/?token="+s.token)
	}
	runInBrowser(t, "testdata/drive.mjs", args...)
}

func browserMachine(t *testing.T, remote config.RemoteConfig) *app.Service {
	t.Helper()
	// Playwright finds its browser through the real home folder, so keep that lookup working.
	if os.Getenv("PLAYWRIGHT_BROWSERS_PATH") == "" {
		if h, err := os.UserHomeDir(); err == nil {
			t.Setenv("PLAYWRIGHT_BROWSERS_PATH", filepath.Join(h, ".cache", "ms-playwright"))
		}
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	svc, err := app.New(filepath.Join(home, ".config", "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.SetProcHooks(func() ([]proc.Process, error) { return nil, nil }, func(int) error { return nil })
	cfg := svc.Config()
	cfg.Dest = filepath.Join(home, "backups")
	cfg.Remote = remote
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	pw := "pw"
	if err := svc.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}
	return svc
}

func writeChat(t *testing.T, id, title string, n int, tag string, updated time.Time) {
	t.Helper()
	var b strings.Builder
	line := func(v any) { j, _ := json.Marshal(v); b.Write(j); b.WriteByte('\n') }
	line(map[string]any{"type": "custom-title", "customTitle": title})
	for i := 0; i < n; i++ {
		role, text := []string{"user", "assistant"}[i%2], fmt.Sprintf("shared message %d", i)
		if i >= 4 {
			text = fmt.Sprintf("%s message %d", tag, i)
		}
		line(map[string]any{"type": role, "cwd": "/w/app", "message": map[string]any{"role": role, "content": text}})
	}
	p := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "-w-app", id+".jsonl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, updated, updated); err != nil {
		t.Fatal(err)
	}
}

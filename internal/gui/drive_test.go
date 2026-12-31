package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"sessionbridge/internal/app"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/googletest"
)

func TestDriveEndpoints(t *testing.T) {
	googletest.Start(t)
	keyring.MockInitWithError(os.ErrPermission) // the token goes to secrets.json, the harder case to keep quiet about
	defer keyring.MockInit()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, googleauth.ClientFile),
		[]byte(`{"installed":{"client_id":"`+googletest.Client.ID+`","client_secret":"`+googletest.Client.Secret+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	svc, err := app.New(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := newServer(svc, "")
	opened := ""
	s.openPage = func(page string) error { opened = page; googletest.Browse(page); return nil }
	h := s.routes()
	var seen strings.Builder // everything the page ever received
	do := func(method, path, body, token string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = "127.0.0.1:1"
		req.Header.Set("X-SB-Token", token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		seen.Write(rec.Body.Bytes())
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	for _, p := range []string{"connect", "folders", "use", "disconnect"} {
		if code, _ := do(http.MethodPost, "/api/drive/"+p, "{}", "wrong"); code != http.StatusUnauthorized {
			t.Errorf("%s without the token: %d", p, code)
		}
	}
	if code, _ := do(http.MethodGet, "/api/drive/connect", "", s.token); code != http.StatusMethodNotAllowed {
		t.Errorf("GET connect: %d", code)
	}
	if code, _ := do(http.MethodGet, "/api/drive/folders", "", s.token); code != http.StatusBadGateway {
		t.Errorf("folders before connecting: %d", code)
	}

	code, out := do(http.MethodPost, "/api/drive/connect", "{}", s.token)
	if code != http.StatusAccepted {
		t.Fatalf("connect: %d %v", code, out)
	}
	job := out["job_id"].(string)
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, out = do(http.MethodGet, "/api/jobs/"+job, "", s.token); out["done"] == true {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sign-in did not finish")
		}
	}
	if out["error"] != nil || !strings.HasPrefix(opened, googleauth.AuthURL) {
		t.Fatalf("connect result %v, opened %q", out, opened)
	}
	_, made := do(http.MethodPost, "/api/drive/folders", `{"name":"Work"}`, s.token)
	id, _ := made["id"].(string)
	if code, out := do(http.MethodPost, "/api/drive/use", `{"folder_id":"`+id+`","passphrase":"short"}`, s.token); code != http.StatusBadGateway || svc.SecretFlags().HasArchivePassphrase {
		t.Fatalf("short passphrase: %d %v", code, out)
	}
	if code, out := do(http.MethodPost, "/api/drive/use", `{"folder_id":"`+id+`","passphrase":"a very private phrase"}`, s.token); code != http.StatusOK {
		t.Fatalf("use: %d %v", code, out)
	}
	if code, out := do(http.MethodPost, "/api/remote/test", "", s.token); code != http.StatusOK || out["writable"] != true {
		t.Fatalf("test: %d %v", code, out)
	}
	do(http.MethodGet, "/api/bootstrap", "", s.token)
	if _, st := do(http.MethodGet, "/api/drive/status", "", s.token); st["active"] != true || st["token_in_file"] != true {
		t.Fatalf("status %v", st)
	}
	if code, out := do(http.MethodPost, "/api/drive/disconnect", `{"everywhere":true}`, s.token); code != http.StatusOK || svc.DriveStatus().Connected {
		t.Fatalf("disconnect: %d %v", code, out)
	}
	for _, secret := range []string{"refresh-", "access-", "a very private phrase", googletest.Client.Secret} {
		if strings.Contains(seen.String(), secret) {
			t.Errorf("the page received %q", secret)
		}
	}
}

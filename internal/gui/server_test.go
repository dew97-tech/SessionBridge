package gui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"sessionbridge/internal/app"
)

func TestGUIServerAuthBootstrapAndSecretRedaction(t *testing.T) {
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	pw := "top-secret-vpc-password"
	if err := svc.UpdateSecrets(&pw, nil, nil); err != nil {
		t.Fatal(err)
	}

	s := newServer(svc, "127.0.0.1:8080")
	h := s.routes()

	// Unauthenticated API request must be rejected.
	req := httptest.NewRequest(http.MethodGet, "/api/bootstrap", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Authenticated bootstrap must never expose plaintext password.
	req = httptest.NewRequest(http.MethodGet, "/api/bootstrap", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with token, got %d (%s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, pw) {
		t.Fatal("plaintext password leaked in /api/bootstrap response")
	}
	if !strings.Contains(body, `"has_remote_password":true`) {
		t.Fatalf("expected has_remote_password:true, got %s", body)
	}

	// Mutating endpoints must reject GET requests even with a valid session cookie.
	for _, route := range []string{
		"/api/ui/quit",
		"/api/sync/run",
		"/api/pathmap/sync",
		"/api/remote/rename-dir",
		"/api/archives/delete",
		"/api/history/clear",
	} {
		req = httptest.NewRequest(http.MethodGet, route, nil)
		req.Host = "127.0.0.1:8080"
		req.AddCookie(&http.Cookie{Name: "sb_token", Value: s.token})
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405 on GET %s, got %d", route, rec.Code)
		}
	}

	// POST /api/history/clear succeeds cleanly even when history.jsonl does not yet exist.
	req = httptest.NewRequest(http.MethodPost, "/api/history/clear", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST /api/history/clear, got %d (%s)", rec.Code, rec.Body.String())
	}

	// POST /api/archives/delete rejects empty or outside-dest paths cleanly.
	req = httptest.NewRequest(http.MethodPost, "/api/archives/delete", strings.NewReader(`{"path":"/etc/passwd"}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 rejecting invalid archive delete path, got %d (%s)", rec.Code, rec.Body.String())
	}

	// GET /api/sync/status and /api/autosync respond cleanly with token.
	for _, route := range []string{"/api/sync/status", "/api/autosync"} {
		req = httptest.NewRequest(http.MethodGet, route, nil)
		req.Host = "127.0.0.1:8080"
		req.Header.Set("X-SB-Token", s.token)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on GET %s, got %d (%s)", route, rec.Code, rec.Body.String())
		}
	}

	// Switch to TUI endpoint sets switchTUI flag.
	swBody, _ := json.Marshal(map[string]bool{"persist": false})
	req = httptest.NewRequest(http.MethodPost, "/api/ui/switch-tui", bytes.NewReader(swBody))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !s.switchTUI {
		t.Fatalf("switch-tui failed: code=%d switchTUI=%v", rec.Code, s.switchTUI)
	}
}

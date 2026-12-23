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
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/restore"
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
	var boot map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &boot); err != nil {
		t.Fatalf("unmarshal /api/bootstrap: %v", err)
	}
	if _, ok := boot["sessions"]; !ok {
		t.Fatalf("expected sessions key in /api/bootstrap response, got %s", body)
	}
	if _, ok := boot["known_folders"]; !ok {
		t.Fatalf("expected known_folders key in /api/bootstrap response, got %s", body)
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

func TestRestoreSummaryJSONAndWriteJSONErrorHandling(t *testing.T) {
	sum := &app.RestoreSummary{
		Archive:  "/tmp/test.sbak.tar.gz",
		SourceOS: "linux",
		TargetOS: "linux",
		DryRun:   true,
		Policy:   "smart",
		Added:    1,
		Plan: []restore.RootPlan{
			{
				Profile: "claude-code",
				RootID:  "home",
				Dir:     "/tmp/claude",
				Root: profile.Root{
					ID:         "home",
					Candidates: func() []string { return []string{"/tmp/claude"} },
				},
				Add: []string{"projects/demo/abc.jsonl"},
				Rewrite: map[string]pathmap.Rewrite{
					"projects/demo/abc.jsonl": func(s string) (string, bool) { return s, true },
				},
			},
		},
	}

	b, err := json.Marshal(sum)
	if err != nil {
		t.Fatalf("json.Marshal(RestoreSummary) failed: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("unmarshal marshaled RestoreSummary failed: %v", err)
	}
	if decoded["policy"] != "smart" {
		t.Fatalf("expected policy=smart, got %v", decoded["policy"])
	}
	if strings.Contains(string(b), `"Candidates"`) || strings.Contains(string(b), `"Rewrite"`) {
		t.Fatalf("unexpected function fields serialized in RestoreSummary: %s", string(b))
	}

	// writeJSON must return 500 JSON error instead of empty 200 OK if marshaling fails.
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]any{"bad": func() {}})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on marshal failure, got %d", rec.Code)
	}
	var errBody map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil || errBody["error"] == nil {
		t.Fatalf("expected valid JSON error body, got %q (err=%v)", rec.Body.String(), err)
	}
}

func TestKillProcessEndpoint(t *testing.T) {
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}

	procs := []proc.Process{
		{PID: 4242, Name: "claude", Exe: "/home/user/.local/share/claude/versions/1.0.0", Args: []string{"claude"}},
		{PID: 5151, Name: "sidecar_sdk", Exe: "/opt/antigravity/sidecar_sdk", Args: []string{"/opt/antigravity/sidecar_sdk"}},
	}
	var killed []int
	svc.SetProcHooks(
		func() ([]proc.Process, error) {
			var alive []proc.Process
			for _, pr := range procs {
				skip := false
				for _, k := range killed {
					if pr.PID == k {
						skip = true
						break
					}
				}
				if !skip {
					alive = append(alive, pr)
				}
			}
			return alive, nil
		},
		func(pid int) error {
			killed = append(killed, pid)
			return nil
		},
	)

	s := newServer(svc, "127.0.0.1:8080")
	h := s.routes()

	// GET must be rejected.
	req := httptest.NewRequest(http.MethodGet, "/api/processes/kill", nil)
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on GET /api/processes/kill, got %d", rec.Code)
	}

	// Missing profile must return 400.
	req = httptest.NewRequest(http.MethodPost, "/api/processes/kill", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty profile, got %d", rec.Code)
	}

	// Unknown profile must return 400.
	req = httptest.NewRequest(http.MethodPost, "/api/processes/kill", strings.NewReader(`{"profile":"nope"}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown profile, got %d", rec.Code)
	}

	// Kill claude-code: should kill PID 4242 and leave antigravity running.
	req = httptest.NewRequest(http.MethodPost, "/api/processes/kill", strings.NewReader(`{"profile":"claude-code"}`))
	req.Host = "127.0.0.1:8080"
	req.Header.Set("X-SB-Token", s.token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 killing claude-code, got %d (%s)", rec.Code, rec.Body.String())
	}
	var res app.KillAppResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal kill result: %v", err)
	}
	if res.Killed != 1 || len(killed) != 1 || killed[0] != 4242 {
		t.Fatalf("expected PID 4242 killed once, got killed=%v res=%+v", killed, res)
	}
	if len(res.Running["claude-code"]) != 0 {
		t.Fatalf("expected claude-code cleared from running map, got %+v", res.Running)
	}
	if len(res.Running["antigravity"]) == 0 {
		t.Fatalf("expected antigravity still running, got %+v", res.Running)
	}
}

func TestLaunchTokenWorksOnce(t *testing.T) {
	svc, err := app.New(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := newServer(svc, "127.0.0.1:8080")
	h := s.routes()
	open := func(url string, c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		req.Host = "127.0.0.1:8080"
		if c != nil {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	url := "/?launch=" + s.launch
	if rec := open("/?launch=", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("empty launch token: %d", rec.Code)
	}
	first := open(url, nil)
	if first.Code != http.StatusOK || len(first.Result().Cookies()) != 1 {
		t.Fatalf("first open: %d", first.Code)
	}
	if rec := open(url, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("launch link worked twice: %d", rec.Code)
	}
	if rec := open("/?launch=", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("empty launch token after use: %d", rec.Code)
	}
	if rec := open(url, first.Result().Cookies()[0]); rec.Code != http.StatusOK {
		t.Fatalf("reload with cookie: %d", rec.Code)
	}
}

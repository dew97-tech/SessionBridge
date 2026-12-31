// Package gui provides SessionBridge's pure-Go embedded Desktop UI over a loopback HTTP/SSE server.
package gui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"sessionbridge/internal/app"
	"sessionbridge/internal/archive"
	"sessionbridge/internal/browser"
	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
	"sessionbridge/internal/update"
)

//go:embed static
var staticFS embed.FS

// Result reports how the GUI session ended.
type Result struct {
	SwitchToTUI bool
}

// Options configures GUI server startup.
type Options struct {
	ListenAddr string // defaults to "127.0.0.1:0"
	NoOpen     bool   // do not launch browser window (for headless/automated verification)
}

type jobState struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Done     bool             `json:"done"`
	Progress progress.Event   `json:"progress"`
	Result   any              `json:"result,omitempty"`
	Error    *app.FriendlyErr `json:"error,omitempty"`
	subs     map[chan jobSnapshot]bool
}

type jobSnapshot struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Done     bool             `json:"done"`
	Progress progress.Event   `json:"progress"`
	Result   any              `json:"result,omitempty"`
	Error    *app.FriendlyErr `json:"error,omitempty"`
}

type server struct {
	svc       *app.Service
	token     string
	launch    string
	host      string
	mu        sync.Mutex
	jobs      map[string]*jobState
	switchTUI bool
	shutdown  func()

	openPage    func(string) error // shows a web page in the user's own browser
	relaunchExe string             // set after an update installs a new binary
}

// Run starts the loopback HTTP server, launches a chromeless desktop window, and blocks until
// the user closes the window, clicks Terminal UI, quits, or interrupts the process.
func Run(svc *app.Service) (Result, error) {
	return RunWithOptions(svc, Options{})
}

// RunWithOptions starts the GUI server with custom listen/launch options.
func RunWithOptions(svc *app.Service, opts Options) (Result, error) {
	addr := opts.ListenAddr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return Result{}, err
	}
	s := newServer(svc, ln.Addr().String())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.shutdown = cancel

	httpSrv := &http.Server{Handler: s.routes()}
	go func() {
		<-ctx.Done()
		shCtx, shCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shCancel()
		_ = httpSrv.Shutdown(shCtx)
	}()

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	param := "launch=" + s.launch
	if opts.NoOpen {
		param = "token=" + s.token
	}
	url := fmt.Sprintf("http://%s/?%s", ln.Addr().String(), param)
	if v := os.Getenv("SB_START_VIEW"); v != "" {
		url += "&view=" + neturl.QueryEscape(v)
	}
	if os.Getenv("SB_RELAUNCH") == "1" {
		time.Sleep(relaunchDelay)
	}
	var cmd *exec.Cmd
	var trackable bool
	if !opts.NoOpen {
		profileDir := filepath.Join(filepath.Dir(svc.ConfigPath()), "gui-profile")
		cmd, trackable = launchWindow(url, profileDir)
		fmt.Printf("SessionBridge Desktop UI running at http://%s/\n", ln.Addr().String())
	} else {
		fmt.Printf("SessionBridge Desktop UI running at %s\n", url)
	}

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	if trackable && cmd != nil {
		winDone := make(chan error, 1)
		go func() { winDone <- cmd.Wait() }()
		started := time.Now()
		select {
		case <-ctx.Done():
		case <-sigCh:
			cancel()
		case err := <-errCh:
			return Result{SwitchToTUI: s.switchTUI}, err
		case <-winDone:
			// If Chromium attached to an existing process and returned immediately (<1.5s),
			// keep serving until explicit Quit, Switch, or Ctrl+C.
			if time.Since(started) >= 1500*time.Millisecond {
				cancel()
			} else {
				select {
				case <-ctx.Done():
				case <-sigCh:
					cancel()
				}
			}
		}
	} else {
		select {
		case <-ctx.Done():
		case <-sigCh:
			cancel()
		case err := <-errCh:
			return Result{SwitchToTUI: s.switchTUI}, err
		}
	}

	<-errCh
	return Result{SwitchToTUI: s.switchTUI}, nil
}

func newServer(svc *app.Service, host string) *server {
	return &server{
		openPage: browser.Open,
		svc:      svc,
		token:    newToken(),
		launch:   newToken(),
		host:     host,
		jobs:     map[string]*jobState{},
	}
}

func newToken() string {
	var b [24]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (s *server) useLaunchToken(tok string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.launch == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(s.launch)) != 1 {
		return false
	}
	s.launch = ""
	return true
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	fileSrv := http.FileServer(http.FS(sub))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			fileSrv.ServeHTTP(w, r)
			return
		}
		q := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(q.Get("token")), []byte(s.token)) == 1 || s.useLaunchToken(q.Get("launch")) {
			http.SetCookie(w, &http.Cookie{
				Name:     "sb_token",
				Value:    s.token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
		} else if !s.validCookie(r) {
			http.Error(w, "Unauthorized: open SessionBridge from the launched URL.", http.StatusUnauthorized)
			return
		}
		data, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		html := strings.Replace(string(data), "__SB_TOKEN__", s.token, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(html))
	})

	mux.HandleFunc("/api/bootstrap", s.auth(s.handleBootstrap))
	mux.HandleFunc("/api/discover", s.auth(s.handleDiscover))
	mux.HandleFunc("/api/sessions", s.auth(s.handleSessions))
	mux.HandleFunc("/api/sessions/delete", s.auth(s.post(s.handleDeleteSession)))
	mux.HandleFunc("/api/sessions/delete-batch", s.auth(s.post(s.handleDeleteSessionsBatch)))
	mux.HandleFunc("/api/processes", s.auth(s.handleProcesses))
	mux.HandleFunc("/api/processes/kill", s.auth(s.post(s.handleKillProcess)))
	mux.HandleFunc("/api/archives", s.auth(s.handleArchives))
	mux.HandleFunc("/api/archives/clean", s.auth(s.post(s.handleCleanArchive)))
	mux.HandleFunc("/api/archives/delete", s.auth(s.post(s.handleDeleteLocalArchive)))
	mux.HandleFunc("/api/verify", s.auth(s.post(s.handleVerify)))
	mux.HandleFunc("/api/backup", s.auth(s.post(s.handleBackup)))
	mux.HandleFunc("/api/restore/preflight", s.auth(s.post(s.handleRestorePreflight)))
	mux.HandleFunc("/api/restore/plan", s.auth(s.post(s.handleRestorePlan)))
	mux.HandleFunc("/api/restore/apply", s.auth(s.post(s.handleRestoreApply)))
	mux.HandleFunc("/api/remote/test", s.auth(s.post(s.handleRemoteTest)))
	mux.HandleFunc("/api/remote/rename-dir", s.auth(s.post(s.handleRemoteRenameDir)))
	mux.HandleFunc("/api/remote/upload", s.auth(s.post(s.handleRemoteUpload)))
	mux.HandleFunc("/api/remote/download", s.auth(s.post(s.handleRemoteDownload)))
	mux.HandleFunc("/api/remote/delete", s.auth(s.post(s.handleRemoteDelete)))
	mux.HandleFunc("/api/drive/status", s.auth(s.handleDriveStatus))
	mux.HandleFunc("/api/drive/connect", s.auth(s.post(s.handleDriveConnect)))
	mux.HandleFunc("/api/drive/folders", s.auth(s.handleDriveFolders))
	mux.HandleFunc("/api/drive/use", s.auth(s.post(s.handleDriveUse)))
	mux.HandleFunc("/api/drive/disconnect", s.auth(s.post(s.handleDriveDisconnect)))
	mux.HandleFunc("/api/passphrase/new", s.auth(s.post(s.handleNewPassphrase)))
	mux.HandleFunc("/api/history", s.auth(s.handleHistory))
	mux.HandleFunc("/api/history/clear", s.auth(s.post(s.handleHistoryClear)))
	mux.HandleFunc("/api/rollback", s.auth(s.post(s.handleRollback)))
	mux.HandleFunc("/api/clean", s.auth(s.post(s.handleClean)))
	mux.HandleFunc("/api/config", s.auth(s.post(s.handleConfig)))
	mux.HandleFunc("/api/pathmap", s.auth(s.post(s.handlePathMap)))
	mux.HandleFunc("/api/pathmap/sync", s.auth(s.post(s.handleSyncPathMap)))
	mux.HandleFunc("/api/sync/status", s.auth(s.handleSyncStatus))
	mux.HandleFunc("/api/sync/run", s.auth(s.post(s.handleSyncRun)))
	mux.HandleFunc("/api/sync/compare", s.auth(s.handleSyncCompare))
	mux.HandleFunc("/api/sync/resolve", s.auth(s.post(s.handleSyncResolve)))
	mux.HandleFunc("/api/chat/preview", s.auth(s.handleChatPreview))
	mux.HandleFunc("/api/chat/search", s.auth(s.handleChatSearch))
	mux.HandleFunc("/api/autosync", s.auth(s.handleAutoSync))
	mux.HandleFunc("/api/presets", s.auth(s.post(s.handlePresets)))
	mux.HandleFunc("/api/presets/run", s.auth(s.post(s.handleRunPreset)))
	mux.HandleFunc("/api/fs/browse", s.auth(s.handleBrowse))
	mux.HandleFunc("/api/fs/pick", s.auth(s.post(s.handlePickFolder)))
	mux.HandleFunc("/api/ui/switch-tui", s.auth(s.post(s.handleSwitchTUI)))
	mux.HandleFunc("/api/ui/quit", s.auth(s.post(s.handleQuit)))
	mux.HandleFunc("/api/update/check", s.auth(s.post(s.handleUpdateCheck)))
	mux.HandleFunc("/api/update/apply", s.auth(s.post(s.handleUpdateApply)))
	mux.HandleFunc("/api/ui/relaunch", s.auth(s.post(s.handleRelaunch)))
	mux.HandleFunc("/api/dev/rebuild", s.auth(s.post(s.handleRebuild)))
	mux.HandleFunc("/api/jobs/", s.auth(s.handleJobs))

	return s.hostGuard(mux)
}

func (s *server) hostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.host != "" && r.Host != s.host && !strings.HasPrefix(r.Host, "127.0.0.1:") && !strings.HasPrefix(r.Host, "localhost:") {
			http.Error(w, "Forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) validCookie(r *http.Request) bool {
	c, err := r.Cookie("sb_token")
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.token)) == 1
}

func (s *server) post(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, errors.New("POST required"))
			return
		}
		next(w, r)
	}
}

func (s *server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hdr := r.Header.Get("X-SB-Token")
		hdrOK := subtle.ConstantTimeCompare([]byte(hdr), []byte(s.token)) == 1
		if r.Method != http.MethodGet && !hdrOK {
			writeErr(w, http.StatusUnauthorized, errors.New("missing or invalid X-SB-Token"))
			return
		}
		if r.Method == http.MethodGet && !hdrOK && !s.validCookie(r) {
			writeErr(w, http.StatusUnauthorized, errors.New("unauthorized"))
			return
		}
		next(w, r)
	}
}

func (s *server) startJob(kind string, fn func(prog progress.Func) (any, error)) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	id := fmt.Sprintf("job-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b[:]))
	js := &jobState{ID: id, Kind: kind, subs: map[chan jobSnapshot]bool{}}

	s.mu.Lock()
	s.jobs[id] = js
	s.mu.Unlock()

	broadcast := func(snap jobSnapshot) {
		s.mu.Lock()
		for ch := range js.subs {
			// A slow reader skips old progress, never the latest message: the last one says "done".
			// Only this function sends, under s.mu, so there is room after taking one out.
			select {
			case ch <- snap:
			default:
				select {
				case <-ch:
				default:
				}
				ch <- snap
			}
		}
		s.mu.Unlock()
	}

	go func() {
		res, err := fn(func(ev progress.Event) {
			s.mu.Lock()
			js.Progress = ev
			snap := jobSnapshot{ID: js.ID, Kind: js.Kind, Progress: ev}
			s.mu.Unlock()
			broadcast(snap)
		})
		s.mu.Lock()
		js.Done = true
		js.Result = res
		if err != nil {
			fe := app.FriendlyError(err)
			js.Error = &fe
		}
		snap := jobSnapshot{ID: js.ID, Kind: js.Kind, Done: true, Progress: js.Progress, Result: js.Result, Error: js.Error}
		s.mu.Unlock()
		broadcast(snap)
	}()
	return id
}

func (s *server) handleJobs(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/jobs/")
	if strings.HasSuffix(rest, "/events") {
		id := strings.TrimSuffix(rest, "/events")
		s.mu.Lock()
		js, ok := s.jobs[id]
		if !ok {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, errors.New("job not found"))
			return
		}
		ch := make(chan jobSnapshot, 16)
		js.subs[ch] = true
		initial := jobSnapshot{ID: js.ID, Kind: js.Kind, Done: js.Done, Progress: js.Progress, Result: js.Result, Error: js.Error}
		s.mu.Unlock()

		defer func() {
			s.mu.Lock()
			delete(js.subs, ch)
			s.mu.Unlock()
		}()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, _ := w.(http.Flusher)

		send := func(snap jobSnapshot) bool {
			b, err := json.Marshal(snap)
			if err != nil {
				b, _ = json.Marshal(jobSnapshot{
					ID:   snap.ID,
					Kind: snap.Kind,
					Done: true,
					Error: &app.FriendlyErr{
						Summary: "Failed to encode job result",
						Hint:    err.Error(),
					},
				})
				snap.Done = true
			}
			_, err = fmt.Fprintf(w, "data: %s\n\n", b)
			if err != nil {
				return false
			}
			if flusher != nil {
				flusher.Flush()
			}
			return !snap.Done
		}
		if !send(initial) {
			return
		}
		for {
			select {
			case <-r.Context().Done():
				return
			case snap := <-ch:
				if !send(snap) {
					return
				}
			}
		}
	}

	s.mu.Lock()
	js, ok := s.jobs[rest]
	var snap jobSnapshot
	if ok {
		snap = jobSnapshot{ID: js.ID, Kind: js.Kind, Done: js.Done, Progress: js.Progress, Result: js.Result, Error: js.Error}
	}
	s.mu.Unlock()
	if !ok {
		writeErr(w, http.StatusNotFound, errors.New("job not found"))
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	profs, running, _ := s.svc.Discover()
	journals, _ := s.svc.ListJournals()
	sessions, _ := s.svc.ScanSessions(nil)
	writeJSON(w, http.StatusOK, map[string]any{
		"os":            s.svc.OSInfo(),
		"build":         update.Current().Short(),
		"can_rebuild":   update.CanRebuild(),
		"config":        s.svc.Config(),
		"secrets":       s.svc.SecretFlags(),
		"drive":         s.svc.DriveStatus(),
		"state":         s.svc.State(),
		"profiles":      profs,
		"running":       running,
		"journals":      journals,
		"sessions":      sessions,
		"known_folders": s.svc.KnownProjectFoldersFrom(sessions),
	})
}

func (s *server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	profs, running, err := s.svc.Discover()
	if err != nil && len(profs) == 0 {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": profs, "running": running})
}

func (s *server) handleSessions(w http.ResponseWriter, r *http.Request) {
	var profs []string
	if p := r.URL.Query().Get("profile"); p != "" {
		profs = strings.Split(p, ",")
	}
	ss, err := s.svc.ScanSessions(profs)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": ss})
}

func (s *server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, errors.New("POST required"))
		return
	}
	var req app.DeleteSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	res, err := s.svc.DeleteSession(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleDeleteSessionsBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, errors.New("POST required"))
		return
	}
	var req app.DeleteSessionsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	// Runs as a job so the page can show a progress bar, one step per session.
	id := s.startJob("delete", func(prog progress.Func) (any, error) {
		req.Progress = prog
		return s.svc.DeleteSessions(req)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleProcesses(w http.ResponseWriter, r *http.Request) {
	running, err := s.svc.RunningApps()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"running": running})
}

func (s *server) handleKillProcess(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile string `json:"profile"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	req.Profile = strings.TrimSpace(req.Profile)
	if req.Profile == "" {
		writeErr(w, http.StatusBadRequest, errors.New("profile is required"))
		return
	}
	res, err := s.svc.KillApp(req.Profile)
	if err != nil {
		if res == nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleArchives(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("source")
	dest := r.URL.Query().Get("dest")
	if src == "remote" {
		ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
		defer cancel()
		rem, err := s.svc.RemoteList(ctx)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"remote": rem})
		return
	}
	loc, err := s.svc.ListLocalArchives(dest)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if r.URL.Query().Get("refresh") == "1" {
		s.svc.InvalidateRemoteCache()
	}
	loc = s.svc.AnnotateLocalArchivesWithVPS(r.Context(), loc)
	writeJSON(w, http.StatusOK, map[string]any{"local": loc})
}

func (s *server) handleCleanArchive(w http.ResponseWriter, r *http.Request) {
	var req app.CleanArchiveRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("clean-archive", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		return s.svc.CleanArchive(ctx, req, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleDeleteLocalArchive(w http.ResponseWriter, r *http.Request) {
	var req app.DeleteArchiveRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	res, err := s.svc.DeleteLocalArchive(ctx, req)
	if err != nil {
		status := http.StatusBadRequest
		if res != nil && res.LocalDeleted {
			status = http.StatusBadGateway
		}
		writeErr(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("verify", func(prog progress.Func) (any, error) {
		return s.svc.VerifyArchive(req.Path, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleBackup(w http.ResponseWriter, r *http.Request) {
	var req app.BackupRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("backup", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		return s.svc.RunBackup(ctx, req, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleRestorePreflight(w http.ResponseWriter, r *http.Request) {
	var req app.RestoreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	rep, err := s.svc.PreflightRestore(req)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	// Also resolve default targets for each selected session for the Batch Mapper UI.
	defaults := map[string]string{}
	if mf, _, merr := archive.ReadSidecarOrManifest(req.Archive); merr == nil {
		pm := s.svc.Config().PathMap
		sel := map[string]bool{}
		for _, k := range req.Sessions {
			sel[k] = true
		}
		for _, sess := range mf.Sessions {
			if len(sel) == 0 || sel[sess.Key] {
				if def, ok := restore.DefaultTarget(sess, mf.OS, pm); ok {
					defaults[sess.Key] = def
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"preflight": rep, "default_targets": defaults})
}

func (s *server) handleRestorePlan(w http.ResponseWriter, r *http.Request) {
	var req app.RestoreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	sum, err := s.svc.PlanRestore(req, nil)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *server) handleRestoreApply(w http.ResponseWriter, r *http.Request) {
	var req app.RestoreRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("restore", func(prog progress.Func) (any, error) {
		return s.svc.ApplyRestore(req, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleRemoteTest(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	res, err := s.svc.RemoteTest(ctx)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleRemoteRenameDir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewDir string `json:"new_dir"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	renamed, err := s.svc.RenameRemoteFolder(ctx, req.NewDir)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"remote_dir": renamed,
		"config":     s.svc.Config(),
	})
}

func (s *server) handleRemoteUpload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("upload", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		p, err := s.svc.RemoteUpload(ctx, req.Path, prog)
		if err != nil {
			return nil, err
		}
		return map[string]string{"remote_path": p}, nil
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleRemoteDownload(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		AllowPlain bool   `json:"allow_plain,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("download", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		localPath, err := s.svc.RemoteDownload(ctx, req.Name, req.AllowPlain, prog)
		if err != nil {
			return nil, err
		}
		mf, _, _ := archive.ReadSidecarOrManifest(localPath)
		return map[string]any{"local_path": localPath, "manifest": mf}, nil
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleRemoteDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	if err := s.svc.RemoteDelete(ctx, req.Name); err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) handleHistory(w http.ResponseWriter, r *http.Request) {
	entries, err := s.svc.History(100)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	journals, _ := s.svc.ListJournals()
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":  entries,
		"journals": journals,
	})
}

func (s *server) handleHistoryClear(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.ClearHistory(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) handleRollback(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Journal string `json:"journal"`
		Yes     bool   `json:"yes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if !req.Yes {
		res, err := s.svc.Rollback(req.Journal, false, nil)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
		return
	}
	id := s.startJob("rollback", func(prog progress.Func) (any, error) {
		return s.svc.Rollback(req.Journal, true, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleClean(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OlderThanDays int  `json:"older_than_days"`
		Yes           bool `json:"yes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	d := time.Duration(req.OlderThanDays) * 24 * time.Hour
	res, err := s.svc.CleanLeftovers(d, req.Yes)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Config              *config.Config `json:"config,omitempty"`
		RemotePassword      *string        `json:"remote_password,omitempty"`
		RemoteKeyPassphrase *string        `json:"remote_key_passphrase,omitempty"`
		ArchivePassphrase   *string        `json:"archive_passphrase,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if req.Config != nil {
		if err := s.svc.SaveConfig(*req.Config); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
	}
	if req.RemotePassword != nil || req.RemoteKeyPassphrase != nil || req.ArchivePassphrase != nil {
		if err := s.svc.UpdateSecrets(req.RemotePassword, req.RemoteKeyPassphrase, req.ArchivePassphrase); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"config":  s.svc.Config(),
		"secrets": s.svc.SecretFlags(),
	})
}

func (s *server) handlePathMap(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Windows string      `json:"windows,omitempty"`
		Linux   string      `json:"linux,omitempty"`
		Pairs   pathmap.Map `json:"pairs,omitempty"`
		Replace bool        `json:"replace,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	cfg := s.svc.Config()
	if req.Replace {
		cfg.PathMap = req.Pairs
	} else if req.Windows != "" && req.Linux != "" {
		updated := false
		for i, p := range cfg.PathMap {
			if strings.EqualFold(p.Windows, req.Windows) || p.Linux == req.Linux {
				cfg.PathMap[i] = pathmap.Pair{Windows: req.Windows, Linux: req.Linux}
				updated = true
				break
			}
		}
		if !updated {
			cfg.PathMap = append(cfg.PathMap, pathmap.Pair{Windows: req.Windows, Linux: req.Linux})
		}
	}
	if err := s.svc.SaveConfig(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pathmap": cfg.PathMap})
}

func (s *server) handleSyncPathMap(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	res, err := s.svc.SyncPathMap(ctx)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	st, err := s.svc.SyncStatus(ctx)
	if err != nil && st == nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *server) handleSyncRun(w http.ResponseWriter, r *http.Request) {
	var req app.SyncRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("sync", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		return s.svc.RunSync(ctx, req, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleSyncCompare(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	res, err := s.svc.CompareConflict(ctx, r.URL.Query().Get("key"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleSyncResolve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key    string `json:"key"`
		Choice string `json:"choice"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("resolve", func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		return map[string]string{"choice": req.Choice}, s.svc.ResolveConflict(ctx, req.Key, req.Choice, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleChatSearch(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	hits, err := s.svc.SearchChats(ctx, r.URL.Query().Get("q"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hits": hits})
}

func (s *server) handleChatPreview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.svc.PreviewChat(q.Get("key"), q.Get("archive"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleAutoSync(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.svc.AutoSyncStatus())
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, errors.New("GET or POST required"))
		return
	}
	var req struct {
		Enabled         bool `json:"enabled"`
		IntervalMinutes int  `json:"interval_minutes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if !req.Enabled {
		if err := s.svc.UninstallAutoSync(); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, s.svc.AutoSyncStatus())
		return
	}
	st, err := s.svc.InstallAutoSync(req.IntervalMinutes, "")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *server) handlePresets(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Preset config.Preset `json:"preset"`
		Delete string        `json:"delete,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	cfg := s.svc.Config()
	if cfg.Presets == nil {
		cfg.Presets = map[string]config.Preset{}
	}
	if req.Delete != "" {
		delete(cfg.Presets, req.Delete)
	} else if req.Preset.Name != "" {
		cfg.Presets[req.Preset.Name] = req.Preset
	}
	if err := s.svc.SaveConfig(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"presets": cfg.Presets})
}

func (s *server) handleRunPreset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	id := s.startJob("preset:"+req.Name, func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.TransferTimeout())
		defer cancel()
		return s.svc.RunPreset(ctx, req.Name, prog)
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleBrowse(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	ents, cur, err := s.svc.BrowseDir(p)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": ents, "current": cur})
}

func (s *server) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title   string `json:"title"`
		Initial string `json:"initial"`
	}
	_ = decodeJSON(r, &req)
	if req.Title == "" {
		req.Title = "Choose Folder"
	}
	p, cancelled, err := pickFolderNative(req.Title, req.Initial)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"unavailable": true, "reason": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": p, "cancelled": cancelled})
}

func (s *server) handleSwitchTUI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Persist bool `json:"persist"`
	}
	_ = decodeJSON(r, &req)
	if req.Persist {
		cfg := s.svc.Config()
		cfg.UIMode = config.UIModeTUI
		_ = s.svc.SaveConfig(cfg)
	}
	s.switchTUI = true
	writeJSON(w, http.StatusOK, map[string]bool{"switching": true})
	if s.shutdown != nil {
		go func() {
			time.Sleep(80 * time.Millisecond)
			s.shutdown()
		}()
	}
}

func (s *server) handleQuit(w http.ResponseWriter, r *http.Request) {
	s.switchTUI = false
	writeJSON(w, http.StatusOK, map[string]bool{"quitting": true})
	if s.shutdown != nil {
		go func() {
			time.Sleep(80 * time.Millisecond)
			s.shutdown()
		}()
	}
}

func decodeJSON(r *http.Request, dst any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil
	}
	return json.Unmarshal(b, dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		b, _ = json.Marshal(map[string]any{
			"error": app.FriendlyErr{
				Summary: "Internal serialization error",
				Hint:    err.Error(),
			},
		})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(b)
	_, _ = w.Write([]byte("\n"))
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": app.FriendlyError(err)})
}

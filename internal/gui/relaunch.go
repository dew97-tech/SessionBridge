package gui

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"time"

	"sessionbridge/internal/app"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/update"
)

// Repoint makes the desktop launcher and, when installed, background auto-sync run exe.
func Repoint(svc *app.Service, exe string) error {
	if _, err := InstallDesktop(exe); err != nil {
		return err
	}
	if st := svc.AutoSyncStatus(); st.Installed {
		if _, err := svc.InstallAutoSync(st.IntervalMinutes, exe); err != nil {
			return err
		}
	}
	return nil
}

// relaunchDelay lets the old window and its Chromium profile close before the new one opens.
// shortcut: fixed wait instead of watching the old PID; upgrade if relaunch ever opens a second window.
const relaunchDelay = 2500 * time.Millisecond

func (s *server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	st, err := update.Check(ctx)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": st, "current_label": st.Current.Short()})
}

func (s *server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	s.installJob(w, "update", update.Apply)
}

// handleRebuild builds the local clone as it is and installs it; the page then calls relaunch.
func (s *server) handleRebuild(w http.ResponseWriter, r *http.Request) {
	s.installJob(w, "rebuild", update.Rebuild)
}

func (s *server) installJob(w http.ResponseWriter, kind string, install func(context.Context, progress.Func) (string, error)) {
	id := s.startJob(kind, func(prog progress.Func) (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		exe, err := install(ctx, prog)
		if err != nil {
			return nil, err
		}
		if err := Repoint(s.svc, exe); err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.relaunchExe = exe
		s.mu.Unlock()
		return map[string]string{"installed": exe}, nil
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

// handleRelaunch starts a fresh copy (the just-installed one after an update) and exits this one.
func (s *server) handleRelaunch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		View string `json:"view"`
	}
	_ = decodeJSON(r, &req)
	s.mu.Lock()
	exe := s.relaunchExe
	s.mu.Unlock()
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
	}
	cmd := exec.Command(exe, "--gui")
	cmd.Env = append(os.Environ(), "SB_RELAUNCH=1", "SB_START_VIEW="+req.View)
	if err := cmd.Start(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	_ = cmd.Process.Release()
	writeJSON(w, http.StatusOK, map[string]bool{"relaunching": true})
	s.switchTUI = false
	if s.shutdown != nil {
		go func() {
			time.Sleep(150 * time.Millisecond)
			s.shutdown()
		}()
	}
}

package gui

import (
	"context"
	"errors"
	"net/http"

	"sessionbridge/internal/app"
	"sessionbridge/internal/progress"
)

func (s *server) handleDriveStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.DriveStatus())
}

// handleDriveConnect opens the Google page in the user's own browser, not in the app window: that has
// a profile of its own, without the user's Google sign-in and password manager.
func (s *server) handleDriveConnect(w http.ResponseWriter, r *http.Request) {
	id := s.startJob("drive-connect", func(prog progress.Func) (any, error) {
		_, err := s.svc.ConnectDrive(context.Background(), func(page string) {
			progress.Emit(prog, progress.Event{Stage: "SignIn", Label: page})
			_ = s.openPage(page) // the window also offers the link
		})
		if err != nil {
			return nil, err
		}
		return s.storage(map[string]any{}), nil
	})
	writeJSON(w, http.StatusAccepted, map[string]string{"job_id": id})
}

func (s *server) handleDriveFolders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	switch r.Method {
	case http.MethodGet:
		l, err := s.svc.DriveFolders(ctx)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"folders": l})
	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		f, err := s.svc.CreateDriveFolder(ctx, req.Name)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, f)
	default:
		writeErr(w, http.StatusMethodNotAllowed, errors.New("GET or POST required"))
	}
}

func (s *server) handleDriveUse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FolderID   string  `json:"folder_id"`
		Passphrase *string `json:"passphrase,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	info, err := s.svc.UseDriveFolder(ctx, req.FolderID, req.Passphrase)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storage(map[string]any{"chosen": info}))
}

func (s *server) handleDriveDisconnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Everywhere bool `json:"everywhere"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), s.svc.StatusTimeout())
	defer cancel()
	if err := s.svc.DisconnectDrive(ctx, req.Everywhere); err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storage(map[string]any{}))
}

// storage adds everything the page needs after the place for backups changed.
func (s *server) storage(out map[string]any) map[string]any {
	out["config"], out["secrets"], out["drive"] = s.svc.Config(), s.svc.SecretFlags(), s.svc.DriveStatus()
	return out
}

func (s *server) handleNewPassphrase(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"passphrase": app.GeneratePassphrase()})
}

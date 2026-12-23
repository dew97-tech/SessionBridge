package app

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/config"
	"sessionbridge/internal/progress"
)

// CleanArchiveRequest describes a request to remove selected sessions from an archive
// and optionally replace the matching archive on HostTier VPC.
type CleanArchiveRequest struct {
	Path          string   `json:"path"`
	RemoteName    string   `json:"remote_name,omitempty"`
	RemoveKeys    []string `json:"remove_keys"`
	ReplaceRemote bool     `json:"replace_remote"`
	AllowPlain    bool     `json:"allow_plain,omitempty"`
}

// CleanArchiveResult summarizes a completed archive-cleaning operation.
type CleanArchiveResult struct {
	Path            string            `json:"path"`
	BeforeSessions  int               `json:"before_sessions"`
	AfterSessions   int               `json:"after_sessions"`
	RemovedSessions int               `json:"removed_sessions"`
	BeforeBytes     int64             `json:"before_bytes"`
	AfterBytes      int64             `json:"after_bytes"`
	Verified        bool              `json:"verified"`
	RemoteUploaded  string            `json:"remote_uploaded,omitempty"`
	RemoteReplaced  string            `json:"remote_replaced,omitempty"`
	ElapsedMs       int64             `json:"elapsed_ms"`
	Manifest        *archive.Manifest `json:"manifest,omitempty"`
}

// CleanArchive removes selected sessions from an archive, verifies the rewritten archive,
// and optionally uploads it to replace the remote copy on HostTier VPC.
func (s *Service) CleanArchive(ctx context.Context, req CleanArchiveRequest, prog progress.Func) (*CleanArchiveResult, error) {
	if len(req.RemoveKeys) == 0 {
		return nil, errors.New("select at least one session to remove")
	}

	lock, err := config.AcquireLock(filepath.Dir(s.cfgPath))
	if err != nil {
		return nil, err
	}
	defer lock.Release()

	cfg := s.Config()
	start := time.Now()
	var absPath string
	fromRemoteCache := false

	if strings.TrimSpace(req.Path) != "" {
		absPath, err = filepath.Abs(req.Path)
		if err != nil {
			return nil, err
		}
		if !strings.HasSuffix(absPath, archive.Ext) {
			return nil, fmt.Errorf("refusing to clean non-archive path %q", filepath.Base(absPath))
		}
		if !isInsideRoot(cfg.Dest, absPath) {
			return nil, fmt.Errorf("archive path %q is outside configured destination", absPath)
		}
	} else if strings.TrimSpace(req.RemoteName) != "" {
		progress.Emit(prog, progress.Event{Stage: "Downloading", Label: req.RemoteName})
		dlPath, derr := s.RemoteDownload(ctx, strings.TrimSpace(req.RemoteName), req.AllowPlain, prog)
		if derr != nil {
			return nil, derr
		}
		absPath = dlPath
		fromRemoteCache = true
	} else {
		return nil, errors.New("archive path or remote name is required")
	}

	removeSet := make(map[string]bool, len(req.RemoveKeys))
	for _, k := range req.RemoveKeys {
		if k = strings.TrimSpace(k); k != "" {
			removeSet[k] = true
		}
	}

	pruned, err := archive.Prune(absPath, archive.TempDirForArchive(absPath, cfg.TempDir), removeSet, prog)
	if err != nil {
		s.appendHistory(config.HistoryEntry{
			Kind:      "clean-archive",
			OS:        runtime.GOOS,
			Archive:   absPath,
			ElapsedMs: time.Since(start).Milliseconds(),
			Status:    "error",
			Error:     err.Error(),
		})
		return nil, err
	}

	if !fromRemoteCache {
		s.mu.Lock()
		if s.state.VerifiedArchives == nil {
			s.state.VerifiedArchives = map[string]time.Time{}
		}
		s.state.VerifiedArchives[absPath] = time.Now().UTC()
		_ = config.SaveState(config.StatePath(s.cfgPath), s.state)
		s.mu.Unlock()
	}

	res := &CleanArchiveResult{
		Path:            absPath,
		BeforeSessions:  pruned.BeforeSessions,
		AfterSessions:   pruned.AfterSessions,
		RemovedSessions: pruned.RemovedSessions,
		BeforeBytes:     pruned.BeforeBytes,
		AfterBytes:      pruned.AfterBytes,
		Verified:        true,
		Manifest:        pruned.Manifest,
	}

	if req.ReplaceRemote {
		rpath, uerr := s.RemoteUpload(ctx, absPath, prog)
		if uerr != nil {
			res.ElapsedMs = time.Since(start).Milliseconds()
			s.appendHistory(config.HistoryEntry{
				Kind:      "clean-archive",
				OS:        runtime.GOOS,
				Archive:   absPath,
				Sessions:  pruned.AfterSessions,
				SizeBytes: pruned.AfterBytes,
				ElapsedMs: res.ElapsedMs,
				Status:    "error",
				Error:     "local archive cleaned, but server upload failed: " + uerr.Error(),
			})
			return res, fmt.Errorf("local archive cleaned, but server upload failed: %w", uerr)
		}
		res.RemoteUploaded = rpath
		oldRemote := strings.TrimSpace(req.RemoteName)
		if oldRemote != "" {
			if path.Base(rpath) != oldRemote {
				if derr := s.RemoteDelete(ctx, oldRemote); derr == nil {
					res.RemoteReplaced = oldRemote
				}
			} else {
				res.RemoteReplaced = oldRemote
			}
		}
	}

	res.ElapsedMs = time.Since(start).Milliseconds()
	s.appendHistory(config.HistoryEntry{
		Kind:      "clean-archive",
		OS:        runtime.GOOS,
		Archive:   absPath,
		Remote:    res.RemoteUploaded,
		Sessions:  pruned.AfterSessions,
		SizeBytes: pruned.AfterBytes,
		ElapsedMs: res.ElapsedMs,
		Status:    "ok",
	})
	return res, nil
}

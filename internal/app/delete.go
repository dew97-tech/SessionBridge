package app

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
	"sessionbridge/internal/sqlitesnap"
)

// DeleteSessionRequest requests permanent deletion of a single local session.
type DeleteSessionRequest struct {
	Key         string `json:"key"`
	ConfirmStep int    `json:"confirm_step"`
	ConfirmText string `json:"confirm_text"`
}

// DeleteSessionsRequest requests permanent deletion of multiple local sessions.
type DeleteSessionsRequest struct {
	Keys        []string      `json:"keys"`
	ConfirmStep int           `json:"confirm_step"`
	ConfirmText string        `json:"confirm_text"`
	Keep        bool          `json:"keep"` // set the files aside so History can undo it; needs no typed confirmation
	Progress    progress.Func `json:"-"`    // optional: one event per session, for the GUI progress bar
}

// DeleteSessionResult summarizes a completed session deletion.
type DeleteSessionResult struct {
	Key           string   `json:"key"`
	Title         string   `json:"title"`
	Profile       string   `json:"profile"`
	PrimaryPath   string   `json:"primary_path"`
	FilesRemoved  int      `json:"files_removed"`
	DBRowsRemoved int      `json:"db_rows_removed"`
	Warnings      []string `json:"warnings,omitempty"`
}

// DeleteSessionsResult summarizes a completed multi-session batch deletion.
type DeleteSessionsResult struct {
	Deleted       []DeleteSessionResult `json:"deleted"`
	FilesRemoved  int                   `json:"files_removed"`
	DBRowsRemoved int                   `json:"db_rows_removed"`
	Warnings      []string              `json:"warnings,omitempty"`
	Journal       string                `json:"journal,omitempty"` // undo record, when Keep was set
}

// DeleteSession permanently deletes one conversation/session and its local metadata.
// It enforces double-confirmation (ConfirmStep == 2 and ConfirmText == "DELETE") and
// refuses if the owning application is currently running.
func (s *Service) DeleteSession(req DeleteSessionRequest) (*DeleteSessionResult, error) {
	if strings.TrimSpace(req.Key) == "" {
		return nil, errors.New("session key is required")
	}
	res, err := s.DeleteSessions(DeleteSessionsRequest{
		Keys:        []string{req.Key},
		ConfirmStep: req.ConfirmStep,
		ConfirmText: req.ConfirmText,
	})
	if err != nil {
		return nil, err
	}
	if len(res.Deleted) == 0 {
		return nil, fmt.Errorf("session %q was not found on disk", req.Key)
	}
	out := res.Deleted[0]
	return &out, nil
}

// DeleteSessions permanently deletes one or more conversations/sessions and their local metadata.
// It enforces double-confirmation (ConfirmStep == 2 and ConfirmText == "DELETE"), checks all
// touched profiles for running processes before removing anything, and logs a single history entry.
func (s *Service) DeleteSessions(req DeleteSessionsRequest) (*DeleteSessionsResult, error) {
	if !req.Keep && (req.ConfirmStep != 2 || strings.TrimSpace(req.ConfirmText) != "DELETE") {
		return nil, errors.New("deletion cancelled: second-step confirmation requires typing DELETE")
	}

	seen := map[string]bool{}
	var keys []string
	for _, k := range req.Keys {
		k = strings.TrimSpace(k)
		if k != "" && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil, errors.New("at least one session key is required")
	}

	lock, err := config.AcquireLock(filepath.Dir(s.cfgPath))
	if err != nil {
		return nil, err
	}
	defer lock.Release()

	cfg := s.Config()
	procs, perr := s.listProcs()
	if perr != nil {
		return nil, fmt.Errorf("cannot verify apps are closed: %w", perr)
	}

	ss, err := catalog.Scan(catalog.Options{Overrides: cfg.Overrides, Procs: procs})
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]*catalog.Session, len(ss))
	for i := range ss {
		byKey[ss[i].Key] = &ss[i]
	}

	var targets []*catalog.Session
	var missing []string
	for _, k := range keys {
		if t, ok := byKey[k]; ok {
			targets = append(targets, t)
		} else {
			missing = append(missing, k)
		}
	}
	if len(targets) == 0 {
		if len(keys) == 1 {
			return nil, fmt.Errorf("session %q was not found on disk", keys[0])
		}
		return nil, errors.New("none of the selected sessions were found on disk")
	}

	// Check that every profile touched by any selected session is closed before removing anything.
	touchedProfiles := map[string]bool{}
	for _, target := range targets {
		touchedProfiles[target.Profile] = true
		for _, f := range target.Files {
			touchedProfiles[f.Profile] = true
		}
	}
	var busy []string
	for pName := range touchedProfiles {
		if p, ok := profile.Get(pName); ok {
			for _, bp := range profile.BusyProcs(p, procs) {
				busy = append(busy, pName+": "+bp)
			}
		}
	}
	if len(busy) > 0 {
		return nil, fmt.Errorf("close these apps before deleting a session:\n  %s", strings.Join(busy, "\n  "))
	}

	// Resolve root boundaries so deletion can never escape profile data directories.
	rootDirs := map[string]string{}
	for pName := range touchedProfiles {
		if p, ok := profile.Get(pName); ok {
			for _, r := range p.Roots {
				if dir := profile.Resolve(p, r, cfg.Overrides); dir != "" {
					rootDirs[pName+"/"+r.ID] = dir
				}
			}
		}
	}

	batch := &DeleteSessionsResult{}
	for _, mk := range missing {
		batch.Warnings = append(batch.Warnings, fmt.Sprintf("session already absent from disk: %s", mk))
	}
	if req.Keep {
		var profs []string
		for p := range touchedProfiles {
			profs = append(profs, p)
		}
		sort.Strings(profs)
		title := targets[0].Title
		if len(targets) > 1 {
			title = fmt.Sprintf("%s and %d more", title, len(targets)-1)
		}
		items, rows := trashItems(targets, rootDirs)
		if batch.Journal, err = restore.Trash(items, rows, profs, title, filepath.Join(cfg.Dest, "pre-restore")); err != nil {
			return nil, err
		}
	}
	s.rememberDeleted(targets)
	profSet := map[string]bool{}
	var profList []string
	for i, target := range targets {
		progress.Emit(req.Progress, progress.Event{Stage: "Deleting", Label: target.Title, Index: i, Total: len(targets)})
		r := deleteSessionTarget(target, rootDirs)
		batch.Deleted = append(batch.Deleted, *r)
		batch.FilesRemoved += r.FilesRemoved
		batch.DBRowsRemoved += r.DBRowsRemoved
		batch.Warnings = append(batch.Warnings, r.Warnings...)
		if !profSet[target.Profile] {
			profSet[target.Profile] = true
			profList = append(profList, target.Profile)
		}
	}

	progress.Emit(req.Progress, progress.Event{Stage: "Deleted", Index: len(targets), Total: len(targets)})

	archiveLabel := targets[0].Title + " (" + targets[0].Key + ")"
	if len(targets) > 1 {
		archiveLabel = fmt.Sprintf("%d sessions deleted (%s, …)", len(targets), targets[0].Title)
	}
	s.appendHistory(config.HistoryEntry{
		Kind:     "delete",
		OS:       runtime.GOOS,
		Profiles: profList,
		Archive:  archiveLabel,
		Counts:   config.HistoryCounts{Removed: batch.FilesRemoved},
		Journal:  batch.Journal,
		Status:   "ok",
	})
	return batch, nil
}

// trashItems lists what belongs to the chats: whole folders first, then their single files.
func trashItems(targets []*catalog.Session, rootDirs map[string]string) (items []restore.TrashItem, rows []restore.IndexRow) {
	for _, t := range targets {
		root := func(id string) string { return rootDirs[t.Profile+"/"+id] }
		add := func(dir, id, path string) {
			if isInsideRoot(dir, path) {
				items = append(items, restore.TrashItem{RootDir: dir, RootKey: t.Profile + "-" + id, Path: path})
			}
		}
		switch {
		case t.Profile == "claude-code" && t.PrimaryPath != "":
			if strings.HasPrefix(t.ID, "memory:") {
				add(root("home"), "home", t.PrimaryPath)
			} else {
				add(root("home"), "home", filepath.Join(filepath.Dir(t.PrimaryPath), t.ID))
			}
		case strings.HasPrefix(t.Profile, "antigravity") && root("data") != "":
			add(root("data"), "data", filepath.Join(root("data"), "brain", t.ID))
			sdb := filepath.Join(root("data"), "conversation_summaries.db")
			if live, err := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id"); err == nil && live[t.ID] != nil {
				rows = append(rows, restore.IndexRow{DB: sdb, Table: "conversation_summaries", Row: live[t.ID]})
			}
		}
		for _, f := range t.Files {
			dir := rootDirs[f.Profile+"/"+f.Root]
			if !isInsideRoot(dir, f.Abs) {
				continue
			}
			paths := []string{f.Abs}
			if strings.HasSuffix(f.Abs, ".db") {
				for _, suf := range sqlitesnap.Sidecars {
					paths = append(paths, f.Abs+suf)
				}
			}
			for _, p := range paths {
				items = append(items, restore.TrashItem{RootDir: dir, RootKey: f.Profile + "-" + f.Root, Path: p})
			}
		}
	}
	return items, rows
}

// rememberDeleted keeps sync from bringing back what was just deleted here.
func (s *Service) rememberDeleted(targets []*catalog.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := maps.Clone(s.state.Deleted)
	if m == nil {
		m = map[string]time.Time{}
	}
	now := time.Now().UTC()
	for _, t := range targets {
		m[t.Key] = now
	}
	s.state.Deleted = m
	_ = config.SaveState(config.StatePath(s.cfgPath), s.state)
}

func deleteSessionTarget(target *catalog.Session, rootDirs map[string]string) *DeleteSessionResult {
	res := &DeleteSessionResult{
		Key:         target.Key,
		Title:       target.Title,
		Profile:     target.Profile,
		PrimaryPath: target.PrimaryPath,
	}

	// Delete individual files belonging to the session.
	for _, f := range target.Files {
		baseRoot := rootDirs[f.Profile+"/"+f.Root]
		if !isInsideRoot(baseRoot, f.Abs) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("skipped path outside root: %s", f.Abs))
			continue
		}
		if err := removeGraceful(f.Abs); err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", filepath.Base(f.Abs), err))
		} else {
			res.FilesRemoved++
		}
		if strings.HasSuffix(f.Abs, ".db") {
			for _, suf := range sqlitesnap.Sidecars {
				_ = removeGraceful(f.Abs + suf)
			}
		}
	}

	// Clean up session-owned directories & SQLite index rows.
	switch {
	case target.Profile == "claude-code":
		if strings.HasPrefix(target.ID, "memory:") {
			if target.PrimaryPath != "" && isInsideRoot(rootDirs["claude-code/home"], target.PrimaryPath) {
				_ = os.RemoveAll(target.PrimaryPath)
			}
		} else if target.PrimaryPath != "" {
			sessDir := filepath.Join(filepath.Dir(target.PrimaryPath), target.ID)
			if isInsideRoot(rootDirs["claude-code/home"], sessDir) {
				_ = os.RemoveAll(sessDir)
			}
		}
	case strings.HasPrefix(target.Profile, "antigravity"):
		dataRoot := rootDirs[target.Profile+"/data"]
		if dataRoot != "" {
			brainDir := filepath.Join(dataRoot, "brain", target.ID)
			if isInsideRoot(dataRoot, brainDir) {
				_ = os.RemoveAll(brainDir)
			}
			sdb := filepath.Join(dataRoot, "conversation_summaries.db")
			if n, derr := sqlitesnap.DeleteRow(sdb, "conversation_summaries", "conversation_id", target.ID); derr != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("conversation_summaries.db: %v", derr))
			} else {
				res.DBRowsRemoved += int(n)
			}
			// Best-effort cleanup of FTS/search index rows if present.
			if n, _ := sqlitesnap.DeleteRow(sdb, "conversation_search_index", "conversation_id", target.ID); n > 0 {
				res.DBRowsRemoved += int(n)
			}
		}
	}
	return res
}

func isInsideRoot(root, target string) bool {
	if root == "" || target == "" {
		return false
	}
	absRoot, err1 := filepath.Abs(root)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func removeGraceful(p string) error {
	err := os.Remove(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

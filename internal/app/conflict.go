package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
)

func (s *Service) syncConflicts() map[string]config.SyncConflict {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return maps.Clone(s.state.SyncConflicts)
}

// setSyncConflict records a conflict, or forgets it when c is nil.
func (s *Service) setSyncConflict(key string, c *config.SyncConflict) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := maps.Clone(s.state.SyncConflicts)
	if m == nil {
		m = map[string]config.SyncConflict{}
	}
	if c == nil {
		delete(m, key)
	} else {
		m[key] = *c
	}
	s.state.SyncConflicts = m
	_ = config.SaveState(config.StatePath(s.cfgPath), s.state)
}

func (s *Service) findConflict(ctx context.Context, key string) (*SyncSessionDiff, *catalog.Session, error) {
	st, err := s.SyncStatus(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range st.RemoteNewer {
		if d.Key != key || !d.Conflict {
			continue
		}
		loc, err := s.localSession(key)
		if err != nil {
			return nil, nil, err
		}
		return &d, loc, nil
	}
	return nil, nil, errors.New("this chat no longer needs a decision")
}

func (s *Service) localSession(key string) (*catalog.Session, error) {
	prof, _, _ := strings.Cut(key, ":")
	ss, err := s.ScanSessions([]string{prof})
	if err != nil {
		return nil, err
	}
	for i := range ss {
		if ss[i].Key == key {
			return &ss[i], nil
		}
	}
	return nil, errors.New("chat not found on this computer")
}

// ResolveConflict settles a chat that changed on two computers. "server" puts the server's copy in
// place (the local one is kept aside, so it can be undone); "local" uploads this computer's copy as the newest.
func (s *Service) ResolveConflict(ctx context.Context, key, choice string, prog progress.Func) error {
	if choice != "local" && choice != "server" {
		return fmt.Errorf("choose local or server, not %q", choice)
	}
	d, loc, err := s.findConflict(ctx, key)
	if err != nil {
		return err
	}
	if choice == "server" {
		arch, err := s.RemoteDownload(ctx, d.ArchiveName, false, prog)
		if err != nil {
			return err
		}
		targets := map[string]string{}
		if d.TargetPath != "" {
			targets[key] = d.TargetPath
		}
		if _, err := s.ApplyRestore(RestoreRequest{
			Archive: arch, Sessions: []string{key}, Targets: targets,
			Policy: restore.PolicySmart, ConflictChoices: map[string]string{key: "archive"},
		}, prog); err != nil {
			return err
		}
		s.setSyncConflict(key, nil)
		return nil
	}
	if loc.Format != "jsonl" {
		// Antigravity keeps its own dates in its index, which only Antigravity may change, so just stop asking.
		s.setSyncConflict(key, &config.SyncConflict{RemoteUpdated: d.RemoteUpdated, Kept: true})
		return nil
	}
	// The user picked this version now, so it becomes the newest for every computer.
	now := time.Now()
	if err := os.Chtimes(loc.PrimaryPath, now, now); err != nil {
		return err
	}
	verify := true
	if _, err := s.RunBackup(ctx, BackupRequest{Sessions: []string{key}, Verify: &verify, Upload: true}, prog); err != nil {
		return err
	}
	s.setSyncConflict(key, nil)
	return nil
}

// ChatPreview is the readable part of one copy of a chat.
type ChatPreview struct {
	Available bool              `json:"available"` // false when the app's format cannot be read
	Total     int               `json:"total"`
	Skipped   int               `json:"skipped"` // earlier messages left out of Messages
	Messages  []catalog.Message `json:"messages"`
	Updated   time.Time         `json:"updated"`
}

const previewLimit = 200

func newPreview(msgs []catalog.Message, ok bool, updated time.Time) ChatPreview {
	p := ChatPreview{Available: ok, Total: len(msgs), Messages: msgs, Updated: updated}
	if len(msgs) > previewLimit {
		p.Skipped = len(msgs) - previewLimit
		p.Messages = msgs[p.Skipped:]
	}
	return p
}

// PreviewChat reads one chat: the local copy, or the one inside archivePath when that is set.
func (s *Service) PreviewChat(key, archivePath string) (*ChatPreview, error) {
	if archivePath == "" {
		loc, err := s.localSession(key)
		if err != nil {
			return nil, err
		}
		msgs, ok := readLocal(loc)
		p := newPreview(msgs, ok, loc.Updated)
		return &p, nil
	}
	msgs, ok, updated, err := readArchived(archivePath, key)
	if err != nil {
		return nil, err
	}
	p := newPreview(msgs, ok, updated)
	return &p, nil
}

// ChatComparison shows where two copies of a chat part ways.
type ChatComparison struct {
	Shared int         `json:"shared"` // leading messages that are the same in both
	Local  ChatPreview `json:"local"`  // messages after the shared part
	Server ChatPreview `json:"server"`
}

// CompareConflict reads both copies of a chat that changed on two computers.
func (s *Service) CompareConflict(ctx context.Context, key string) (*ChatComparison, error) {
	d, loc, err := s.findConflict(ctx, key)
	if err != nil {
		return nil, err
	}
	c, err := s.remoteClient()
	if err != nil {
		return nil, err
	}
	arch, err := c.Download(ctx, d.ArchiveName, filepath.Join(filepath.Dir(s.cfgPath), "remote-cache"), nil)
	if err != nil {
		return nil, err
	}
	there, okThere, _, err := readArchived(arch, key)
	if err != nil {
		return nil, err
	}
	here, okHere := readLocal(loc)
	n := 0
	for n < len(here) && n < len(there) && here[n].Role == there[n].Role && here[n].Text == there[n].Text {
		n++
	}
	return &ChatComparison{
		Shared: n,
		Local:  newPreview(here[n:], okHere, loc.Updated),
		Server: newPreview(there[n:], okThere, d.RemoteUpdated),
	}, nil
}

func readLocal(loc *catalog.Session) ([]catalog.Message, bool) {
	for _, f := range loc.Files {
		if !catalog.IsTranscript(f.ArchivePath(), loc.ID) {
			continue
		}
		fh, err := os.Open(f.Abs)
		if err != nil {
			return nil, false
		}
		defer fh.Close()
		return catalog.ReadMessages(fh), true
	}
	return nil, false
}

func readArchived(archivePath, key string) (msgs []catalog.Message, ok bool, updated time.Time, err error) {
	m, err := archive.ReadManifest(archivePath)
	if err != nil {
		return nil, false, time.Time{}, err
	}
	for _, se := range m.Sessions {
		if se.Key != key {
			continue
		}
		for _, f := range se.Files {
			if !catalog.IsTranscript(f, se.ID) {
				continue
			}
			err := archive.Read(archivePath, map[string]bool{f: true}, func(_ archive.FileEntry, r io.Reader) error {
				msgs, ok = catalog.ReadMessages(r), true
				return nil
			})
			return msgs, ok, se.Updated, err
		}
		return nil, false, se.Updated, nil
	}
	return nil, false, time.Time{}, errors.New("this backup does not contain that chat")
}

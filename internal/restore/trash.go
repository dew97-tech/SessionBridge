package restore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"sessionbridge/internal/sqlitesnap"
)

// KindDelete marks the journal of deleted chats.
const KindDelete = "delete"

// IndexRow is a row taken out of an app's index database.
type IndexRow struct {
	DB    string         `json:"db"`
	Table string         `json:"table"`
	Row   sqlitesnap.Row `json:"row"`
}

// TrashItem is a file or folder to set aside. RootDir is the app folder that holds it.
type TrashItem struct {
	RootDir string
	RootKey string // "<profile>-<rootID>"
	Path    string
}

// Trash moves items next to their app's data, where replaced files also go, and writes a journal
// that Rollback can undo. If a move fails, everything already moved is put back.
func Trash(items []TrashItem, rows []IndexRow, profiles []string, title, safetyDest string) (string, error) {
	now := time.Now().UTC()
	ts := now.Format("20060102T150405.000000000Z")
	j := Journal{Timestamp: now, Kind: KindDelete, Title: title, Profiles: profiles, Rows: rows}
	undo := func() {
		for i := len(j.Moves) - 1; i >= 0; i-- {
			_ = moveFile(j.Moves[i].To, j.Moves[i].From)
		}
	}
	seen := map[string]bool{}
	for _, it := range items {
		if _, err := os.Lstat(it.Path); err != nil {
			continue // already moved with its folder
		}
		rel, err := filepath.Rel(it.RootDir, it.Path)
		if err != nil || !filepath.IsLocal(rel) {
			undo()
			return "", fmt.Errorf("%s is outside %s", it.Path, it.RootDir)
		}
		q := filepath.Join(filepath.Dir(it.RootDir), QuarantinePrefix+ts, it.RootKey)
		to := filepath.Join(q, rel)
		if err := moveFile(it.Path, to); err != nil {
			undo()
			return "", fmt.Errorf("set aside %s: %w (nothing changed)", filepath.Base(it.Path), err)
		}
		j.Moves = append(j.Moves, move{it.Path, to})
		if !seen[q] {
			seen[q] = true
			j.Quarantine = append(j.Quarantine, q)
		}
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err == nil {
		err = os.MkdirAll(safetyDest, 0o700)
	}
	path := filepath.Join(safetyDest, "restore-"+ts+"-delete.journal.json")
	if err == nil {
		err = os.WriteFile(path, b, 0o600)
	}
	if err != nil {
		undo()
		return "", fmt.Errorf("write undo record: %w (nothing changed)", err)
	}
	return path, nil
}

func (j Journal) recoverable() bool {
	for _, m := range j.Moves {
		if _, err := os.Lstat(m.To); err == nil {
			return true
		}
	}
	return false
}

// undelete puts deleted chats back. A file that exists again (say, brought in by a sync) is left alone.
func undelete(journalPath string, j Journal, res *RollbackResult) error {
	res.MovesUndone = 0
	for i := len(j.Moves) - 1; i >= 0; i-- {
		m := j.Moves[i]
		if _, err := os.Lstat(m.To); err != nil {
			continue
		}
		if _, err := os.Lstat(m.From); err == nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s exists again, so the deleted copy stays in %s", filepath.Base(m.From), filepath.Dir(m.To)))
			continue
		}
		if err := moveFile(m.To, m.From); err != nil {
			return fmt.Errorf("put back %s: %w", m.From, err)
		}
		res.MovesUndone++
	}
	for _, r := range j.Rows {
		if err := sqlitesnap.UpsertRows(r.DB, r.Table, []sqlitesnap.Row{r.Row}); err != nil {
			return fmt.Errorf("put back the index entry in %s: %w", filepath.Base(r.DB), err)
		}
	}
	if len(res.Warnings) == 0 {
		_ = os.Rename(journalPath, journalPath+".undone")
	}
	return nil
}

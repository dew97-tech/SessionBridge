package restore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/sqlitesnap"
)

// DBSnapshot records a pre-restore backup of a mutated SQLite index database.
type DBSnapshot struct {
	LivePath     string   `json:"live_path"`
	SnapshotPath string   `json:"snapshot_path"`
	Keys         []string `json:"keys,omitempty"` // the conversations the restore changed; undo touches only these
}

// Journal is the structured record written to restore-<ts>.journal.json.
type Journal struct {
	Timestamp    time.Time    `json:"timestamp,omitempty"`
	Archive      string       `json:"archive"`
	Profiles     []string     `json:"profiles,omitempty"`
	SafetyBackup string       `json:"safety_backup,omitempty"`
	Quarantine   []string     `json:"quarantine,omitempty"`
	Moves        []move       `json:"moves,omitempty"`
	Added        []string     `json:"added,omitempty"`
	DBSnapshots  []DBSnapshot `json:"db_snapshots,omitempty"`
	Kind         string       `json:"kind,omitempty"`  // "" for a restore, KindDelete for deleted chats
	Title        string       `json:"title,omitempty"` // what was deleted, for people
	Rows         []IndexRow   `json:"rows,omitempty"`  // index rows to put back, one by one
}

// JournalSummary describes an available restore journal for UI listing.
type JournalSummary struct {
	Path       string    `json:"path"`
	Timestamp  time.Time `json:"timestamp"`
	Archive    string    `json:"archive"`
	Kind       string    `json:"kind,omitempty"`
	Title      string    `json:"title,omitempty"`
	Moves      int       `json:"moves"`
	Added      int       `json:"added"`
	DBRestores int       `json:"db_restores"`
}

// RollbackResult summarizes a rollback dry-run or execution.
type RollbackResult struct {
	Journal     string   `json:"journal"`
	MovesUndone int      `json:"moves_undone"`
	AddedMoved  int      `json:"added_moved"`
	DBsRestored int      `json:"dbs_restored"`
	UndoneDir   string   `json:"undone_dir,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}

// ListJournals returns restore journals found in safetyDest, newest first.
func ListJournals(safetyDest string) ([]JournalSummary, error) {
	if safetyDest == "" {
		return nil, nil
	}
	matches, _ := filepath.Glob(filepath.Join(safetyDest, "restore-*.journal.json"))
	var out []JournalSummary
	for _, p := range matches {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var j Journal
		if json.Unmarshal(b, &j) != nil {
			continue
		}
		ts := j.Timestamp
		if ts.IsZero() {
			if st, err := os.Stat(p); err == nil {
				ts = st.ModTime().UTC()
			}
		}
		if j.Kind == KindDelete && !j.recoverable() {
			continue // its undo files were cleared
		}
		out = append(out, JournalSummary{
			Kind:       j.Kind,
			Title:      j.Title,
			Path:       p,
			Timestamp:  ts,
			Archive:    j.Archive,
			Moves:      len(j.Moves),
			Added:      len(j.Added),
			DBRestores: len(j.DBSnapshots),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp.After(out[j].Timestamp) })
	return out, nil
}

// Rollback reverses a previous restore using its journal file.
// Without yes=true, it performs a dry run without modifying files.
func Rollback(journalPath string, yes bool, procs proc.Lister, prog progress.Func, log io.Writer) (*RollbackResult, error) {
	if procs == nil {
		procs = proc.List
	}
	if log == nil {
		log = io.Discard
	}
	b, err := os.ReadFile(journalPath)
	if errors.Is(err, os.ErrNotExist) && exists(journalPath+undoneExt) {
		return nil, errors.New("this was already undone")
	}
	if err != nil {
		return nil, fmt.Errorf("read journal %s: %w", journalPath, err)
	}
	var j Journal
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, fmt.Errorf("parse journal %s: %w", journalPath, err)
	}
	if len(j.Moves) == 0 && len(j.Added) == 0 && len(j.DBSnapshots) == 0 {
		return nil, errors.New("journal contains no recorded changes to undo")
	}

	// Refuse if affected apps are running.
	pList, err := procs()
	if err != nil {
		return nil, fmt.Errorf("cannot verify apps are closed: %w", err)
	}
	var busy []string
	checkProfs := j.Profiles
	if len(checkProfs) == 0 {
		for _, p := range profile.All() {
			checkProfs = append(checkProfs, p.Name)
		}
	}
	for _, name := range checkProfs {
		if p, ok := profile.Get(name); ok {
			for _, bp := range profile.BusyProcs(p, pList) {
				busy = append(busy, name+": "+bp)
			}
		}
	}
	if len(busy) > 0 {
		return nil, fmt.Errorf("close these apps before rolling back:\n  %s", strings.Join(busy, "\n  "))
	}

	res := &RollbackResult{
		Journal:     journalPath,
		MovesUndone: len(j.Moves),
		AddedMoved:  len(j.Added),
		DBsRestored: len(j.DBSnapshots),
	}
	if !yes {
		fmt.Fprintf(log, "rollback dry run for %s:\n  restore %d database snapshot(s)\n  reverse %d file move(s)\n  move aside %d newly added file(s)\n",
			journalPath, res.DBsRestored, res.MovesUndone, res.AddedMoved)
		return res, nil
	}

	if j.Kind == KindDelete {
		return res, undelete(journalPath, j, res)
	}

	ts := time.Now().UTC().Format(stampFormat)
	undoneRoot := filepath.Join(filepath.Dir(journalPath), ".sessionbridge-undone-"+ts)
	progress.Emit(prog, progress.Event{Stage: "Rollback", Label: "Restoring database snapshots"})

	// 1. Put the index entries of the restored chats back first. Entries of other chats stay.
	for _, ds := range j.DBSnapshots {
		if _, err := os.Stat(ds.SnapshotPath); err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("missing DB snapshot %s", ds.SnapshotPath))
			continue
		}
		if err := undoIndex(ds, j); err != nil {
			return res, fmt.Errorf("restore DB %s: %w", ds.LivePath, err)
		}
	}

	// 2. Move newly added files aside to undone folder (never delete).
	retry := false
	addedSet := map[string]bool{}
	for i, p := range j.Added {
		addedSet[p] = true
		if _, err := os.Lstat(p); err != nil {
			continue
		}
		if err := os.MkdirAll(undoneRoot, 0o700); err != nil {
			return res, err
		}
		res.UndoneDir = undoneRoot
		dst := filepath.Join(undoneRoot, fmt.Sprintf("%04d-%s", i, filepath.Base(p)))
		if err := moveFile(p, dst); err != nil {
			retry = true
			res.Warnings = append(res.Warnings, fmt.Sprintf("could not move added file %s: %v", p, err))
		}
	}

	// 3. Reverse recorded moves in reverse order.
	total := len(j.Moves)
	original := map[string]string{} // live path -> where the file it replaced was set aside
	for _, mv := range j.Moves {
		if !strings.Contains(mv.From, stagingPrefix) {
			original[mv.From] = mv.To
		}
	}
	for i := total - 1; i >= 0; i-- {
		mv := j.Moves[i]
		progress.Emit(prog, progress.Event{
			Stage: "Rollback",
			Index: total - i,
			Total: total,
			Label: filepath.Base(mv.From),
		})
		// Skip moves whose source was inside staging (which was deleted) unless moving live back to undone.
		if _, err := os.Lstat(mv.To); err != nil {
			continue
		}
		if strings.Contains(mv.From, stagingPrefix) {
			if addedSet[mv.To] {
				continue // already moved aside above
			}
			// Without the replaced file there is nothing to put back, so the live file stays: it is
			// either the original already (undone before) or the only copy left.
			if orig, ok := original[mv.To]; ok && !exists(orig) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("the earlier copy of %s is no longer set aside, so the current one was kept", filepath.Base(mv.To)))
				continue
			}
			if err := os.MkdirAll(undoneRoot, 0o700); err != nil {
				return res, err
			}
			res.UndoneDir = undoneRoot
			// Numbered on from the added files: different chats have files of the same name.
			if err := moveFile(mv.To, filepath.Join(undoneRoot, fmt.Sprintf("%04d-%s", len(j.Added)+i, filepath.Base(mv.To)))); err != nil {
				return res, fmt.Errorf("set aside %s: %w", mv.To, err)
			}
			continue
		}
		if err := moveFile(mv.To, mv.From); err != nil {
			return res, fmt.Errorf("undo move %s -> %s: %w", mv.To, mv.From, err)
		}
	}
	if !retry {
		_ = os.Rename(journalPath, journalPath+undoneExt) // it can only be undone once
	}
	fmt.Fprintf(log, "rolled back restore from %s\n", journalPath)
	return res, nil
}

const (
	undoneExt     = ".undone"
	stagingPrefix = ".sessionbridge-restore-"
)

// undoIndex puts back what the restore changed in one index file, chat by chat, so chats started
// since then keep their entries.
func undoIndex(ds DBSnapshot, j Journal) error {
	keys := ds.Keys
	if len(keys) == 0 { // journal written before keys were recorded
		keys = movedConversations(ds.LivePath, j)
	}
	if strings.HasSuffix(ds.LivePath, ".pb") {
		live, err := os.ReadFile(ds.LivePath)
		if errors.Is(err, os.ErrNotExist) {
			return restoreDBSnapshot(ds.LivePath, ds.SnapshotPath)
		}
		if err != nil {
			return err
		}
		snap, err := os.ReadFile(ds.SnapshotPath)
		if err != nil {
			return err
		}
		out, ok := pathmap.ProtobufPutBack(live, snap, keys)
		if !ok {
			return errors.New("its format was not recognized")
		}
		return replaceContents(ds.LivePath, out)
	}
	if !sqlitesnap.IsSQLite(ds.LivePath) {
		return restoreDBSnapshot(ds.LivePath, ds.SnapshotPath)
	}
	const table, col = "conversation_summaries", "conversation_id"
	before, err := sqlitesnap.ReadRows(ds.SnapshotPath, table, col)
	if err != nil {
		return err
	}
	var rows []sqlitesnap.Row
	for _, k := range keys {
		if r, ok := before[k]; ok {
			rows = append(rows, r)
		} else if _, err := sqlitesnap.DeleteRow(ds.LivePath, table, col, k); err != nil {
			return err
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return sqlitesnap.UpsertRows(ds.LivePath, table, rows)
}

// movedConversations lists the conversations next to an index file that the restore put in place.
func movedConversations(indexPath string, j Journal) []string {
	dir := filepath.Join(filepath.Dir(indexPath), "conversations")
	var out []string
	for _, mv := range j.Moves {
		ext := filepath.Ext(mv.To)
		if filepath.Dir(mv.To) == dir && (ext == ".db" || ext == ".pb") {
			out = append(out, strings.TrimSuffix(filepath.Base(mv.To), ext))
		}
	}
	return out
}

func restoreDBSnapshot(liveDB, snapDB string) error {
	for _, suf := range sqlitesnap.Sidecars {
		_ = os.Remove(liveDB + suf)
	}
	in, err := os.Open(snapDB)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(liveDB), 0o700); err != nil {
		return err
	}
	tmp := liveDB + ".rollback.tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, liveDB)
}

// CleanItem is one removable quarantine directory or pre-restore archive.
type CleanItem struct {
	Path    string    `json:"path"`
	Kind    string    `json:"kind"` // "quarantine" or "pre-restore-archive"
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
}

// CleanResult summarizes what CleanLeftovers found or removed.
type CleanResult struct {
	Items      []CleanItem `json:"items"`
	TotalBytes int64       `json:"total_bytes"`
	Removed    int         `json:"removed"`
}

// CleanLeftovers lists or deletes quarantine folders and pre-restore archives older than olderThan.
func CleanLeftovers(dest string, overrides map[string]string, olderThan time.Duration, yes bool) (*CleanResult, error) {
	cutoff := time.Now().Add(-olderThan)
	res := &CleanResult{}

	for _, d := range Leftovers(overrides) {
		st, err := os.Stat(d)
		if err != nil {
			continue
		}
		if olderThan > 0 && st.ModTime().After(cutoff) {
			continue
		}
		sz := dirSize(d)
		res.Items = append(res.Items, CleanItem{Path: d, Kind: "quarantine", Size: sz, ModTime: st.ModTime().UTC()})
		res.TotalBytes += sz
	}

	if dest != "" {
		preArchives, _ := filepath.Glob(filepath.Join(dest, "pre-restore", "*"+archive.Ext))
		for _, a := range preArchives {
			st, err := os.Stat(a)
			if err != nil {
				continue
			}
			if olderThan > 0 && st.ModTime().After(cutoff) {
				continue
			}
			res.Items = append(res.Items, CleanItem{Path: a, Kind: "pre-restore-archive", Size: st.Size(), ModTime: st.ModTime().UTC()})
			res.TotalBytes += st.Size()
		}
	}

	if yes {
		for _, it := range res.Items {
			if it.Kind == "quarantine" {
				if err := os.RemoveAll(it.Path); err == nil {
					res.Removed++
				}
			} else {
				if err := os.Remove(it.Path); err == nil {
					_ = os.Remove(archive.SidecarPath(it.Path))
					res.Removed++
				}
			}
		}
	}
	return res, nil
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if st, err := d.Info(); err == nil {
				total += st.Size()
			}
		}
		return nil
	})
	return total
}

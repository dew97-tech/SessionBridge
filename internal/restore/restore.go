// Package restore applies an archive to this machine.
//
// Whole profiles (same OS only): a clean restore, where the selected files of each root become
// exactly the archive's, after a full safety backup. Selected sessions (either OS): only those
// sessions are added or updated, newer live copies are kept, and each session can be sent to
// a project folder of the user's choosing. In both modes nothing is deleted: replaced files
// are moved to a quarantine folder next to the app's data.
package restore

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/match"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/redact"
	"sessionbridge/internal/sqlitesnap"
)

// Options control a restore.
type Options struct {
	Archive         string
	Profiles        []string          // subset of the archive's profiles; empty = all
	Sessions        []string          // session keys: restore only these (add/update, never remove others)
	Targets         map[string]string // session key -> project folder on this machine (overrides PathMap)
	PathMap         pathmap.Map
	Policy          string            // smart (default), keep-newer, keep-richer, skip-existing, prefer-archive
	ConflictChoices map[string]string // session key or rel -> "live" or "archive"
	Yes             bool              // false = print plan only
	SafetyDest      string            // where the pre-restore safety backup and journal go
	Overrides       map[string]string
	Procs           proc.Lister
	Versions        func([]proc.Process) map[string]string
	Now             func() time.Time
	Progress        progress.Func
	Log             io.Writer
}

// KeptFile is a live file left alone because it is newer or kept by conflict policy.
type KeptFile struct{ Rel, Reason string }

// RootPlan is what will happen to one root.
type RootPlan struct {
	Profile    string
	RootID     string
	Dir        string
	Root       profile.Root               `json:"-"`
	Add        []string                   // in archive, not on disk
	Replace    []string                   // in both, will overwrite (after quarantine)
	Remove     []string                   // on disk (selected), not in archive -> quarantined
	Identical  []string                   // in both, identical SHA-256 -> skipped
	Kept       []KeptFile                 // session mode: live copy kept
	Conflicts  []ConflictInfo             // diverged files flagged by smart policy
	Warnings   []string                   // per-root warnings
	Dest       map[string]string          // archive rel -> target rel when they differ (project folder moved)
	Rewrite    map[string]pathmap.Rewrite `json:"-"` // archive rel -> path rewrite for its contents
	ProjectIDs map[string]string
	Kinds      map[string]string
	Creating   bool
}

// Result of an applied restore.
type Result struct {
	Plan         []RootPlan
	SafetyBackup string
	Quarantine   []string
	Journal      string
	Added        []string
	DBSnapshots  []DBSnapshot
	Identical    int
	Kept         int
	Warnings     []string
}

func (rp RootPlan) target(rel string) string {
	if d, ok := rp.Dest[rel]; ok {
		return d
	}
	return rel
}

// hostOS is the OS restores write for; a var so tests can simulate the other OS.
var hostOS = runtime.GOOS

// QuarantinePrefix names the folders that hold replaced files, next to each app's data.
const QuarantinePrefix = ".sessionbridge-prerestore-"

const stampFormat = "20060102T150405.000000000Z"

func journalPath(dest, ts string) string {
	return filepath.Join(dest, "restore-"+ts+".journal.json")
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

type move struct{ From, To string }

// Run plans and (with Yes) applies a restore.
func Run(o Options) (*Result, error) {
	if o.Procs == nil {
		o.Procs = proc.List
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Log == nil {
		o.Log = io.Discard
	}
	m, err := archive.ReadManifest(o.Archive)
	if err != nil {
		return nil, err
	}
	sessionMode := len(o.Sessions) > 0 || m.Partial
	cross := m.OS != hostOS
	if cross && !sessionMode {
		return nil, fmt.Errorf("archive is from %s: across OSes only selected sessions can be restored (--session or the UI)", m.OS)
	}
	var chosen []archive.SessionEntry
	var entries []archive.ProfileEntry
	if sessionMode {
		if chosen, err = selectSessions(m, o.Sessions); err != nil {
			return nil, err
		}
		used := map[string]bool{}
		for _, s := range chosen {
			for _, f := range s.Files {
				used[strings.SplitN(f, "/", 2)[0]] = true
			}
		}
		for _, pe := range m.Profiles {
			if used[pe.Name] {
				entries = append(entries, pe)
			}
		}
	} else if entries, err = selectEntries(m, o.Profiles); err != nil {
		return nil, err
	}

	checkClosed := func() error {
		procs, err := o.Procs()
		if err != nil {
			return fmt.Errorf("cannot verify apps are closed: %w", err)
		}
		var busy []string
		for _, pe := range entries {
			p, _ := profile.Get(pe.Name)
			for _, b := range profile.BusyProcs(p, procs) {
				busy = append(busy, pe.Name+": "+b)
			}
		}
		if len(busy) > 0 {
			return fmt.Errorf("close these apps before restoring:\n  %s", strings.Join(busy, "\n  "))
		}
		return nil
	}
	progress.Emit(o.Progress, progress.Event{Stage: "Planning", Label: "Checking running apps and building plan"})
	if err := checkClosed(); err != nil {
		return nil, err
	}

	var plans []RootPlan
	var rewrites map[string]pathmap.Rewrite // session key -> rewrite
	var projectIDs map[string]string
	if sessionMode {
		if cross {
			fmt.Fprintf(o.Log, "archive is from %s: paths rewritten for %s\n", m.OS, hostOS)
		}
		plans, rewrites, projectIDs, err = buildSessionPlan(m, entries, chosen, o, cross)
		fmt.Fprintf(o.Log, "restoring %d selected sessions (other sessions are not touched)\n", len(chosen))
	} else {
		plans, err = buildPlan(m, entries, o.Overrides)
	}
	if err != nil {
		return nil, err
	}
	printPlan(o.Log, m, plans)
	res := &Result{Plan: plans}
	for _, rp := range plans {
		res.Identical += len(rp.Identical)
		res.Kept += len(rp.Kept)
		res.Warnings = append(res.Warnings, rp.Warnings...)
	}
	if !o.Yes {
		fmt.Fprintln(o.Log, "\ndry run: nothing changed. Re-run with --yes to apply.")
		return res, nil
	}

	// 1. Whole-profile restores replace everything selectable: back it all up first.
	// Session restores touch few files; each one they replace is kept in quarantine instead.
	if !sessionMode {
		progress.Emit(o.Progress, progress.Event{Stage: "Safety Backup", Label: "Creating pre-restore snapshot"})
		var names []string
		for _, pe := range entries {
			names = append(names, pe.Name)
		}
		safety, _, err := backup.Run(backup.Options{Profiles: names, Dest: o.SafetyDest, Label: "pre-restore", Optional: true,
			Overrides: o.Overrides, Procs: o.Procs, Versions: o.Versions, Now: o.Now, Log: io.Discard})
		switch {
		case err == nil:
			res.SafetyBackup = safety
			fmt.Fprintf(o.Log, "safety backup: %s\n", safety)
		case strings.HasPrefix(err.Error(), "nothing to back up"):
			fmt.Fprintln(o.Log, "safety backup: target has no existing data")
		default:
			return nil, fmt.Errorf("safety backup failed, nothing changed: %w", err)
		}
	}

	// 2. Extract + verify every checksum into staging beside the first root (same volume).
	// Unique even for restores right after each other: undo records and set-aside files are named by it.
	stamp := o.Now().UTC()
	ts := stamp.Format(stampFormat)
	for exists(journalPath(o.SafetyDest, ts)) || exists(filepath.Join(filepath.Dir(plans[0].Dir), QuarantinePrefix+ts)) {
		stamp = stamp.Add(time.Nanosecond)
		ts = stamp.Format(stampFormat)
	}
	staging := filepath.Join(filepath.Dir(plans[0].Dir), stagingPrefix+ts)
	defer os.RemoveAll(staging)
	rootStagings := map[string]string{}
	defer func() {
		for _, d := range rootStagings {
			os.RemoveAll(d)
		}
	}()
	want := map[string]bool{}
	for _, rp := range plans {
		for _, rel := range append(append([]string{}, rp.Add...), rp.Replace...) {
			want[rp.Profile+"/"+rp.RootID+"/"+rel] = true
		}
	}
	if _, err := archive.ExtractWithProgress(o.Archive, staging, func(f archive.FileEntry) bool { return want[f.Path] }, o.Progress); err != nil {
		return nil, fmt.Errorf("archive verification failed, nothing changed: %w", err)
	}

	// 3. Put this machine's secrets back into redacted files and rewrite paths, before going live.
	// Move staged files onto each root's own volume if different from plans[0].Dir so Step 4 renames are atomic.
	progress.Emit(o.Progress, progress.Event{Stage: "Preparing", Label: "Restoring secrets and rewriting paths"})
	for _, rp := range plans {
		rStage := staging
		if filepath.Dir(rp.Dir) != filepath.Dir(plans[0].Dir) {
			key := rp.Profile + "/" + rp.RootID
			if _, ok := rootStagings[key]; !ok {
				rootStagings[key] = filepath.Join(filepath.Dir(rp.Dir), stagingPrefix+ts+"-"+rp.Profile+"-"+rp.RootID)
			}
			rStage = rootStagings[key]
		}
		for _, rel := range append(append([]string{}, rp.Add...), rp.Replace...) {
			staged := filepath.Join(staging, rp.Profile, rp.RootID, filepath.FromSlash(rel))
			live := filepath.Join(rp.Dir, filepath.FromSlash(rp.target(rel)))
			before, err := os.Stat(staged)
			if err != nil {
				return nil, err
			}
			if err := unredact(rp, rel, staged, live); err != nil {
				return nil, fmt.Errorf("%s: %w (nothing changed)", rel, err)
			}
			if rw, pid := rp.Rewrite[rel], rp.ProjectIDs[rel]; rw != nil || pid != "" {
				if err := rewritePaths(rp, rel, staged, rw, pid, o.Log); err != nil {
					return nil, fmt.Errorf("%s: rewrite paths: %w (nothing changed)", rel, err)
				}
			}
			// keep the mode of the file being replaced; files with no live copy stay 0600
			if st, err := os.Stat(live); err == nil {
				os.Chmod(staged, st.Mode().Perm())
			}
			// Rewriting made a new file. Keep the chat's own time, or sync would take it for a fresh change.
			if err := os.Chtimes(staged, before.ModTime(), before.ModTime()); err != nil {
				return nil, err
			}
			if rStage != staging {
				dstStaged := filepath.Join(rStage, rp.Profile, rp.RootID, filepath.FromSlash(rel))
				if err := moveFile(staged, dstStaged); err != nil {
					return nil, fmt.Errorf("stage %s on target volume: %w (nothing changed)", rel, err)
				}
			}
		}
	}

	// The steps above can take minutes: make sure nobody reopened an app meanwhile.
	if err := checkClosed(); err != nil {
		return nil, fmt.Errorf("%w (nothing changed)", err)
	}

	// 4. Swap. Every move is journaled; on failure the moves and DB snapshots are undone in reverse.
	progress.Emit(o.Progress, progress.Event{Stage: "Swapping", Label: "Applying restored files atomically"})
	var moves []move
	var dbSnaps []DBSnapshot
	undo := func() {
		for i := len(dbSnaps) - 1; i >= 0; i-- {
			if err := restoreDBSnapshot(dbSnaps[i].LivePath, dbSnaps[i].SnapshotPath); err != nil {
				fmt.Fprintf(o.Log, "UNDO DB FAILED %s: %v\n", dbSnaps[i].LivePath, err)
			}
		}
		for i := len(moves) - 1; i >= 0; i-- {
			if err := moveFile(moves[i].To, moves[i].From); err != nil {
				fmt.Fprintf(o.Log, "UNDO FAILED %s -> %s: %v\n", moves[i].To, moves[i].From, err)
			}
		}
	}
	do := func(from, to string) error {
		if err := moveFile(from, to); err != nil {
			return err
		}
		moves = append(moves, move{from, to})
		return nil
	}
	quarantines := map[string]bool{}
	var addedPaths []string
	for _, rp := range plans {
		rStage := staging
		if d, ok := rootStagings[rp.Profile+"/"+rp.RootID]; ok {
			rStage = d
		}
		q := filepath.Join(filepath.Dir(rp.Dir), QuarantinePrefix+ts, rp.Profile+"-"+rp.RootID)
		for _, rel := range append(append([]string{}, rp.Replace...), rp.Remove...) {
			if err := quarantine(do, rp.Dir, q, rp.target(rel), true); err != nil {
				undo()
				return nil, fmt.Errorf("quarantine %s: %w (rolled back)", rel, err)
			}
			quarantines[q] = true
		}
		addSet := map[string]bool{}
		for _, rel := range rp.Add {
			addSet[rel] = true
		}
		for _, rel := range append(append([]string{}, rp.Add...), rp.Replace...) {
			// orphaned SQLite sidecars next to a file being placed would corrupt it
			if err := quarantine(do, rp.Dir, q, rp.target(rel), false); err != nil {
				undo()
				return nil, fmt.Errorf("quarantine sidecars of %s: %w (rolled back)", rel, err)
			}
			from := filepath.Join(rStage, rp.Profile, rp.RootID, filepath.FromSlash(rel))
			to := filepath.Join(rp.Dir, filepath.FromSlash(rp.target(rel)))
			if err := do(from, to); err != nil {
				undo()
				return nil, fmt.Errorf("place %s: %w (rolled back)", rel, err)
			}
			if addSet[rel] {
				addedPaths = append(addedPaths, to)
			}
		}
	}
	// 5. Session mode: put each restored Antigravity conversation back into its index.
	if sessionMode {
		progress.Emit(o.Progress, progress.Event{Stage: "Indexing", Label: "Updating conversation summaries index"})
		n, snaps, err := upsertSummaries(plans, chosen, rewrites, projectIDs, ts, quarantines, o.Log)
		dbSnaps = append(dbSnaps, snaps...)
		if err != nil {
			undo()
			return nil, fmt.Errorf("update conversation index: %w (files rolled back)", err)
		}
		if n > 0 {
			fmt.Fprintf(o.Log, "conversation index: %d rows written (search index is rebuilt by the app on start)\n", n)
		}
	}
	for q := range quarantines {
		res.Quarantine = append(res.Quarantine, q)
	}
	sort.Strings(res.Quarantine)
	res.Added = addedPaths
	res.DBSnapshots = dbSnaps

	var profNames []string
	for _, pe := range entries {
		profNames = append(profNames, pe.Name)
	}
	jpath := journalPath(o.SafetyDest, ts)
	jObj := Journal{
		Timestamp:    o.Now().UTC(),
		Archive:      o.Archive,
		Profiles:     profNames,
		SafetyBackup: res.SafetyBackup,
		Quarantine:   res.Quarantine,
		Moves:        moves,
		Added:        addedPaths,
		DBSnapshots:  dbSnaps,
	}
	j, _ := json.MarshalIndent(jObj, "", "  ")
	if err := os.MkdirAll(o.SafetyDest, 0o700); err == nil && os.WriteFile(jpath, j, 0o600) == nil {
		res.Journal = jpath
	}
	n := 0
	for _, rp := range plans {
		n += len(rp.Add) + len(rp.Replace)
	}
	fmt.Fprintf(o.Log, "restored %d files (%d identical skipped, %d kept). Replaced files kept in:\n  %s\njournal: %s\n",
		n, res.Identical, res.Kept, strings.Join(res.Quarantine, "\n  "), res.Journal)
	return res, nil
}

func selectEntries(m *archive.Manifest, names []string) ([]archive.ProfileEntry, error) {
	if len(names) == 0 {
		return m.Profiles, nil
	}
	var out []archive.ProfileEntry
	for _, n := range names {
		found := false
		for _, pe := range m.Profiles {
			if pe.Name == n {
				out, found = append(out, pe), true
			}
		}
		if !found {
			return nil, fmt.Errorf("profile %q is not in this archive", n)
		}
	}
	return out, nil
}

// fallbackDir is used when an app's data folder is not found on this machine. The archive's
// recorded path is trusted only on the same OS and only inside the user's home folder.
func fallbackDir(recorded string, cross bool) (string, error) {
	if cross {
		return "", errors.New("the app's data folder was not found on this machine: open the app once, then retry")
	}
	home, _ := os.UserHomeDir()
	rel, err := filepath.Rel(home, recorded)
	if err != nil || !filepath.IsAbs(recorded) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing to restore into %s: outside your home folder", recorded)
	}
	return recorded, nil
}

func rootFor(name, id string) (profile.Profile, profile.Root, error) {
	p, ok := profile.Get(name)
	if !ok {
		return p, profile.Root{}, fmt.Errorf("archive profile %q unknown to this version", name)
	}
	for _, r := range p.Roots {
		if r.ID == id {
			return p, r, nil
		}
	}
	return p, profile.Root{}, fmt.Errorf("%s: root %q unknown to this version", name, id)
}

func buildPlan(m *archive.Manifest, entries []archive.ProfileEntry, overrides map[string]string) ([]RootPlan, error) {
	var plans []RootPlan
	for _, pe := range entries {
		skipped := map[string]bool{}
		for _, s := range pe.Skipped {
			skipped[s.Path] = true
		}
		for _, re := range pe.Roots {
			p, r, err := rootFor(pe.Name, re.ID)
			if err != nil {
				return nil, err
			}
			rp := RootPlan{Profile: pe.Name, RootID: re.ID, Root: r, Kinds: map[string]string{}}
			if rp.Dir = profile.Resolve(p, r, overrides); rp.Dir == "" {
				if rp.Dir, err = fallbackDir(re.Path, false); err != nil {
					return nil, fmt.Errorf("%s: %w", pe.Name, err)
				}
				rp.Creating = true
			}
			archived := map[string]bool{}
			prefix := pe.Name + "/" + re.ID + "/"
			for _, f := range m.Files {
				if strings.HasPrefix(f.Path, prefix) {
					rel := strings.TrimPrefix(f.Path, prefix)
					archived[rel] = true
					rp.Kinds[rel] = f.Kind
				}
			}
			var current []string
			if _, err := os.Stat(rp.Dir); err == nil {
				if current, err = backup.Managed(r, rp.Dir, pe.Optional); err != nil {
					return nil, err
				}
			}
			onDisk := map[string]bool{}
			for _, rel := range current {
				onDisk[rel] = true
				switch {
				case archived[rel]:
					rp.Replace = append(rp.Replace, rel)
				case skipped[re.ID+"/"+rel], pe.AppRunning && match.Any(r.LevelDB, rel):
					// deliberately absent from the archive: leave the live copy alone
				default:
					rp.Remove = append(rp.Remove, rel)
				}
			}
			for rel := range archived {
				if onDisk[rel] {
					continue
				}
				if _, err := os.Lstat(filepath.Join(rp.Dir, filepath.FromSlash(rel))); err == nil {
					rp.Replace = append(rp.Replace, rel)
				} else {
					rp.Add = append(rp.Add, rel)
				}
			}
			sort.Strings(rp.Add)
			sort.Strings(rp.Replace)
			plans = append(plans, rp)
		}
	}
	if len(plans) == 0 {
		return nil, errors.New("nothing to restore")
	}
	return plans, nil
}

func selectSessions(m *archive.Manifest, keys []string) ([]archive.SessionEntry, error) {
	if len(keys) == 0 {
		if len(m.Sessions) == 0 {
			return nil, errors.New("archive has no session index")
		}
		return m.Sessions, nil
	}
	byKey := map[string]archive.SessionEntry{}
	for _, s := range m.Sessions {
		byKey[s.Key] = s
	}
	var out []archive.SessionEntry
	for _, k := range keys {
		s, ok := byKey[k]
		if !ok {
			return nil, fmt.Errorf("session %q is not in this archive", k)
		}
		out = append(out, s)
	}
	return out, nil
}

// DefaultTarget is the project folder a session goes to when the user does not pick one:
// its own folder on the same OS, else the pathmap's mapping. ok=false: nothing known.
func DefaultTarget(s archive.SessionEntry, archiveOS string, pm pathmap.Map) (string, bool) {
	if s.ProjectPath == "" {
		return "", false
	}
	if archiveOS == hostOS {
		return s.ProjectPath, true
	}
	return pm.Path(s.ProjectPath, hostOS)
}

// sessionRewrite returns how paths inside a session are rewritten: to the chosen target
// folder, else through the pathmap across OSes, else not at all (nil).
func sessionRewrite(s archive.SessionEntry, o Options, cross bool) pathmap.Rewrite {
	next := o.PathMap.For(hostOS) // native paths pass; foreign unmapped paths are reported
	if to := o.Targets[s.Key]; to != "" && s.ProjectPath != "" {
		return pathmap.Relocate(s.ProjectPath, to, hostOS, next)
	}
	if cross {
		return next
	}
	return nil
}

func isSessionFile(prof, root, rel string) bool {
	switch prof + "/" + root {
	case "claude-code/home":
		return match.Any([]string{"projects/*/*.jsonl", "projects/*/*/**"}, rel)
	case "claude-desktop/data":
		return match.Match("claude-code-sessions/**/local_*.json", rel)
	case "antigravity/data", "antigravity-ide/data", "antigravity-cli/data":
		return match.Any([]string{"conversations/*.db", "conversations/*.pb", "brain/**", "annotations/*.pbtxt"}, rel)
	}
	return false
}

// buildSessionPlan adds or replaces exactly the selected sessions' files; nothing is removed.
func buildSessionPlan(m *archive.Manifest, entries []archive.ProfileEntry, chosen []archive.SessionEntry, o Options, cross bool) ([]RootPlan, map[string]pathmap.Rewrite, map[string]string, error) {
	kinds := map[string]string{}
	archivedFiles := map[string]archive.FileEntry{}
	for _, f := range m.Files {
		kinds[f.Path] = f.Kind
		archivedFiles[f.Path] = f
	}
	if err := countTranscripts(o.Archive, chosen, archivedFiles); err != nil {
		return nil, nil, nil, err
	}
	idx := map[string]int{}
	var plans []RootPlan
	rewrites := map[string]pathmap.Rewrite{}
	projectIDs := map[string]string{}
	seen := map[string]bool{}
	chosenIDs := map[string]bool{}
	for _, s := range chosen {
		chosenIDs[s.ID] = true
	}
	liveSummaryRows := map[string]map[string]sqlitesnap.Row{} // dir -> convID -> Row
	liveProjectIDs := map[string]map[string]string{}           // dir -> normalized workspace URI -> projectId
	cdSubdirs := map[string]string{}                         // dir -> unique org/user subdir
	absent := map[string]bool{}                              // roots of a linked app that is not on this computer
	var absentApps []string
	for _, s := range chosen {
		rw := sessionRewrite(s, o, cross)
		rewrites[s.Key] = rw
		oldDir, newDir, err := projectDirs(s, rw, o.Log)
		if err != nil {
			return nil, nil, nil, err
		}
		for _, ap := range s.Files {
			if seen[ap] {
				continue
			}
			seen[ap] = true
			if err := archive.SafeRel(ap); err != nil {
				return nil, nil, nil, err
			}
			parts := strings.SplitN(ap, "/", 3)
			if len(parts) != 3 {
				return nil, nil, nil, fmt.Errorf("bad archive path %q", ap)
			}
			if !isSessionFile(parts[0], parts[1], parts[2]) {
				return nil, nil, nil, fmt.Errorf("refusing to restore %q: this archive lists %s, which is not a chat file, so it may have been tampered with", s.Title, ap)
			}
			key := parts[0] + "/" + parts[1]
			if absent[key] {
				continue
			}
			i, ok := idx[key]
			if !ok {
				p, r, err := rootFor(parts[0], parts[1])
				if err != nil {
					return nil, nil, nil, err
				}
				rp := RootPlan{Profile: parts[0], RootID: parts[1], Root: r, Kinds: map[string]string{}, Dest: map[string]string{}, Rewrite: map[string]pathmap.Rewrite{}, ProjectIDs: map[string]string{}}
				if rp.Dir = profile.Resolve(p, r, o.Overrides); rp.Dir == "" {
					recorded := ""
					for _, pe := range entries {
						for _, re := range pe.Roots {
							if pe.Name == parts[0] && re.ID == parts[1] {
								recorded = re.Path
							}
						}
					}
					if rp.Dir, err = fallbackDir(recorded, cross); err != nil {
						if parts[0] != s.Profile { // e.g. the Code-tab entry of a Claude Code chat: the chat works without it
							absent[key] = true
							absentApps = append(absentApps, p.Label())
							continue
						}
						return nil, nil, nil, fmt.Errorf("%s: %w", parts[0], err)
					}
					rp.Creating = true
				}
				if strings.HasPrefix(parts[0], "antigravity") {
					sdb := filepath.Join(rp.Dir, "conversation_summaries.db")
					if sqlitesnap.IsSQLite(sdb) {
						if rows, rerr := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id"); rerr == nil {
							liveSummaryRows[rp.Dir] = rows
							liveProjectIDs[rp.Dir] = workspaceProjectIDs(rows, chosenIDs)
						}
					}
				}
				if parts[0] == "claude-desktop" && cross {
					if sub, ok := detectClaudeDesktopSubdir(rp.Dir); ok {
						cdSubdirs[rp.Dir] = sub
					}
				}
				plans = append(plans, rp)
				i = len(plans) - 1
				idx[key] = i
			}
			rel := parts[2]
			plans[i].Kinds[rel] = kinds[ap]
			if rw != nil {
				plans[i].Rewrite[rel] = rw
			}
			pid := projectIDs[s.Key]
			if pid == "" && rw != nil && strings.HasPrefix(parts[0], "antigravity") && parts[1] == "data" {
				pid = targetWorkspaceProjectID(s, rw, liveProjectIDs[plans[i].Dir])
				if pid != "" {
					projectIDs[s.Key] = pid
				}
			}
			if pid != "" {
				plans[i].ProjectIDs[rel] = pid
			}
			if parts[0] == "claude-code" && oldDir != newDir && strings.HasPrefix(rel, "projects/"+oldDir+"/") {
				plans[i].Dest[rel] = "projects/" + newDir + "/" + strings.TrimPrefix(rel, "projects/"+oldDir+"/")
			} else if parts[0] == "claude-desktop" && cross {
				if remapped := remapClaudeDesktopRel(rel, cdSubdirs[plans[i].Dir]); remapped != rel {
					plans[i].Dest[rel] = remapped
				}
			}
			live := filepath.Join(plans[i].Dir, filepath.FromSlash(plans[i].target(rel)))
			if _, err := os.Stat(live); err == nil {
				var liveRow sqlitesnap.Row
				if rows := liveSummaryRows[plans[i].Dir]; rows != nil {
					liveRow = rows[s.ID]
				}
				dec := decideFile(o.Policy, o.ConflictChoices, s.Key, rel, live, archivedFiles[ap], liveRow, s.SummaryRow)
				if dec.action == "identical" && (rw != nil || pid != "") && rewritesFileContent(parts[0], rel) {
					dec.action = "replace"
					dec.reason = "rewrite paths for target folder"
				}
				if dec.conflict != nil {
					dec.conflict.Profile = s.Profile
					dec.conflict.Title = s.Title
					dec.conflict.Project = s.Project
					plans[i].Conflicts = append(plans[i].Conflicts, *dec.conflict)
				}
				switch dec.action {
				case "identical":
					plans[i].Identical = append(plans[i].Identical, rel)
				case "replace":
					plans[i].Replace = append(plans[i].Replace, rel)
				default:
					plans[i].Kept = append(plans[i].Kept, KeptFile{rel, dec.reason})
				}
			} else {
				plans[i].Add = append(plans[i].Add, rel)
			}
		}
	}
	if len(plans) == 0 {
		return nil, nil, nil, errors.New("selected sessions contain no files")
	}
	for _, app := range absentApps {
		w := fmt.Sprintf("%s was not found on this computer, so the chats came without their %s entry", app, app)
		plans[0].Warnings = append(plans[0].Warnings, w)
		fmt.Fprintln(o.Log, "WARN", w)
	}
	return plans, rewrites, projectIDs, nil
}

// projectDirs returns a Claude Code session's archived project folder and the folder Claude
// Code expects for its rewritten cwd (equal when nothing moves).
func projectDirs(s archive.SessionEntry, rw pathmap.Rewrite, log io.Writer) (string, string, error) {
	var old string
	for _, f := range s.Files {
		if rest, ok := strings.CutPrefix(f, "claude-code/home/projects/"); ok {
			old = strings.SplitN(rest, "/", 2)[0]
			break
		}
	}
	if old == "" || rw == nil || s.ProjectPath == "" {
		return old, old, nil
	}
	mapped, ok := rw(s.ProjectPath)
	if !ok {
		return "", "", fmt.Errorf("session %q: no folder on this machine for %s; choose one (Restore tab or --to) or add a pathmap entry", s.Title, s.ProjectPath)
	}
	if st, err := os.Stat(mapped); err != nil || !st.IsDir() {
		fmt.Fprintf(log, "WARN %q: project folder %s does not exist here\n", s.Title, mapped)
	}
	return old, pathmap.ProjectDir(mapped), nil
}

func rewritesFileContent(prof, rel string) bool {
	return (prof == "claude-code" && strings.HasSuffix(rel, ".jsonl")) ||
		(prof == "claude-desktop" && strings.HasSuffix(rel, ".json")) ||
		(strings.HasPrefix(prof, "antigravity") && strings.HasPrefix(rel, "conversations/") && strings.HasSuffix(rel, ".db"))
}

func rewritePaths(rp RootPlan, rel, staged string, rw pathmap.Rewrite, projectID string, log io.Writer) error {
	var out []byte
	var unmapped []string
	switch {
	case rp.Profile == "claude-code" && strings.HasSuffix(rel, ".jsonl"):
		data, err := os.ReadFile(staged)
		if err != nil {
			return err
		}
		out, unmapped = pathmap.Transcript(data, hostOS, rw)
	case rp.Profile == "claude-desktop" && strings.HasSuffix(rel, ".json"):
		data, err := os.ReadFile(staged)
		if err != nil {
			return err
		}
		var err2 error
		if out, unmapped, err2 = pathmap.JSON(data, hostOS, rw); err2 != nil {
			return err2
		}
	case strings.HasPrefix(rp.Profile, "antigravity") && strings.HasPrefix(rel, "conversations/") && strings.HasSuffix(rel, ".db"):
		err := sqlitesnap.RewriteBlobs(staged, "trajectory_metadata_blob", "data", func(b []byte) ([]byte, bool) {
			cur := b
			changed := false
			if rw != nil {
				rewritten, um, ch := pathmap.Protobuf(cur, hostOS, rw)
				unmapped = append(unmapped, um...)
				if ch {
					cur = rewritten
					changed = true
				}
			}
			if projectID != "" {
				if rewritten, ch := pathmap.ProtobufSetField(cur, []uint64{18}, projectID); ch {
					cur = rewritten
					changed = true
				}
			}
			return cur, changed
		})
		if len(unmapped) > 0 {
			fmt.Fprintf(log, "WARN %s: %d paths have no mapping, left as-is (e.g. %s)\n", rel, len(unmapped), unmapped[0])
		}
		return err
	default:
		return nil
	}
	if len(unmapped) > 0 {
		fmt.Fprintf(log, "WARN %s: %d paths have no mapping, left as-is (e.g. %s)\n", rel, len(unmapped), unmapped[0])
	}
	return os.WriteFile(staged, out, 0o600)
}

// shouldReplace decides whether the archived copy may overwrite the live file at livePath.
// false keeps the live file; the plan shows the reason.
func shouldReplace(livePath string, archived archive.FileEntry) (bool, string) {
	st, err := os.Stat(livePath)
	if err != nil {
		return true, ""
	}
	mod := st.ModTime()
	// WAL databases write new data to <db>-wal first; the .db's own time lags behind.
	if w, err := os.Stat(livePath + "-wal"); err == nil && w.ModTime().After(mod) {
		mod = w.ModTime()
	}
	// 2s tolerance: FAT/exFAT and some sync tools round mtimes.
	if mod.After(archived.ModTime.Add(2 * time.Second)) {
		return false, "live copy is newer"
	}
	return true, ""
}

// upsertSummaries writes archived index rows into each Antigravity root's
// conversation_summaries.db in one transaction per DB, after snapshotting that DB into the
// quarantine folder. Sessions whose conversation file was kept (newer live copy) keep their
// live row too. Returns rows written, snapshots taken (for multi-DB rollback), and any error.
func workspaceProjectIDs(rows map[string]sqlitesnap.Row, excludeIDs map[string]bool) map[string]string {
	counts := map[string]map[string]int{}
	add := func(onlyNonExcluded bool) {
		for id, row := range rows {
			if onlyNonExcluded && excludeIDs[id] {
				continue
			}
			v, ok := row["raw_summary"]
			if !ok || v.T != "b" || v.V == "" {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(v.V)
			if err != nil {
				continue
			}
			pid := pathmap.ProtobufGetString(raw, []uint64{17, 18})
			if pid == "" {
				continue
			}
			var uris []string
			if json.Unmarshal([]byte(row["workspace_uris"].V), &uris) != nil {
				continue
			}
			for _, u := range uris {
				nu := normHostURI(u)
				if nu == "" {
					continue
				}
				if counts[nu] == nil {
					counts[nu] = map[string]int{}
				}
				counts[nu][pid]++
			}
		}
	}
	add(true)
	if len(counts) == 0 {
		add(false)
	}
	out := map[string]string{}
	for u, c := range counts {
		best, bestN := "", 0
		for pid, n := range c {
			if n > bestN || (n == bestN && pid < best) {
				best, bestN = pid, n
			}
		}
		if best != "" {
			out[u] = best
		}
	}
	return out
}

func targetWorkspaceProjectID(s archive.SessionEntry, rw pathmap.Rewrite, byURI map[string]string) string {
	if len(byURI) == 0 || rw == nil {
		return ""
	}
	if v, ok := s.SummaryRow["workspace_uris"]; ok {
		var uris []string
		if json.Unmarshal([]byte(v.V), &uris) == nil {
			for _, u := range uris {
				if m, ok := pathmap.URI(u, hostOS, rw); ok {
					if pid := byURI[normHostURI(m)]; pid != "" {
						return pid
					}
				}
			}
		}
	}
	if s.ProjectPath != "" {
		if mapped, ok := rw(s.ProjectPath); ok {
			rawURI := "file://" + filepath.ToSlash(mapped)
			if strings.Contains(mapped, ":") && !strings.HasPrefix(mapped, "/") {
				rawURI = "file:///" + filepath.ToSlash(mapped)
			}
			if m, ok := pathmap.URI(rawURI, hostOS, pathmap.Map{}.For(hostOS)); ok {
				return byURI[normHostURI(m)]
			}
		}
	}
	return ""
}

func normHostURI(u string) string {
	u = strings.TrimRight(u, "/")
	if m, ok := pathmap.URI(u, hostOS, pathmap.Map{}.For(hostOS)); ok {
		return strings.TrimRight(m, "/")
	}
	return u
}

func upsertSummaries(plans []RootPlan, chosen []archive.SessionEntry, rewrites map[string]pathmap.Rewrite, projectIDs map[string]string, ts string, quarantines map[string]bool, log io.Writer) (int, []DBSnapshot, error) {
	dirs := map[string]string{}
	kept := map[string]bool{}
	for _, rp := range plans {
		if rp.RootID == "data" {
			dirs[rp.Profile] = rp.Dir
		}
		for _, k := range rp.Kept {
			kept[rp.Profile+"/"+rp.RootID+"/"+k.Rel] = true
		}
	}
	rows := map[string][]sqlitesnap.Row{} // db path -> rows
	rwByDir := map[string]map[string]pathmap.Rewrite{}
	pidByDir := map[string]map[string]string{}
	var order []string
	var dirOrder []string
	for _, s := range chosen {
		dir, ok := dirs[s.Profile]
		if !ok || len(s.SummaryRow) == 0 {
			continue
		}
		keptConv := false
		for _, f := range s.Files {
			if kept[f] && strings.Contains(f, "/conversations/") {
				keptConv = true
			}
		}
		if keptConv {
			continue
		}
		rw, pid := rewrites[s.Key], projectIDs[s.Key]
		if rw != nil || pid != "" {
			if rwByDir[dir] == nil {
				rwByDir[dir] = map[string]pathmap.Rewrite{}
				pidByDir[dir] = map[string]string{}
				dirOrder = append(dirOrder, dir)
			}
			if rw != nil {
				rwByDir[dir][s.ID] = rw
			}
			if pid != "" {
				pidByDir[dir][s.ID] = pid
			}
		}
		db := filepath.Join(dir, "conversation_summaries.db")
		if !sqlitesnap.IsSQLite(db) {
			continue // app has never created its index here; it will discover the files itself
		}
		row := s.SummaryRow
		if rw != nil || pid != "" {
			cloned := false
			cloneRow := func() {
				if !cloned {
					row = maps.Clone(row)
					cloned = true
				}
			}
			if rw != nil {
				if v, ok := row["workspace_uris"]; ok {
					var uris []string
					if json.Unmarshal([]byte(v.V), &uris) == nil {
						for i, u := range uris {
							if m, ok := pathmap.URI(u, hostOS, rw); ok {
								uris[i] = m
							} else {
								fmt.Fprintf(log, "WARN %q: workspace %s has no mapping, left as-is\n", s.Title, u)
							}
						}
						b, _ := json.Marshal(uris)
						cloneRow()
						row["workspace_uris"] = sqlitesnap.Value{T: "s", V: string(b)}
					}
				}
			}
			if v, ok := row["raw_summary"]; ok && v.T == "b" && v.V != "" {
				if raw, err := base64.StdEncoding.DecodeString(v.V); err == nil {
					cur := raw
					changed := false
					if rw != nil {
						if out, _, ch := pathmap.Protobuf(cur, hostOS, rw); ch {
							cur = out
							changed = true
						}
					}
					if pid != "" {
						if out, ch := pathmap.ProtobufSetField(cur, []uint64{17, 18}, pid); ch {
							cur = out
							changed = true
						}
					}
					if changed {
						cloneRow()
						row["raw_summary"] = sqlitesnap.Value{T: "b", V: base64.StdEncoding.EncodeToString(cur)}
					}
				}
			}
		}
		if _, seen := rows[db]; !seen {
			order = append(order, db)
		}
		rows[db] = append(rows[db], row)
	}
	n := 0
	var snaps []DBSnapshot
	for _, db := range order {
		q := filepath.Join(filepath.Dir(filepath.Dir(db)), QuarantinePrefix+ts, filepath.Base(filepath.Dir(db))+"-index")
		if err := os.MkdirAll(q, 0o700); err != nil {
			return n, snaps, err
		}
		snapPath := filepath.Join(q, "conversation_summaries.db.before-restore")
		if _, err := sqlitesnap.Snapshot(db, snapPath, false); err != nil {
			return n, snaps, err
		}
		quarantines[q] = true
		var ids []string
		for _, r := range rows[db] {
			ids = append(ids, r["conversation_id"].V)
		}
		snaps = append(snaps, DBSnapshot{LivePath: db, SnapshotPath: snapPath, Keys: ids})
		if err := sqlitesnap.UpsertRows(db, "conversation_summaries", rows[db]); err != nil {
			return n, snaps, err
		}
		n += len(rows[db])
	}
	for _, dir := range dirOrder {
		rwMap := rwByDir[dir]
		pidMap := pidByDir[dir]
		for _, name := range []string{"agyhub_summaries_proto.pb", "jetbox_summaries_proto.pb"} {
			cachePath := filepath.Join(dir, name)
			raw, err := os.ReadFile(cachePath)
			if err != nil {
				continue
			}
			out, changed := pathmap.ProtobufMapEntries(raw, hostOS, rwMap, pidMap)
			if !changed {
				continue
			}
			q := filepath.Join(filepath.Dir(dir), QuarantinePrefix+ts, filepath.Base(dir)+"-index")
			if err := os.MkdirAll(q, 0o700); err != nil {
				return n, snaps, err
			}
			snapPath := filepath.Join(q, name+".before-restore")
			if err := os.WriteFile(snapPath, raw, 0o600); err != nil {
				return n, snaps, err
			}
			quarantines[q] = true
			ids := slices.Collect(maps.Keys(rwMap))
			for id := range pidMap {
				if rwMap[id] == nil {
					ids = append(ids, id)
				}
			}
			snaps = append(snaps, DBSnapshot{LivePath: cachePath, SnapshotPath: snapPath, Keys: ids})
			if err := replaceContents(cachePath, out); err != nil {
				return n, snaps, err
			}
		}
	}
	return n, snaps, nil
}

// replaceContents swaps in new contents for an existing file in one step and keeps its mode.
func replaceContents(path string, data []byte) error {
	perm := os.FileMode(0o600)
	if st, err := os.Stat(path); err == nil {
		perm = st.Mode().Perm()
	}
	tf, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	_, err = tf.Write(data)
	if err == nil {
		err = tf.Chmod(perm)
	}
	if cerr := tf.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tf.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tf.Name())
	}
	return err
}

func printPlan(w io.Writer, m *archive.Manifest, plans []RootPlan) {
	fmt.Fprintf(w, "archive: %s  %s/%s  created %s\n", m.Host, m.OS, m.Arch, m.CreatedUTC.Format(time.RFC3339))
	for _, rp := range plans {
		note := ""
		if rp.Creating {
			note = "  (directory will be created)"
		}
		fmt.Fprintf(w, "%-16s %-6s %s%s\n  add %d, replace %d, identical %d, keep %d, remove->quarantine %d\n",
			rp.Profile, rp.RootID, rp.Dir, note, len(rp.Add), len(rp.Replace), len(rp.Identical), len(rp.Kept), len(rp.Remove))
		for _, rel := range append(append([]string{}, rp.Add...), rp.Replace...) {
			if d, ok := rp.Dest[rel]; ok {
				fmt.Fprintf(w, "    → %s\n", d)
			}
		}
		for _, k := range rp.Kept {
			fmt.Fprintf(w, "    = keep live %s (%s)\n", k.Rel, k.Reason)
		}
		for _, c := range rp.Conflicts {
			fmt.Fprintf(w, "    ! conflict %s: %s (live=%d turns, archive=%d turns)\n", c.Rel, c.Reason, c.LiveTurns, c.ArchiveTurns)
		}
		for i, rel := range rp.Remove {
			if i == 10 {
				fmt.Fprintf(w, "    ... and %d more\n", len(rp.Remove)-10)
				break
			}
			fmt.Fprintf(w, "    - %s\n", rel)
		}
	}
}

// Leftovers lists quarantine folders from earlier restores, next to the app data folders.
func Leftovers(overrides map[string]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range profile.All() {
		for _, r := range p.Roots {
			d := profile.Resolve(p, r, overrides)
			if d == "" {
				continue
			}
			found, _ := filepath.Glob(filepath.Join(filepath.Dir(d), QuarantinePrefix+"*"))
			old, _ := filepath.Glob(filepath.Join(filepath.Dir(d), ".chatvault-prerestore-*")) // before the rename
			found = append(found, old...)
			for _, f := range found {
				if !seen[f] {
					seen[f] = true
					out = append(out, f)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

func unredact(rp RootPlan, rel, staged, live string) error {
	switch {
	case rp.Kinds[rel] == archive.KindJSONRedacted:
		data, err := os.ReadFile(staged)
		if err != nil {
			return err
		}
		cur, _ := os.ReadFile(live) // missing live file: placeholders are dropped
		out, err := redact.Restore(data, cur)
		if err != nil {
			return err
		}
		return os.WriteFile(staged, out, 0o600)
	case rp.Kinds[rel] == archive.KindSQLite:
		for _, rs := range rp.Root.RedactSQL {
			if match.Match(rs.File, rel) && sqlitesnap.IsSQLite(live) {
				if _, err := sqlitesnap.CarryOver(live, staged, rs.Table, rs.KeyCol, rs.KeyRegex); err != nil {
					return fmt.Errorf("carry over secrets: %w", err)
				}
			}
		}
	}
	return nil
}

// quarantine moves dir/rel (when withMain) and its SQLite sidecars into q/rel.
func quarantine(do func(from, to string) error, dir, q, rel string, withMain bool) error {
	src := filepath.Join(dir, filepath.FromSlash(rel))
	dst := filepath.Join(q, filepath.FromSlash(rel))
	suffixes := append([]string{}, sqlitesnap.Sidecars...)
	if withMain {
		suffixes = append([]string{""}, suffixes...)
	}
	for _, s := range suffixes {
		if _, err := os.Lstat(src + s); err != nil {
			continue
		}
		if err := do(src+s, dst+s); err != nil {
			return err
		}
	}
	return nil
}

// moveFile renames, falling back to copy+remove across volumes.
func moveFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	if err := os.Rename(from, to); err == nil {
		return nil
	} else if _, statErr := os.Stat(from); statErr != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	st, _ := in.Stat()
	perm := os.FileMode(0o600)
	if st != nil {
		perm = st.Mode().Perm()
	}
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		in.Close()
		return err
	}
	_, err = io.Copy(out, in)
	in.Close()
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(to)
		return err
	}
	if st != nil {
		os.Chtimes(to, st.ModTime(), st.ModTime())
	}
	return os.Remove(from)
}

package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
)

const syncTimeSkew = 2 * time.Second

// SyncPathMapResult reports the outcome of merging local PathMap entries with your server.
type SyncPathMapResult struct {
	Pairs       pathmap.Map `json:"pairs"`
	AddedLocal  int         `json:"added_local"`
	AddedRemote int         `json:"added_remote"`
}

// SyncSessionDiff describes one session that differs between the local machine and your server.
type SyncSessionDiff struct {
	Key           string    `json:"key"`
	ArchiveKey    string    `json:"archive_key,omitempty"` // its key inside the archive, when that differs
	Profile       string    `json:"profile"`
	Title         string    `json:"title"`
	Project       string    `json:"project"`
	ProjectPath   string    `json:"project_path,omitempty"`
	Reason        string    `json:"reason"` // missing_locally, newer_remotely, missing_remotely, newer_locally
	ArchiveName   string    `json:"archive_name,omitempty"`
	SourceOS      string    `json:"source_os,omitempty"`
	SourceHost    string    `json:"source_host,omitempty"`
	RemoteUpdated time.Time `json:"remote_updated,omitempty"`
	LocalUpdated  time.Time `json:"local_updated,omitempty"`
	Size          int64     `json:"size"`
	TargetPath    string    `json:"target_path,omitempty"`
	NeedsMap      bool      `json:"needs_map,omitempty"`
	Unencrypted   bool      `json:"unencrypted,omitempty"`
	Conflict      bool      `json:"conflict,omitempty"` // changed on both computers; waits for ResolveConflict
}

func (d SyncSessionDiff) archiveKey() string {
	if d.ArchiveKey != "" {
		return d.ArchiveKey
	}
	return d.Key
}

// localKey is the key a server entry has on this computer. Project memory is named after its
// project folder, which differs between Windows and Linux; other chats have an id of their own.
func localKey(se archive.SessionEntry, sourceOS, goos string, pm pathmap.Map, locals []catalog.Session) string {
	if se.Format != "memory" {
		return se.Key
	}
	key := se.Key
	if sourceOS != goos {
		if target, ok := pm.Path(se.ProjectPath, goos); ok {
			key = se.Profile + ":memory:" + pathmap.ProjectDir(target)
		}
	}
	if goos == "windows" { // C--w-app and c--w-app are the same folder there
		for _, l := range locals {
			if strings.EqualFold(l.Key, key) {
				return l.Key
			}
		}
	}
	return key
}

// SyncStatus summarizes how local conversations compare against archives stored on your server.
type SyncStatus struct {
	Configured     bool              `json:"configured"`
	RemoteHost     string            `json:"remote_host,omitempty"`
	RemoteDir      string            `json:"remote_dir,omitempty"`
	FolderLive     bool              `json:"folder_live"`
	FolderWritable bool              `json:"folder_writable"`
	LatencyMs      int64             `json:"latency_ms"`
	CheckedAt      time.Time         `json:"checked_at"`
	RemoteArchives int               `json:"remote_archives"`
	LockedArchives int               `json:"locked_archives,omitempty"`
	LatestArchive  string            `json:"latest_archive,omitempty"`
	LatestBackupAt *time.Time        `json:"latest_backup_at,omitempty"`
	BackedUpCount  int               `json:"backed_up_count"`
	TotalLocal     int               `json:"total_local"`
	BackedUpStatus map[string]string `json:"backed_up_status,omitempty"`
	InSync         bool              `json:"in_sync"`
	RemoteNewer    []SyncSessionDiff `json:"remote_newer,omitempty"`
	LocalNewer     []SyncSessionDiff `json:"local_newer,omitempty"`
	RunningApps    []string          `json:"running_apps,omitempty"`
	PathMapPairs   int               `json:"pathmap_pairs"`
	ClockAhead     int64             `json:"clock_ahead,omitempty"` // seconds, set only when far enough off to matter
	Error          string            `json:"error,omitempty"`
	Problem        *FriendlyErr      `json:"problem,omitempty"`       // Error in plain words
	NeedsSignIn    bool              `json:"needs_sign_in,omitempty"` // Google Drive has to be connected again
}

func (st *SyncStatus) fail(err error) {
	st.Error = err.Error()
	fe := FriendlyError(err)
	st.Problem, st.NeedsSignIn = &fe, errors.Is(err, googleauth.ErrReconnect)
}

// SyncRequest configures a one-action Pull -> Merge -> Push sync run.
type SyncRequest struct {
	Pull     bool              `json:"pull"`
	Push     bool              `json:"push"`
	Sessions []string          `json:"sessions,omitempty"`
	Only     []string          `json:"only,omitempty"` // limit both directions to these chats
	Targets  map[string]string `json:"targets,omitempty"`
	DryRun   bool              `json:"dry_run,omitempty"`
}

// SyncResult summarizes a completed or dry-run sync operation.
type SyncResult struct {
	DryRun          bool               `json:"dry_run"`
	PathMap         *SyncPathMapResult `json:"pathmap,omitempty"`
	PulledSessions  int                `json:"pulled_sessions"`
	PulledAdded     int                `json:"pulled_added"`
	PulledUpdated   int                `json:"pulled_updated"`
	Pushed          bool               `json:"pushed"`
	PushedArchive   string             `json:"pushed_archive,omitempty"`
	PushedSessions  int                `json:"pushed_sessions"`
	SkippedUnmapped []string           `json:"skipped_unmapped,omitempty"`
	FailedSessions  int                `json:"failed_sessions,omitempty"` // could not be brought in or uploaded; Warnings says why
	Conflicts       []SyncSessionDiff  `json:"conflicts,omitempty"`
	Warnings        []string           `json:"warnings,omitempty"`
	StatusBefore    *SyncStatus        `json:"status_before,omitempty"`
	ElapsedMs       int64              `json:"elapsed_ms"`
}

func normWinPath(p string) string {
	return strings.ToLower(strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(p), "/", `\`), `\`))
}

func normLinPath(p string) string {
	return strings.TrimRight(filepath.ToSlash(strings.TrimSpace(p)), "/")
}

// MergePathMaps unions local and remote path mappings, giving local pairs precedence on collision.
func MergePathMaps(local, rem pathmap.Map) (merged pathmap.Map, addedFromRemote int) {
	seenWin := map[string]bool{}
	seenLin := map[string]bool{}
	for _, p := range local {
		w := strings.TrimSpace(p.Windows)
		l := strings.TrimSpace(p.Linux)
		if w == "" || l == "" {
			continue
		}
		nw, nl := normWinPath(w), normLinPath(l)
		if seenWin[nw] || seenLin[nl] {
			continue
		}
		seenWin[nw] = true
		seenLin[nl] = true
		merged = append(merged, pathmap.Pair{Windows: w, Linux: l})
	}
	for _, p := range rem {
		w := strings.TrimSpace(p.Windows)
		l := strings.TrimSpace(p.Linux)
		if w == "" || l == "" {
			continue
		}
		nw, nl := normWinPath(w), normLinPath(l)
		if seenWin[nw] || seenLin[nl] {
			continue
		}
		seenWin[nw] = true
		seenLin[nl] = true
		merged = append(merged, pathmap.Pair{Windows: w, Linux: l})
		addedFromRemote++
	}
	return merged, addedFromRemote
}

func samePlace(a, b pathmap.Pair) (win, lin bool) {
	return normWinPath(a.Windows) == normWinPath(b.Windows), normLinPath(a.Linux) == normLinPath(b.Linux)
}

// pathMapMinus returns the pairs of a that b does not have.
func pathMapMinus(a, b pathmap.Map) pathmap.Map {
	return slices.DeleteFunc(slices.Clone(a), func(p pathmap.Pair) bool {
		return slices.ContainsFunc(b, func(q pathmap.Pair) bool {
			win, lin := samePlace(p, q)
			return win && lin
		})
	})
}

// pathMapWith returns m with add in it, replacing pairs for the same folders.
func pathMapWith(m, add pathmap.Map) pathmap.Map {
	kept := slices.DeleteFunc(slices.Clone(m), func(p pathmap.Pair) bool {
		return slices.ContainsFunc(add, func(q pathmap.Pair) bool {
			win, lin := samePlace(p, q)
			return win || lin
		})
	})
	return append(kept, add...)
}

// mergeSharedPathMap carries edits and removals made since base in both directions; an edit made
// here wins over one made there. Without a base nothing tells an edit from a difference, so each
// side only gains the pairs it has no counterpart for.
func mergeSharedPathMap(local, rem pathmap.Map, base *config.PathMapBase) (newLocal, newRem pathmap.Map) {
	if base == nil {
		newLocal, _ = MergePathMaps(local, rem)
		newRem, _ = MergePathMaps(rem, local)
		return newLocal, newRem
	}
	local, _ = MergePathMaps(local, nil)
	rem, _ = MergePathMaps(rem, nil)
	edited := pathMapMinus(local, base.Local)
	unchanged := pathMapMinus(pathMapMinus(local, edited), pathMapMinus(base.Remote, rem))
	newLocal = pathMapWith(pathMapWith(unchanged, pathMapMinus(rem, base.Remote)), edited)
	newRem = pathMapWith(pathMapMinus(rem, pathMapMinus(base.Local, local)), edited)
	return newLocal, newRem
}

// pathMapServer identifies where a shared folder mapping was read. A base from one place says nothing
// about another: used there, pairs the other place never had would look removed.
func pathMapServer(r config.RemoteConfig) string {
	if r.IsDrive() {
		return "gdrive:" + r.Drive.AccountID + ":" + r.Drive.FolderID
	}
	return fmt.Sprintf("%s:%d%s", r.Host, r.Port, r.RemoteDir)
}

// SyncPathMap merges shared-pathmap.json on your server with local config.json PathMap.
func (s *Service) SyncPathMap(ctx context.Context) (*SyncPathMapResult, error) {
	server := pathMapServer(s.Config().Remote) // where c reads and writes, even if settings change meanwhile
	c, err := s.remoteClient()
	if err != nil {
		return nil, err
	}
	rem, stale, err := c.ReadPathMap(ctx)
	if err != nil {
		return nil, err
	}
	// The file, not this process's copy: auto-sync may have waited at its popup while settings changed.
	cfg, err := config.Load(s.cfgPath)
	if err != nil {
		return nil, err
	}
	base := cfg.PathMapBase
	if rem == nil || (base != nil && base.Server != server) {
		base = nil
	}
	newLocal, newRem := mergeSharedPathMap(cfg.PathMap, rem, base)
	res := &SyncPathMapResult{
		Pairs:       newLocal,
		AddedLocal:  len(pathMapMinus(newLocal, cfg.PathMap)),
		AddedRemote: len(pathMapMinus(newRem, rem)),
	}
	changed := res.AddedLocal > 0 || len(pathMapMinus(cfg.PathMap, newLocal)) > 0
	if changed {
		cfg.PathMap = newLocal
	}
	var werr error
	if res.AddedRemote > 0 || stale || len(pathMapMinus(rem, newRem)) > 0 {
		werr = c.WritePathMap(ctx, newRem)
	}
	if werr == nil {
		next := &config.PathMapBase{Server: server, Local: newLocal, Remote: newRem}
		if cfg.PathMapBase == nil || !samePathMapBase(*cfg.PathMapBase, *next) {
			cfg.PathMapBase = next
			changed = true
		}
	}
	if changed {
		if err := s.SaveConfig(cfg); err != nil {
			return nil, err
		}
	}
	if werr != nil {
		return nil, werr
	}
	return res, nil
}

func samePathMapBase(a, b config.PathMapBase) bool {
	same := func(x, y pathmap.Map) bool { return len(pathMapMinus(x, y)) == 0 && len(pathMapMinus(y, x)) == 0 }
	return a.Server == b.Server && same(a.Local, b.Local) && same(a.Remote, b.Remote)
}

// clockTolerance is how many seconds a computer's clock may be off before sync warns. Sync picks
// the newer copy by time, so a wrong clock can pick the wrong one.
const clockTolerance = 120

type remoteLatest struct {
	entry      archive.SessionEntry
	archive    string
	sourceOS   string
	sourceHost string
}

// RenameRemoteFolder renames the remote backup directory on your server and saves the new path in config.json.
func (s *Service) RenameRemoteFolder(ctx context.Context, newDir string) (string, error) {
	if s.Config().Remote.IsDrive() {
		return "", errors.New("rename the folder in Google Drive itself; SessionBridge keeps following it")
	}
	c, err := s.sftpClient()
	if err != nil {
		return "", err
	}
	renamed, err := c.RenameDir(ctx, newDir)
	if err != nil {
		return "", err
	}
	cfg := s.Config()
	oldDir, oldServer := cfg.Remote.RemoteDir, pathMapServer(cfg.Remote)
	cfg.Remote.RemoteDir = renamed
	if b := cfg.PathMapBase; b != nil && b.Server == oldServer { // the shared mapping moved along
		cfg.PathMapBase = &config.PathMapBase{Server: pathMapServer(cfg.Remote), Local: b.Local, Remote: b.Remote}
	}
	if err := s.SaveConfig(cfg); err != nil {
		return "", err
	}
	s.appendHistory(config.HistoryEntry{
		Kind:    "rename",
		OS:      runtime.GOOS,
		Archive: oldDir,
		Remote:  renamed,
		Status:  "ok",
	})
	return renamed, nil
}

// SyncStatus compares local sessions against the newest copies indexed in your server archives.
func (s *Service) SyncStatus(ctx context.Context) (*SyncStatus, error) {
	s.reloadState()
	cfg := s.Config()
	st := &SyncStatus{
		Configured:   cfg.Remote.Configured() && cfg.Remote.Enabled,
		RemoteHost:   cfg.Remote.Place(),
		RemoteDir:    cfg.Remote.Folder(),
		CheckedAt:    time.Now().UTC(),
		PathMapPairs: len(cfg.PathMap),
	}
	if !st.Configured {
		return st, nil
	}

	tr, err := s.RemoteTest(ctx)
	if err != nil {
		st.FolderLive = false
		st.fail(err)
		return st, err
	}
	st.FolderLive = true
	st.FolderWritable = tr.Writable
	st.LatencyMs = tr.LatencyMs
	if tr.Writable && (tr.ClockAhead > clockTolerance || tr.ClockAhead < -clockTolerance) {
		st.ClockAhead = tr.ClockAhead
	}
	if tr.RemoteDir != "" {
		st.RemoteDir = tr.RemoteDir
	}

	rems, err := s.RemoteList(ctx)
	if err != nil {
		st.fail(err)
		return st, err
	}
	st.RemoteArchives = len(rems)
	if len(rems) > 0 {
		st.LatestArchive = rems[0].Name
		t := rems[0].ModTime
		if rems[0].Manifest != nil && !rems[0].Manifest.CreatedUTC.IsZero() {
			t = rems[0].Manifest.CreatedUTC
		}
		st.LatestBackupAt = &t
	}

	locals, err := s.ScanSessions(nil)
	if err != nil {
		st.Error = err.Error()
		return st, err
	}
	latestRemote := map[string]remoteLatest{}
	latestUnencrypted := map[string]remoteLatest{}
	for _, ra := range rems {
		if ra.Locked {
			st.LockedArchives++
		}
		if ra.Manifest == nil {
			continue
		}
		latest := latestRemote
		if cfg.Remote.Encrypts() && !ra.Encrypted {
			latest = latestUnencrypted
		}
		for _, se := range ra.Manifest.Sessions {
			if catalog.ClassifyNoise(se.Profile, se.Title, se.Project, se.ProjectPath, -1, false) != "" {
				continue
			}
			if !se.HasChat() {
				continue // listed by an older version that could not read it
			}
			key := localKey(se, ra.Manifest.OS, runtime.GOOS, cfg.PathMap, locals)
			prev, ok := latest[key]
			if !ok || se.Updated.After(prev.entry.Updated) {
				latest[key] = remoteLatest{
					entry:      se,
					archive:    ra.Name,
					sourceOS:   ra.Manifest.OS,
					sourceHost: ra.Manifest.Host,
				}
			}
		}
	}

	var realLocals []catalog.Session
	for _, l := range locals {
		if l.NoiseReason != "" {
			continue
		}
		realLocals = append(realLocals, l)
	}
	st.TotalLocal = len(realLocals)
	st.BackedUpStatus = make(map[string]string, len(realLocals))
	localByKey := make(map[string]catalog.Session, len(realLocals))
	for _, l := range realLocals {
		localByKey[l.Key] = l
	}

	known := s.syncConflicts()
	deleted := s.State().Deleted
	pullProfs := map[string]bool{}
	addPull := func(key string, rl remoteLatest, unencrypted bool) {
		loc, ok := localByKey[key]
		if !ok || rl.entry.Updated.After(loc.Updated.Add(syncTimeSkew)) {
			if at, gone := deleted[key]; gone && !ok && !rl.entry.Updated.After(at) {
				return // deleted here on purpose
			}
			c, conflict := known[key]
			conflict = conflict && ok && c.RemoteUpdated.Equal(rl.entry.Updated)
			if conflict && c.Kept {
				return
			}
			reason := "missing_locally"
			var locTime time.Time
			if ok {
				reason = "newer_remotely"
				locTime = loc.Updated
			}
			target, okTarget := restore.DefaultTarget(rl.entry, rl.sourceOS, cfg.PathMap)
			needsMap := rl.sourceOS != runtime.GOOS && rl.entry.ProjectPath != "" && !okTarget
			diff := SyncSessionDiff{
				Key:           key,
				Profile:       rl.entry.Profile,
				Title:         rl.entry.Title,
				Project:       rl.entry.Project,
				ProjectPath:   rl.entry.ProjectPath,
				Reason:        reason,
				ArchiveName:   rl.archive,
				SourceOS:      rl.sourceOS,
				SourceHost:    rl.sourceHost,
				RemoteUpdated: rl.entry.Updated,
				LocalUpdated:  locTime,
				Size:          rl.entry.Size,
				TargetPath:    target,
				NeedsMap:      needsMap,
				Unencrypted:   unencrypted,
				Conflict:      conflict,
			}
			if rl.entry.Key != key {
				diff.ArchiveKey = rl.entry.Key
			}
			st.RemoteNewer = append(st.RemoteNewer, diff)
			pullProfs[rl.entry.Profile] = true
		}
	}
	for key, rl := range latestRemote {
		addPull(key, rl, false)
	}
	for key, rl := range latestUnencrypted {
		if enc, ok := latestRemote[key]; !ok || rl.entry.Updated.After(enc.entry.Updated.Add(syncTimeSkew)) {
			addPull(key, rl, true)
		}
	}

	for _, loc := range realLocals {
		rl, ok := latestRemote[loc.Key]
		if !ok {
			st.LocalNewer = append(st.LocalNewer, SyncSessionDiff{
				Key:          loc.Key,
				Profile:      loc.Profile,
				Title:        loc.Title,
				Project:      loc.Project,
				ProjectPath:  loc.ProjectPath,
				Reason:       "missing_remotely",
				LocalUpdated: loc.Updated,
				Size:         loc.Size,
			})
			continue
		}
		st.BackedUpCount++
		if loc.Updated.After(rl.entry.Updated.Add(syncTimeSkew)) {
			st.BackedUpStatus[loc.Key] = "outdated"
			st.LocalNewer = append(st.LocalNewer, SyncSessionDiff{
				Key:           loc.Key,
				Profile:       loc.Profile,
				Title:         loc.Title,
				Project:       loc.Project,
				ProjectPath:   loc.ProjectPath,
				Reason:        "newer_locally",
				LocalUpdated:  loc.Updated,
				RemoteUpdated: rl.entry.Updated,
				Size:          loc.Size,
			})
		} else {
			st.BackedUpStatus[loc.Key] = "synced"
		}
	}

	sort.Slice(st.RemoteNewer, func(i, j int) bool { return st.RemoteNewer[i].RemoteUpdated.After(st.RemoteNewer[j].RemoteUpdated) })
	sort.Slice(st.LocalNewer, func(i, j int) bool { return st.LocalNewer[i].LocalUpdated.After(st.LocalNewer[j].LocalUpdated) })

	if len(pullProfs) > 0 {
		if procs, perr := s.listProcs(); perr == nil {
			for pName := range pullProfs {
				if p, ok := profile.Get(pName); ok && len(profile.BusyProcs(p, procs)) > 0 {
					st.RunningApps = append(st.RunningApps, pName)
				}
			}
			sort.Strings(st.RunningApps)
		}
	}
	st.InSync = len(st.RemoteNewer) == 0 && len(st.LocalNewer) == 0 && st.LockedArchives == 0
	return st, nil
}

// noteUnreadable reports chats that could not be uploaded. They stay listed as not backed up.
func (s *Service) noteUnreadable(res *SyncResult, st *SyncStatus, keys []string) {
	for _, k := range keys {
		title := k
		for _, d := range st.LocalNewer {
			if d.Key == k && d.Title != "" {
				title = d.Title
			}
		}
		res.FailedSessions++
		res.Warnings = append(res.Warnings, fmt.Sprintf("%q (%s) could not be read, so it was not uploaded", title, k))
	}
}

// RunSync executes Pull Newer -> Smart Merge Restore -> Push Local Snapshot in one action.
func (s *Service) RunSync(ctx context.Context, req SyncRequest, prog progress.Func) (*SyncResult, error) {
	if !req.Pull && !req.Push {
		req.Pull = true
		req.Push = true
	}
	start := time.Now()
	res := &SyncResult{DryRun: req.DryRun}

	if !req.DryRun {
		progress.Emit(prog, progress.Event{Stage: "Syncing", Label: "Merging shared PathMap"})
		if pmRes, err := s.SyncPathMap(ctx); err == nil {
			res.PathMap = pmRes
		} else {
			res.Warnings = append(res.Warnings, "PathMap sync skipped: "+err.Error())
		}
	}

	progress.Emit(prog, progress.Event{Stage: "Checking", Label: "Comparing chats here and on the server"})
	st, err := s.SyncStatus(ctx)
	if err != nil {
		return nil, err
	}
	if !st.Configured && !s.Config().Remote.Configured() {
		return nil, errors.New("no place for backups is set up: connect a server or Google Drive first")
	}
	if len(req.Only) > 0 {
		skip := func(d SyncSessionDiff) bool { return !slices.Contains(req.Only, d.Key) }
		st.RemoteNewer = slices.DeleteFunc(st.RemoteNewer, skip)
		st.LocalNewer = slices.DeleteFunc(st.LocalNewer, skip)
	}
	if st.ClockAhead != 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("this computer's clock differs from the server's by %s, so sync may misjudge which copy is newer", time.Duration(st.ClockAhead)*time.Second))
	}
	res.StatusBefore = st
	if st.LockedArchives > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%d server backup(s) could not be read: check the archive passphrase on this computer", st.LockedArchives))
	}
	if req.DryRun {
		res.ElapsedMs = time.Since(start).Milliseconds()
		return res, nil
	}

	var firstErr error
	// Pull newer or missing sessions grouped by source remote archive.
	if req.Pull && len(st.RemoteNewer) > 0 {
		byArch := map[string][]string{}
		var archOrder []string
		targetsByArch := map[string]map[string]string{}
		// Restore refuses while an app runs; skip just that app's sessions so the rest still syncs.
		busy := map[string]int{}
		for _, a := range st.RunningApps {
			busy[a] = 0
		}
		unencrypted := 0
		for _, d := range st.RemoteNewer {
			if d.Unencrypted {
				unencrypted++
				continue
			}
			if d.Conflict {
				res.Conflicts = append(res.Conflicts, d)
				continue
			}
			if _, ok := busy[d.Profile]; ok {
				busy[d.Profile]++
				continue
			}
			explicitTarget := ""
			if req.Targets != nil {
				explicitTarget = req.Targets[d.Key]
			}
			if d.NeedsMap && explicitTarget == "" {
				res.SkippedUnmapped = append(res.SkippedUnmapped, d.Key)
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped %q (%s): add a PathMap entry or restore interactively to pick its project folder", d.Title, d.Key))
				continue
			}
			if _, ok := byArch[d.ArchiveName]; !ok {
				archOrder = append(archOrder, d.ArchiveName)
				targetsByArch[d.ArchiveName] = map[string]string{}
			}
			byArch[d.ArchiveName] = append(byArch[d.ArchiveName], d.archiveKey())
			if explicitTarget != "" {
				targetsByArch[d.ArchiveName][d.archiveKey()] = explicitTarget
			} else if d.TargetPath != "" {
				targetsByArch[d.ArchiveName][d.archiveKey()] = d.TargetPath
			}
		}
		if unencrypted > 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("skipped %d session(s) stored in unencrypted server backups: open those backups yourself to restore them, or turn on encryption on the computer that made them", unencrypted))
		}
		for _, a := range st.RunningApps {
			if n := busy[a]; n > 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped pulling %d %s session(s) because it is running: close it and sync again", n, a))
			}
		}
		for _, archName := range archOrder {
			keys := byArch[archName]
			var rsum *RestoreSummary
			localArch, perr := s.RemoteDownload(ctx, archName, false, prog)
			if perr == nil {
				rsum, perr = s.ApplyRestore(RestoreRequest{
					Archive:  localArch,
					Sessions: keys,
					Targets:  targetsByArch[archName],
					Policy:   restore.PolicySmart,
				}, prog)
			}
			if perr != nil {
				if ctx.Err() != nil {
					return res, perr
				}
				// One bad backup must not keep the others, or this computer's own chats, from syncing.
				if firstErr == nil {
					firstErr = perr
				}
				res.FailedSessions += len(keys)
				res.Warnings = append(res.Warnings, fmt.Sprintf("could not bring in %d chat(s) from %s: %v", len(keys), archName, perr))
				continue
			}
			kept := map[string]bool{}
			for _, c := range rsum.Conflicts {
				if c.Choice == "" {
					kept[c.SessionKey] = true
				}
			}
			for _, d := range st.RemoteNewer {
				if kept[d.archiveKey()] && d.ArchiveName == archName {
					d.Conflict = true
					res.Conflicts = append(res.Conflicts, d)
					s.setSyncConflict(d.Key, &config.SyncConflict{RemoteUpdated: d.RemoteUpdated})
				}
			}
			res.PulledSessions += len(keys) - len(kept)
			res.PulledAdded += rsum.Added
			res.PulledUpdated += rsum.Updated
			res.Warnings = append(res.Warnings, rsum.Warnings...)
		}
	}

	for _, d := range res.Conflicts {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%q changed on both computers; this computer's longer copy was kept. Compare them in the app, or pick one with `sessionbridge resolve %s local|server`", d.Title, d.Key))
	}

	// Push if any local session is missing or newer on this machine (or explicit sessions were chosen).
	if req.Push && (len(st.LocalNewer) > 0 || len(req.Sessions) > 0) {
		verify := true
		sessions := req.Sessions
		if len(sessions) == 0 { // upload only what changed; status reads each session's latest copy across all VPC archives
			for _, d := range st.LocalNewer {
				sessions = append(sessions, d.Key)
			}
		}
		bsum, berr := s.RunBackup(ctx, BackupRequest{
			Sessions: sessions,
			Verify:   &verify,
			Upload:   true,
		}, prog)
		switch {
		case errors.Is(berr, backup.ErrUnreadable):
			if firstErr == nil {
				firstErr = berr
			}
			s.noteUnreadable(res, st, sessions)
		case berr != nil:
			return res, berr
		default:
			res.Pushed = true
			res.PushedArchive = bsum.RemoteUploaded
			res.PushedSessions = bsum.SessionsCount
			s.noteUnreadable(res, st, bsum.Unreadable)
		}
	}
	if firstErr != nil && !res.Pushed && res.PulledSessions == 0 {
		return res, firstErr // nothing worked, so do not report a finished sync
	}

	res.ElapsedMs = time.Since(start).Milliseconds()
	s.appendHistory(config.HistoryEntry{
		Kind:      "sync",
		OS:        runtime.GOOS,
		Remote:    res.PushedArchive,
		Sessions:  res.PulledSessions + res.PushedSessions,
		ElapsedMs: res.ElapsedMs,
		Counts: config.HistoryCounts{
			Added:    res.PulledAdded,
			Updated:  res.PulledUpdated,
			Warnings: len(res.Warnings),
		},
		Status: "ok",
	})
	return res, nil
}

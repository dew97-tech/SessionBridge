// Package app provides the shared application service used by the CLI, TUI, and Desktop GUI.
package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/googleauth"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/remote"
	"sessionbridge/internal/restore"
	"sessionbridge/internal/version"
)

// OSDetails describes the current machine for auto-detected OS badges.
type OSDetails struct {
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Host        string `json:"host"`
	PrettyLabel string `json:"pretty_label"`
}

// RootInfo describes a discovered profile root.
type RootInfo struct {
	ID    string  `json:"id"`
	Path  string  `json:"path"`
	Files int     `json:"files"`
	MB    float64 `json:"mb"`
}

// ProfileInfo describes one app profile's discovery state.
type ProfileInfo struct {
	Name    string     `json:"name"`
	Desc    string     `json:"desc"`
	Version string     `json:"version,omitempty"`
	Running []string   `json:"running,omitempty"`
	Roots   []RootInfo `json:"roots"`
}

// LocalArchive represents a local .tar.zst archive in the configured destination.
type LocalArchive struct {
	Path        string            `json:"path"`
	Rel         string            `json:"rel"`
	Name        string            `json:"name"`
	Size        int64             `json:"size"`
	Sessions    int               `json:"sessions"`
	FromSidecar bool              `json:"from_sidecar"`
	Verified    bool              `json:"verified"`
	VerifiedAt  *time.Time        `json:"verified_at,omitempty"`
	OnVPS       bool              `json:"on_vps"`
	RemoteName  string            `json:"remote_name,omitempty"`
	Manifest    *archive.Manifest `json:"manifest"`
}

// DeleteArchiveRequest specifies a local archive to remove and optionally its VPC mirror.
type DeleteArchiveRequest struct {
	Path         string `json:"path"`
	DeleteRemote bool   `json:"delete_remote,omitempty"`
	RemoteName   string `json:"remote_name,omitempty"`
}

// DeleteArchiveResult summarizes what DeleteLocalArchive removed.
type DeleteArchiveResult struct {
	Path          string `json:"path"`
	LocalDeleted  bool   `json:"local_deleted"`
	RemoteDeleted bool   `json:"remote_deleted"`
	RemoteName    string `json:"remote_name,omitempty"`
}

// BackupRequest specifies parameters for a backup run.
type BackupRequest struct {
	Profiles []string `json:"profiles,omitempty"`
	Sessions []string `json:"sessions,omitempty"`
	Dest     string   `json:"dest,omitempty"`
	Optional bool     `json:"optional,omitempty"`
	Verify   *bool    `json:"verify,omitempty"`
	Upload   bool     `json:"upload,omitempty"`
	Label    string   `json:"label,omitempty"`
}

// BackupSummary summarizes a completed backup.
type BackupSummary struct {
	ArchivePath    string            `json:"archive_path"`
	SizeBytes      int64             `json:"size_bytes"`
	UnpackedBytes  int64             `json:"unpacked_bytes"`
	FilesCount     int               `json:"files_count"`
	SessionsCount  int               `json:"sessions_count"`
	RedactedCount  int               `json:"redacted_count"`
	SkippedCount   int               `json:"skipped_count"`
	Unreadable     []string          `json:"unreadable,omitempty"` // chosen chats that could not be read and are not in the backup
	Verified       bool              `json:"verified"`
	RemoteUploaded string            `json:"remote_uploaded,omitempty"`
	ElapsedMs      int64             `json:"elapsed_ms"`
	Log            string            `json:"log"`
	Manifest       *archive.Manifest `json:"manifest"`
}

// RestoreRequest specifies parameters for preflight, planning, or applying a restore.
type RestoreRequest struct {
	Archive         string            `json:"archive"`
	Profiles        []string          `json:"profiles,omitempty"`
	Sessions        []string          `json:"sessions,omitempty"`
	Targets         map[string]string `json:"targets,omitempty"`
	Policy          string            `json:"policy,omitempty"`
	ConflictChoices map[string]string `json:"conflict_choices,omitempty"`
	DryRun          bool              `json:"dry_run,omitempty"`
}

// RestoreSummary summarizes a dry-run or applied restore.
type RestoreSummary struct {
	Archive       string                  `json:"archive"`
	SourceOS      string                  `json:"source_os"`
	TargetOS      string                  `json:"target_os"`
	CrossOS       bool                    `json:"cross_os"`
	DryRun        bool                    `json:"dry_run"`
	Policy        string                  `json:"policy"`
	Added         int                     `json:"added"`
	Updated       int                     `json:"updated"`
	Identical     int                     `json:"identical"`
	Kept          int                     `json:"kept"`
	Removed       int                     `json:"removed"`
	Conflicts     []restore.ConflictInfo  `json:"conflicts,omitempty"`
	Warnings      []string                `json:"warnings,omitempty"`
	Plan          []restore.RootPlan      `json:"plan"`
	Quarantine    []string                `json:"quarantine,omitempty"`
	SafetyBackup  string                  `json:"safety_backup,omitempty"`
	Journal       string                  `json:"journal,omitempty"`
	ElapsedMs     int64                   `json:"elapsed_ms"`
	Log           string                  `json:"log"`
}

// SecretFlags exposes only whether credentials are stored, never their plaintext values.
type SecretFlags struct {
	HasRemotePassword      bool `json:"has_remote_password"`
	HasRemoteKeyPassphrase bool `json:"has_remote_key_passphrase"`
	HasArchivePassphrase   bool `json:"has_archive_passphrase"`
}

// DirEntry describes one folder in the built-in directory browser.
type DirEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Tag  string `json:"tag,omitempty"`
}

// Service coordinates SessionBridge operations across CLI, TUI, and Desktop GUI.
type Service struct {
	mu             sync.RWMutex
	cfgPath        string
	cfg            config.Config
	secrets        config.Secrets
	state          config.State
	procsLister    proc.Lister
	procKiller     func(int) error
	remoteMu       sync.Mutex
	remoteCache    []remote.RemoteArchive
	remoteCacheAt  time.Time
	remoteCacheKey string
	driveMu        sync.Mutex
	driveSource    *googleauth.Source // the signed-in Google account, once used
	driveAccount   string             // the account driveSource belongs to
	driveWaiting   context.CancelFunc // ends the sign-in that waits for the browser
}

// InvalidateRemoteCache clears the cached remote archive listing.
func (s *Service) InvalidateRemoteCache() {
	s.remoteMu.Lock()
	s.remoteCache = nil
	s.remoteCacheAt = time.Time{}
	s.remoteCacheKey = ""
	s.remoteMu.Unlock()
}

func (s *Service) remoteCacheID() string {
	r := s.Config().Remote
	if r.IsDrive() {
		return "gdrive:" + r.Drive.AccountID + ":" + r.Drive.FolderID
	}
	return fmt.Sprintf("%s:%d:%s:%s", r.Host, r.Port, r.User, r.RemoteDir)
}

// SetProcHooks overrides process listing and termination (primarily for tests).
func (s *Service) SetProcHooks(lister proc.Lister, killer func(int) error) {
	s.procsLister = lister
	s.procKiller = killer
}

// New initializes a Service loading config, secrets, and state from cfgPath (or default path).
func New(cfgPath string) (*Service, error) {
	if cfgPath == "" {
		cfgPath = config.DefaultPath()
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	sec, err := config.LoadSecrets(config.SecretsPath(cfgPath))
	if err != nil {
		return nil, err
	}
	st, err := config.ReloadState(config.StatePath(cfgPath))
	if err != nil {
		return nil, err
	}
	return &Service{
		cfgPath: cfgPath,
		cfg:     cfg,
		secrets: sec,
		state:   st,
	}, nil
}

// ConfigPath returns the active config.json path.
func (s *Service) ConfigPath() string { return s.cfgPath }

// Config returns a copy of the active Config.
func (s *Service) Config() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cfg := s.cfg
	cfg.Overrides = maps.Clone(cfg.Overrides)
	cfg.Presets = maps.Clone(cfg.Presets)
	cfg.PathMap = slices.Clone(cfg.PathMap)
	return cfg
}

// SaveConfig persists updated configuration atomically.
func (s *Service) SaveConfig(c config.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := config.Save(s.cfgPath, c); err != nil {
		return err
	}
	s.cfg = c
	s.InvalidateRemoteCache()
	return nil
}

// SecretFlags returns booleans indicating which credentials are configured.
func (s *Service) SecretFlags() SecretFlags {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return SecretFlags{
		HasRemotePassword:      s.secrets.RemotePassword != "",
		HasRemoteKeyPassphrase: s.secrets.RemoteKeyPassphrase != "",
		HasArchivePassphrase:   s.secrets.ArchivePassphrase != "",
	}
}

// UpdateSecrets updates only non-empty fields (or clears if clear* is true) and writes secrets.json 0600.
func (s *Service) UpdateSecrets(remotePass, keyPass, archPass *string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sec := s.secrets
	if remotePass != nil {
		sec.RemotePassword = *remotePass
	}
	if keyPass != nil {
		sec.RemoteKeyPassphrase = *keyPass
	}
	if archPass != nil {
		sec.ArchivePassphrase = *archPass
	}
	if err := config.SaveSecrets(config.SecretsPath(s.cfgPath), sec); err != nil {
		return err
	}
	s.secrets = sec
	s.InvalidateRemoteCache()
	return nil
}

// updateState changes state.json and this process's copy of it.
func (s *Service) updateState(change func(*config.State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state, _ = config.UpdateState(config.StatePath(s.cfgPath), s.state, change)
}

// reloadState picks up what another SessionBridge process recorded, such as a deleted chat.
func (s *Service) reloadState() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, err := config.ReloadState(config.StatePath(s.cfgPath)); err == nil {
		s.state = st
	}
}

// State returns a copy of the runtime State.
func (s *Service) State() config.State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := s.state
	st.VerifiedArchives = maps.Clone(st.VerifiedArchives)
	return st
}

// OSInfo returns detected OS metadata.
func (s *Service) OSInfo() OSDetails {
	host, _ := os.Hostname()
	label := runtime.GOOS
	switch runtime.GOOS {
	case "linux":
		label = "Omarchy Linux"
		if b, err := os.ReadFile("/etc/os-release"); err == nil {
			txt := string(b)
			if strings.Contains(strings.ToLower(txt), "omarchy") {
				label = "Omarchy Arch Linux"
			} else if strings.Contains(strings.ToLower(txt), "arch") {
				label = "Arch Linux"
			}
		}
	case "windows":
		label = "Windows 11"
	}
	return OSDetails{
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Host:        host,
		PrettyLabel: label,
	}
}

func (s *Service) listProcs() ([]proc.Process, error) {
	if s.procsLister != nil {
		return s.procsLister()
	}
	return proc.List()
}

// KillAppResult summarizes a force-close operation for a target app profile.
type KillAppResult struct {
	Profile string              `json:"profile"`
	Killed  int                 `json:"killed"`
	Running map[string][]string `json:"running"`
}

func (s *Service) killProc(pid int) error {
	if s.procKiller != nil {
		return s.procKiller(pid)
	}
	return proc.Kill(pid)
}

// KillApp terminates running processes matching the named profile and returns the updated running map.
func (s *Service) KillApp(profileName string) (*KillAppResult, error) {
	p, ok := profile.Get(profileName)
	if !ok {
		return nil, fmt.Errorf("unknown profile %q", profileName)
	}
	procs, err := s.listProcs()
	if err != nil {
		return nil, err
	}
	pids := profile.BusyPIDs(p, procs)
	killed := 0
	var firstErr error
	for _, pid := range pids {
		if kerr := s.killProc(pid); kerr != nil {
			if firstErr == nil {
				firstErr = kerr
			}
			continue
		}
		killed++
	}
	if killed > 0 && s.procKiller == nil {
		time.Sleep(150 * time.Millisecond)
	}
	if firstErr != nil && killed == 0 {
		return nil, firstErr
	}
	running, _ := s.RunningApps()
	if running == nil {
		running = map[string][]string{}
	}
	return &KillAppResult{
		Profile: p.Name,
		Killed:  killed,
		Running: running,
	}, firstErr
}

// RunningApps returns profile -> running process names.
func (s *Service) RunningApps() (map[string][]string, error) {
	procs, err := s.listProcs()
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, p := range profile.All() {
		if b := profile.BusyProcs(p, procs); len(b) > 0 {
			out[p.Name] = b
		}
	}
	return out, nil
}

// Discover inspects all profiles, roots, running processes, and versions.
func (s *Service) Discover() ([]ProfileInfo, map[string][]string, error) {
	cfg := s.Config()
	procs, perr := s.listProcs()
	versions := version.Detect(procs)
	running := map[string][]string{}
	var out []ProfileInfo
	for _, p := range profile.All() {
		busy := profile.BusyProcs(p, procs)
		if len(busy) > 0 {
			running[p.Name] = busy
		}
		pi := ProfileInfo{Name: p.Name, Desc: p.Desc, Version: versions[p.Name], Running: busy}
		for _, r := range p.Roots {
			ri := RootInfo{ID: r.ID, Path: profile.Resolve(p, r, cfg.Overrides)}
			if ri.Path != "" {
				rels, _ := backup.Managed(r, ri.Path, cfg.Optional)
				var size int64
				for _, rel := range rels {
					if st, err := os.Stat(filepath.Join(ri.Path, filepath.FromSlash(rel))); err == nil {
						size += st.Size()
					}
				}
				ri.Files, ri.MB = len(rels), float64(size)/1e6
			}
			pi.Roots = append(pi.Roots, ri)
		}
		out = append(out, pi)
	}
	return out, running, perr
}

// ScanSessions lists selectable local conversations across profiles.
func (s *Service) ScanSessions(profiles []string) ([]catalog.Session, error) {
	cfg := s.Config()
	procs, _ := s.listProcs()
	return catalog.Scan(catalog.Options{Profiles: profiles, Overrides: cfg.Overrides, Procs: procs})
}

// ListLocalArchives lists archives in dest (or cfg.Dest), reading sidecars first for speed.
func (s *Service) ListLocalArchives(dest string) ([]LocalArchive, error) {
	cfg := s.Config()
	st := s.State()
	if dest == "" {
		dest = cfg.Dest
	}
	var paths []string
	for _, pat := range []string{"*" + archive.Ext, filepath.Join("pre-restore", "*"+archive.Ext), filepath.Join("*", "*"+archive.Ext)} {
		p, _ := filepath.Glob(filepath.Join(dest, pat))
		paths = append(paths, p...)
	}
	seen := map[string]bool{}
	var out []LocalArchive
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		mf, fromSidecar, err := archive.ReadSidecarOrManifest(p)
		if err != nil {
			continue
		}
		info, _ := os.Stat(p)
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		rel, _ := filepath.Rel(dest, p)
		la := LocalArchive{
			Path:        p,
			Rel:         rel,
			Name:        filepath.Base(p),
			Size:        sz,
			Sessions:    len(mf.Sessions),
			FromSidecar: fromSidecar,
			Manifest:    mf,
		}
		if vt, ok := st.VerifiedArchives[p]; ok {
			la.Verified = true
			t := vt
			la.VerifiedAt = &t
		}
		out = append(out, la)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Manifest.CreatedUTC.After(out[j].Manifest.CreatedUTC)
	})
	return out, nil
}

// AnnotateLocalArchivesWithVPS marks local archives that also have a matching
// file in the configured your server folder. Best-effort: if your server is
// unconfigured, unreachable, or slow, list is returned unchanged.
func (s *Service) AnnotateLocalArchivesWithVPS(ctx context.Context, list []LocalArchive) []LocalArchive {
	if len(list) == 0 || !s.Config().Remote.Configured() {
		return list
	}
	key := s.remoteCacheID()
	s.remoteMu.Lock()
	var rem []remote.RemoteArchive
	cached := s.remoteCacheKey == key && time.Since(s.remoteCacheAt) < 30*time.Second && s.remoteCache != nil
	if cached {
		rem = s.remoteCache
	}
	s.remoteMu.Unlock()

	if !cached {
		subCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		var err error
		rem, err = s.RemoteList(subCtx)
		if err != nil {
			return list
		}
	}
	byBase := make(map[string]string, len(rem))
	for _, r := range rem {
		base := strings.TrimSuffix(r.Name, remote.EncryptedExt)
		byBase[base] = r.Name
	}
	for i := range list {
		if rName, ok := byBase[filepath.Base(list[i].Path)]; ok {
			list[i].OnVPS = true
			list[i].RemoteName = rName
		}
	}
	return list
}

// DeleteLocalArchive removes a local backup archive (and its manifest sidecar)
// within the configured archive folder, and optionally deletes the matching copy
// on your server.
func (s *Service) DeleteLocalArchive(ctx context.Context, req DeleteArchiveRequest) (*DeleteArchiveResult, error) {
	if strings.TrimSpace(req.Path) == "" {
		return nil, errors.New("archive path is required")
	}
	cfg := s.Config()
	absPath, err := filepath.Abs(req.Path)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(absPath, archive.Ext) {
		return nil, fmt.Errorf("refusing to remove non-archive path %q", filepath.Base(absPath))
	}
	if !isInsideRoot(cfg.Dest, absPath) {
		return nil, fmt.Errorf("archive path %q is outside configured destination", absPath)
	}
	if _, err := os.Stat(absPath); err != nil {
		return nil, err
	}
	if err := os.Remove(absPath); err != nil {
		return nil, err
	}
	_ = removeGraceful(archive.SidecarPath(absPath))

	s.updateState(func(st *config.State) {
		delete(st.VerifiedArchives, req.Path)
		delete(st.VerifiedArchives, absPath)
	})

	res := &DeleteArchiveResult{
		Path:         absPath,
		LocalDeleted: true,
	}

	if req.DeleteRemote {
		base := filepath.Base(absPath)
		targetRemote := strings.TrimSpace(req.RemoteName)
		if targetRemote != "" {
			if targetRemote != base && targetRemote != base+remote.EncryptedExt {
				return res, fmt.Errorf("remote name %q does not match archive %q", targetRemote, base)
			}
		} else if rem, rerr := s.RemoteList(ctx); rerr == nil {
			for _, r := range rem {
				if r.Name == base || r.Name == base+remote.EncryptedExt {
					targetRemote = r.Name
					break
				}
			}
		}
		if targetRemote != "" {
			if derr := s.RemoteDelete(ctx, targetRemote); derr != nil {
				s.appendHistory(config.HistoryEntry{
					Kind:    "delete-archive",
					OS:      runtime.GOOS,
					Archive: absPath,
					Remote:  targetRemote,
					Status:  "error",
					Error:   derr.Error(),
				})
				return res, fmt.Errorf("local archive removed, but your server delete failed: %w", derr)
			}
			res.RemoteDeleted = true
			res.RemoteName = targetRemote
		}
	}

	s.appendHistory(config.HistoryEntry{
		Kind:    "delete-archive",
		OS:      runtime.GOOS,
		Archive: absPath,
		Remote:  res.RemoteName,
		Status:  "ok",
	})
	return res, nil
}

// VerifyArchive checks SHA-256 checksums of every file in archPath and records result in state & history.
func (s *Service) VerifyArchive(archPath string, prog progress.Func) (*archive.Manifest, error) {
	start := time.Now()
	m, err := archive.VerifyWithProgress(archPath, prog)
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		s.appendHistory(config.HistoryEntry{
			Kind:      "verify",
			OS:        runtime.GOOS,
			Archive:   archPath,
			ElapsedMs: elapsed,
			Status:    "error",
			Error:     err.Error(),
		})
		return nil, err
	}
	s.updateState(func(st *config.State) { st.VerifiedArchives[archPath] = time.Now().UTC() })

	s.appendHistory(config.HistoryEntry{
		Kind:      "verify",
		OS:        runtime.GOOS,
		SourceOS:  m.OS,
		Archive:   archPath,
		Sessions:  len(m.Sessions),
		ElapsedMs: elapsed,
		Status:    "ok",
	})
	return m, nil
}

// RunBackup performs a backup, optional auto-verify, and optional your server upload.
func (s *Service) RunBackup(ctx context.Context, req BackupRequest, prog progress.Func) (*BackupSummary, error) {
	lock, err := config.AcquireLock(filepath.Dir(s.cfgPath))
	if err != nil {
		return nil, err
	}
	defer lock.Release()

	cfg := s.Config()
	dest := req.Dest
	if dest == "" {
		dest = cfg.Dest
	}
	verify := cfg.ShouldAutoVerify()
	if req.Verify != nil {
		verify = *req.Verify
	}
	optional := cfg.Optional || req.Optional

	start := time.Now()
	var buf bytes.Buffer
	out, mf, err := backup.Run(backup.Options{
		Profiles:  req.Profiles,
		Sessions:  req.Sessions,
		Dest:      dest,
		TempDir:   cfg.TempDir,
		Label:     req.Label,
		Optional:  optional,
		Overrides: cfg.Overrides,
		Progress:  prog,
		Log:       &buf,
	})
	if err != nil {
		s.appendHistory(config.HistoryEntry{
			Kind:      "backup",
			OS:        runtime.GOOS,
			Profiles:  req.Profiles,
			ElapsedMs: time.Since(start).Milliseconds(),
			Status:    "error",
			Error:     err.Error(),
		})
		return nil, err
	}

	st, _ := os.Stat(out)
	var sizeBytes int64
	if st != nil {
		sizeBytes = st.Size()
	}
	var unpacked int64
	for _, f := range mf.Files {
		unpacked += f.Size
	}
	var redacted, skipped int
	var profs []string
	for _, pe := range mf.Profiles {
		profs = append(profs, pe.Name)
		redacted += len(pe.Redacted)
		skipped += len(pe.Skipped)
	}

	sum := &BackupSummary{
		ArchivePath:   out,
		SizeBytes:     sizeBytes,
		UnpackedBytes: unpacked,
		FilesCount:    len(mf.Files),
		SessionsCount: len(mf.Sessions),
		RedactedCount: redacted,
		SkippedCount:  skipped,
		Log:           buf.String(),
		Manifest:      mf,
	}

	if len(req.Sessions) > 0 {
		in := map[string]bool{}
		for _, se := range mf.Sessions {
			in[se.Key] = true
		}
		for _, k := range req.Sessions {
			if !in[k] {
				sum.Unreadable = append(sum.Unreadable, k)
			}
		}
	}

	if verify {
		if _, verr := archive.VerifyWithProgress(out, prog); verr != nil {
			s.appendHistory(config.HistoryEntry{
				Kind:      "backup",
				OS:        runtime.GOOS,
				Archive:   out,
				Profiles:  profs,
				Sessions:  len(mf.Sessions),
				SizeBytes: sizeBytes,
				ElapsedMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Error:     "post-backup verify failed: " + verr.Error(),
			})
			return nil, fmt.Errorf("post-backup verification failed: %w", verr)
		}
		sum.Verified = true
		s.updateState(func(st *config.State) { st.VerifiedArchives[out] = time.Now().UTC() })
	}

	if req.Upload {
		rc, rerr := s.remoteClient()
		if rerr != nil {
			return sum, rerr
		}
		rpath, uerr := rc.Upload(ctx, out, prog)
		if uerr != nil {
			s.appendHistory(config.HistoryEntry{
				Kind:      "upload",
				OS:        runtime.GOOS,
				Archive:   out,
				ElapsedMs: time.Since(start).Milliseconds(),
				Status:    "error",
				Error:     uerr.Error(),
			})
			return sum, uerr
		}
		sum.RemoteUploaded = rpath
	}

	sum.ElapsedMs = time.Since(start).Milliseconds()
	s.updateState(func(st *config.State) { st.RecentDests = config.AddRecent(st.RecentDests, dest, 10) })

	s.appendHistory(config.HistoryEntry{
		Kind:      "backup",
		OS:        runtime.GOOS,
		SourceOS:  runtime.GOOS,
		Archive:   out,
		Remote:    sum.RemoteUploaded,
		Profiles:  profs,
		Sessions:  len(mf.Sessions),
		SizeBytes: sizeBytes,
		ElapsedMs: sum.ElapsedMs,
		Status:    "ok",
	})
	return sum, nil
}

// PreflightRestore checks target readiness before planning or applying.
func (s *Service) PreflightRestore(req RestoreRequest) (*restore.PreflightReport, error) {
	cfg := s.Config()
	return restore.Preflight(restore.Options{
		Archive:   req.Archive,
		Profiles:  req.Profiles,
		Sessions:  req.Sessions,
		Targets:   req.Targets,
		PathMap:   cfg.PathMap,
		Overrides: cfg.Overrides,
		Procs:     s.procsLister,
	})
}

// PlanRestore runs a non-mutating restore dry run.
func (s *Service) PlanRestore(req RestoreRequest, prog progress.Func) (*RestoreSummary, error) {
	req.DryRun = true
	return s.runRestore(req, prog)
}

// ApplyRestore applies a restore under an advisory lock and logs history.
func (s *Service) ApplyRestore(req RestoreRequest, prog progress.Func) (*RestoreSummary, error) {
	lock, err := config.AcquireLock(filepath.Dir(s.cfgPath))
	if err != nil {
		return nil, err
	}
	defer lock.Release()
	req.DryRun = false
	return s.runRestore(req, prog)
}

func (s *Service) runRestore(req RestoreRequest, prog progress.Func) (*RestoreSummary, error) {
	cfg := s.Config()
	policy := req.Policy
	if policy == "" {
		policy = cfg.EffectiveConflict()
	}
	m, err := archive.ReadManifest(req.Archive)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	var buf bytes.Buffer
	res, err := restore.Run(restore.Options{
		Archive:         req.Archive,
		Profiles:        req.Profiles,
		Sessions:        req.Sessions,
		Targets:         req.Targets,
		PathMap:         cfg.PathMap,
		Policy:          policy,
		ConflictChoices: req.ConflictChoices,
		Yes:             !req.DryRun,
		SafetyDest:      filepath.Join(cfg.Dest, "pre-restore"),
		Overrides:       cfg.Overrides,
		Procs:           s.procsLister,
		Progress:        prog,
		Log:             &buf,
	})
	elapsed := time.Since(start).Milliseconds()
	if err != nil {
		if !req.DryRun {
			s.appendHistory(config.HistoryEntry{
				Kind:      "restore",
				OS:        runtime.GOOS,
				SourceOS:  m.OS,
				Archive:   req.Archive,
				Profiles:  req.Profiles,
				Sessions:  len(req.Sessions),
				ElapsedMs: elapsed,
				Status:    "error",
				Error:     err.Error(),
			})
		}
		return nil, err
	}

	sum := &RestoreSummary{
		Archive:      req.Archive,
		SourceOS:     m.OS,
		TargetOS:     runtime.GOOS,
		CrossOS:      m.OS != runtime.GOOS,
		DryRun:       req.DryRun,
		Policy:       policy,
		Identical:    res.Identical,
		Kept:         res.Kept,
		Warnings:     res.Warnings,
		Plan:         res.Plan,
		Quarantine:   res.Quarantine,
		SafetyBackup: res.SafetyBackup,
		Journal:      res.Journal,
		ElapsedMs:    elapsed,
		Log:          buf.String(),
	}
	var profs []string
	for _, rp := range res.Plan {
		sum.Added += len(rp.Add)
		sum.Updated += len(rp.Replace)
		sum.Removed += len(rp.Remove)
		sum.Conflicts = append(sum.Conflicts, rp.Conflicts...)
		profs = append(profs, rp.Profile)
	}

	if !req.DryRun {
		s.updateState(func(st *config.State) {
			for _, t := range req.Targets {
				st.RecentTargets = config.AddRecent(st.RecentTargets, t, 15)
			}
		})

		s.appendHistory(config.HistoryEntry{
			Kind:       "restore",
			OS:         runtime.GOOS,
			SourceOS:   m.OS,
			Archive:    req.Archive,
			Profiles:   profs,
			Sessions:   len(req.Sessions),
			Quarantine: res.Quarantine,
			Journal:    res.Journal,
			ElapsedMs:  elapsed,
			Counts: config.HistoryCounts{
				Added:     sum.Added,
				Updated:   sum.Updated,
				Identical: sum.Identical,
				Kept:      sum.Kept,
				Removed:   sum.Removed,
				Warnings:  len(sum.Warnings) + len(sum.Conflicts),
			},
			Status: "ok",
		})
	}
	return sum, nil
}

// ListJournals returns available restore journals for rollback.
func (s *Service) ListJournals() ([]restore.JournalSummary, error) {
	return restore.ListJournals(filepath.Join(s.Config().Dest, "pre-restore"))
}

// Rollback undoes a previous restore from its journal.
func (s *Service) Rollback(journalPath string, yes bool, prog progress.Func) (*restore.RollbackResult, error) {
	if yes {
		lock, err := config.AcquireLock(filepath.Dir(s.cfgPath))
		if err != nil {
			return nil, err
		}
		defer lock.Release()
	}
	if journalPath == "" {
		js, err := s.ListJournals()
		if err != nil {
			return nil, err
		}
		if len(js) == 0 {
			return nil, errors.New("no restore journals found")
		}
		journalPath = js[0].Path
	}
	start := time.Now()
	var buf bytes.Buffer
	res, err := restore.Rollback(journalPath, yes, s.procsLister, prog, &buf)
	if yes {
		status, errMsg := "ok", ""
		if err != nil {
			status, errMsg = "error", err.Error()
		}
		s.appendHistory(config.HistoryEntry{
			Kind:      "rollback",
			OS:        runtime.GOOS,
			Journal:   journalPath,
			ElapsedMs: time.Since(start).Milliseconds(),
			Status:    status,
			Error:     errMsg,
		})
	}
	return res, err
}

// CleanLeftovers removes or previews old quarantine folders and pre-restore archives.
func (s *Service) CleanLeftovers(olderThan time.Duration, yes bool) (*restore.CleanResult, error) {
	cfg := s.Config()
	res, err := restore.CleanLeftovers(cfg.Dest, cfg.Overrides, olderThan, yes)
	if err == nil && yes && res.Removed > 0 {
		s.appendHistory(config.HistoryEntry{
			Kind:      "clean",
			OS:        runtime.GOOS,
			SizeBytes: res.TotalBytes,
			Counts:    config.HistoryCounts{Removed: res.Removed},
			Status:    "ok",
		})
	}
	return res, err
}

// History returns recent entries from history.jsonl (newest first).
func (s *Service) History(limit int) ([]config.HistoryEntry, error) {
	return config.ReadHistory(config.HistoryPath(s.cfgPath), limit)
}

// ClearHistory truncates history.jsonl while preserving all backups, sessions, and rollback journals.
func (s *Service) ClearHistory() error {
	return config.ClearHistory(config.HistoryPath(s.cfgPath))
}

// RunPreset executes a named backup preset from config.json.
func (s *Service) RunPreset(ctx context.Context, name string, prog progress.Func) (*BackupSummary, error) {
	cfg := s.Config()
	p, ok := cfg.Presets[name]
	if !ok {
		return nil, fmt.Errorf("unknown preset %q", name)
	}
	if p.Direction != "" && p.Direction != "backup" {
		return nil, fmt.Errorf("preset %q is a %s preset (interactive destination mapping required for restore)", name, p.Direction)
	}
	v := p.Verify
	return s.RunBackup(ctx, BackupRequest{
		Profiles: p.Profiles,
		Dest:     p.Dest,
		Optional: p.Optional,
		Verify:   &v,
		Upload:   p.Upload,
	}, prog)
}

// remoteClient returns the configured place for backups.
func (s *Service) remoteClient() (remote.Store, error) {
	if r := s.Config().Remote; r.IsDrive() {
		return s.driveStore(r, s.archivePassphrase())
	}
	return s.sftpClient()
}

func (s *Service) remoteCacheDir() string {
	return filepath.Join(filepath.Dir(s.cfgPath), "remote-cache")
}

func (s *Service) sftpClient() (*remote.Client, error) {
	s.mu.RLock()
	cfg, sec, kp := s.cfg.Remote, s.secrets, config.KnownHostsPath(s.cfgPath)
	s.mu.RUnlock()
	return remote.NewClient(cfg, sec, kp)
}

// RemoteTest verifies your server SSH/SFTP connectivity.
func (s *Service) RemoteTest(ctx context.Context) (*remote.TestResult, error) {
	c, err := s.remoteClient()
	if err != nil {
		return nil, err
	}
	return c.TestConnection(ctx)
}

// RemoteList lists archives on the your server shared folder.
func (s *Service) RemoteList(ctx context.Context) ([]remote.RemoteArchive, error) {
	c, err := s.remoteClient()
	if err != nil {
		return nil, err
	}
	cacheDir := s.remoteCacheDir()
	rem, err := c.List(ctx, cacheDir)
	if err == nil {
		key := s.remoteCacheID()
		s.remoteMu.Lock()
		s.remoteCache = rem
		s.remoteCacheAt = time.Now()
		s.remoteCacheKey = key
		s.remoteMu.Unlock()
	}
	return rem, err
}

// RemoteUpload uploads an existing local archive to the your server.
func (s *Service) RemoteUpload(ctx context.Context, localPath string, prog progress.Func) (string, error) {
	c, err := s.remoteClient()
	if err != nil {
		return "", err
	}
	start := time.Now()
	rpath, err := c.Upload(ctx, localPath, prog)
	if err == nil {
		s.InvalidateRemoteCache()
	}
	status, errMsg := "ok", ""
	if err != nil {
		status, errMsg = "error", err.Error()
	}
	s.appendHistory(config.HistoryEntry{
		Kind:      "upload",
		OS:        runtime.GOOS,
		Archive:   localPath,
		Remote:    rpath,
		ElapsedMs: time.Since(start).Milliseconds(),
		Status:    status,
		Error:     errMsg,
	})
	return rpath, err
}

// RemoteDownload downloads, decrypts, and verifies a remote archive into local cache.
func (s *Service) RemoteDownload(ctx context.Context, remoteName string, allowPlain bool, prog progress.Func) (string, error) {
	c, err := s.remoteClient()
	if err != nil {
		return "", err
	}
	if s.Config().Remote.Encrypts() && !allowPlain && !strings.HasSuffix(remoteName, remote.EncryptedExt) {
		return "", remote.ErrPlainArchive
	}
	cacheDir := s.remoteCacheDir()
	start := time.Now()
	localPath, err := c.Download(ctx, remoteName, cacheDir, prog)
	status, errMsg := "ok", ""
	if err != nil {
		status, errMsg = "error", err.Error()
	}
	s.appendHistory(config.HistoryEntry{
		Kind:      "download",
		OS:        runtime.GOOS,
		Remote:    remoteName,
		Archive:   localPath,
		ElapsedMs: time.Since(start).Milliseconds(),
		Status:    status,
		Error:     errMsg,
	})
	return localPath, err
}

// RemoteDelete deletes an archive from the your server shared folder.
func (s *Service) RemoteDelete(ctx context.Context, remoteName string) error {
	c, err := s.remoteClient()
	if err != nil {
		return err
	}
	if err := c.Delete(ctx, remoteName); err != nil {
		return err
	}
	s.InvalidateRemoteCache()
	return nil
}

// KnownProjectFolders returns existing local project folders from sessions, pathmap, and recent targets.
func (s *Service) KnownProjectFolders() []string {
	ss, _ := s.ScanSessions(nil)
	return s.KnownProjectFoldersFrom(ss)
}

// KnownProjectFoldersFrom extracts existing local project folders from an already-scanned session slice.
func (s *Service) KnownProjectFoldersFrom(ss []catalog.Session) []string {
	cfg := s.Config()
	st := s.State()
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		if p == "" || seen[p] || !filepath.IsAbs(filepath.FromSlash(p)) {
			return
		}
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, sess := range ss {
		add(sess.ProjectPath)
	}
	for _, pair := range cfg.PathMap {
		if runtime.GOOS == "windows" {
			add(pair.Windows)
		} else {
			add(pair.Linux)
		}
	}
	for _, t := range st.RecentTargets {
		add(t)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// BrowseDir lists child directories of dir (or common roots/drives when dir == "").
func (s *Service) BrowseDir(dir string) ([]DirEntry, string, error) {
	dir = strings.TrimSpace(dir)
	if strings.HasPrefix(dir, "~") {
		home, _ := os.UserHomeDir()
		if dir == "~" {
			dir = home
		} else if strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
			dir = filepath.Join(home, dir[2:])
		}
	}
	if dir == "" {
		return s.quickRoots(), "", nil
	}
	clean := filepath.Clean(dir)
	ents, err := os.ReadDir(clean)
	if err != nil {
		return nil, clean, err
	}
	var out []DirEntry
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		out = append(out, DirEntry{
			Name: e.Name(),
			Path: filepath.Join(clean, e.Name()),
		})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, clean, nil
}

func (s *Service) quickRoots() []DirEntry {
	var out []DirEntry
	home, _ := os.UserHomeDir()
	if home != "" {
		out = append(out, DirEntry{Name: "Home", Path: home, Tag: "home"})
		for _, sub := range []string{"Documents", "Projects", "sessionbridge-backups"} {
			p := filepath.Join(home, sub)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, DirEntry{Name: sub, Path: p, Tag: "shortcut"})
			}
		}
	}
	if runtime.GOOS == "windows" {
		for _, drv := range "CDEFGHIJKLMNOPQRSTUVWXYZ" {
			p := string(drv) + `:\`
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, DirEntry{Name: string(drv) + ":", Path: p, Tag: "drive"})
			}
		}
		return out
	}
	user := os.Getenv("USER")
	for _, base := range []string{"/mnt", filepath.Join("/run/media", user)} {
		if ents, err := os.ReadDir(base); err == nil {
			for _, e := range ents {
				if e.IsDir() {
					out = append(out, DirEntry{Name: e.Name(), Path: filepath.Join(base, e.Name()), Tag: "mount"})
				}
			}
		}
	}
	out = append(out, DirEntry{Name: "/", Path: "/", Tag: "root"})
	return out
}

func (s *Service) appendHistory(e config.HistoryEntry) {
	_ = config.AppendHistory(config.HistoryPath(s.cfgPath), e)
}

// Keep unused import guard satisfied if pathmap types change.
var _ pathmap.Pair

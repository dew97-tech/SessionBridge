// Package config manages SessionBridge configuration, local secrets, runtime state,
// append-only operation history, and single-instance advisory locks.
package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sessionbridge/internal/pathmap"
)

// UI modes.
const (
	UIModeGUI = "gui"
	UIModeTUI = "tui"
)

// Conflict resolution policies.
const (
	ConflictSmart         = "smart"
	ConflictKeepNewer     = "keep-newer"
	ConflictKeepRicher    = "keep-richer"
	ConflictSkipExisting  = "skip-existing"
	ConflictPreferArchive = "prefer-archive"
)

// Preset defines a reusable named backup/restore workflow.
type Preset struct {
	Name       string   `json:"name"`
	Direction  string   `json:"direction"` // "backup" or "restore"
	Profiles   []string `json:"profiles,omitempty"`
	Dest       string   `json:"dest,omitempty"`
	Optional   bool     `json:"optional,omitempty"`
	Upload     bool     `json:"upload,omitempty"`
	Verify     bool     `json:"verify,omitempty"`
	OnConflict string   `json:"on_conflict,omitempty"`
}

// Remote protocols: where backups are stored outside this computer.
const (
	ProtocolSFTP  = "sftp"
	ProtocolDrive = "gdrive"
)

// DriveConfig says which Google account and Drive folder hold the backups. The sign-in itself is a
// secret and lives in the system keyring.
type DriveConfig struct {
	AccountID    string `json:"account_id,omitempty"`
	AccountEmail string `json:"account_email,omitempty"`
	FolderID     string `json:"folder_id,omitempty"`
	FolderName   string `json:"folder_name,omitempty"`
}

// RemoteConfig holds non-secret settings for the place that keeps backups: a server or Google Drive.
type RemoteConfig struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"` // default "HOSTTIER"
	Protocol  string `json:"protocol"` // "sftp" or "gdrive"
	Host      string `json:"host"`
	Port      int    `json:"port"` // default 22
	User      string `json:"user"`
	Auth      string `json:"auth"` // "password" or "key"
	KeyPath   string `json:"key_path,omitempty"`
	RemoteDir string `json:"remote_dir"` // e.g. "/backups/sessionbridge"
	Encrypt   bool   `json:"encrypt,omitempty"`
	KeepLast  int    `json:"keep_last,omitempty"`

	Drive DriveConfig `json:"drive,omitzero"` // used when Protocol is "gdrive"
}

// IsDrive reports whether backups go to Google Drive instead of a server.
func (r RemoteConfig) IsDrive() bool { return r.Protocol == ProtocolDrive }

// Configured reports whether a place for backups has been chosen.
func (r RemoteConfig) Configured() bool {
	if r.IsDrive() {
		return r.Drive.AccountID != "" && r.Drive.FolderID != ""
	}
	return r.Host != ""
}

// Encrypts reports whether backups are encrypted before they leave this computer. For Google Drive
// that is not a choice.
func (r RemoteConfig) Encrypts() bool { return r.Encrypt || r.IsDrive() }

// Place names where backups go, for messages and history.
func (r RemoteConfig) Place() string {
	if r.IsDrive() {
		return "Google Drive"
	}
	return r.Host
}

// Folder is the backup folder in that place, as the user knows it.
func (r RemoteConfig) Folder() string {
	if r.IsDrive() {
		return r.Drive.FolderName
	}
	return r.RemoteDir
}

// Config is the user-editable configuration stored in config.json.
type Config struct {
	UIMode     string            `json:"ui_mode,omitempty"`
	Dest       string            `json:"dest"`
	TempDir    string            `json:"temp_dir,omitempty"`
	Optional   bool              `json:"optional"`
	AutoVerify *bool             `json:"auto_verify,omitempty"`
	OnConflict string            `json:"on_conflict,omitempty"`
	Overrides  map[string]string `json:"overrides"`
	PathMap    pathmap.Map       `json:"pathmap"`
	// PathMapBase is what the last sync saw. It lives next to PathMap so the two always match.
	PathMapBase *PathMapBase      `json:"pathmap_base,omitempty"`
	Presets     map[string]Preset `json:"presets,omitempty"`
	Remote      RemoteConfig      `json:"remote,omitempty"`
}

// PathMapBase remembers both sides of the last folder-mapping sync, so the next one can tell an
// edit or a removal from a pair the other side never had.
type PathMapBase struct {
	Server string      `json:"server"` // where Remote was read; another server starts over
	Local  pathmap.Map `json:"local"`
	Remote pathmap.Map `json:"remote"`
}

// ShouldAutoVerify returns whether post-backup verification is enabled (defaults to true).
func (c Config) ShouldAutoVerify() bool {
	if c.AutoVerify == nil {
		return true
	}
	return *c.AutoVerify
}

// EffectiveUIMode returns "gui" or "tui" (default "gui").
func (c Config) EffectiveUIMode() string {
	if strings.EqualFold(c.UIMode, UIModeTUI) {
		return UIModeTUI
	}
	return UIModeGUI
}

// EffectiveConflict returns the configured conflict policy (default "smart").
func (c Config) EffectiveConflict() string {
	switch c.OnConflict {
	case ConflictSmart, ConflictKeepNewer, ConflictKeepRicher, ConflictSkipExisting, ConflictPreferArchive:
		return c.OnConflict
	default:
		return ConflictSmart
	}
}

// Secrets stores machine-local credentials in secrets.json (0600, never archived, never returned over HTTP).
type Secrets struct {
	RemotePassword      string `json:"remote_password,omitempty"`
	RemoteKeyPassphrase string `json:"remote_key_passphrase,omitempty"`
	ArchivePassphrase   string `json:"archive_passphrase,omitempty"`
	DriveRefreshToken   string `json:"drive_refresh_token,omitempty"` // only where there is no system keyring
}

// State tracks recent destinations/targets and verified archive timestamps in state.json.
type State struct {
	RecentDests      []string             `json:"recent_dests,omitempty"`
	RecentTargets    []string             `json:"recent_targets,omitempty"`
	VerifiedArchives map[string]time.Time `json:"verified_archives,omitempty"`
	// SyncConflicts are chats that changed on two computers and wait for the user to pick a copy, by session key.
	SyncConflicts map[string]SyncConflict `json:"sync_conflicts,omitempty"`
	// Deleted says when chats were deleted on this computer, so sync does not bring the same copy back.
	Deleted map[string]time.Time `json:"deleted,omitempty"`
	// DriveReported is the Google Drive problem automatic sync has already told the user about.
	DriveReported string `json:"drive_reported,omitempty"`
}

// SyncConflict remembers which server copy a sync refused to put over a longer local chat.
type SyncConflict struct {
	RemoteUpdated time.Time `json:"remote_updated"` // a newer server copy makes the record stale
	Kept          bool      `json:"kept,omitempty"` // the user chose the local copy
}

// HistoryCounts summarizes items affected by an operation.
type HistoryCounts struct {
	Added     int `json:"added,omitempty"`
	Updated   int `json:"updated,omitempty"`
	Identical int `json:"identical,omitempty"`
	Kept      int `json:"kept,omitempty"`
	Removed   int `json:"removed,omitempty"`
	Warnings  int `json:"warnings,omitempty"`
}

// HistoryEntry is one line in history.jsonl.
type HistoryEntry struct {
	ID         string        `json:"id"`
	Timestamp  time.Time     `json:"timestamp"`
	Kind       string        `json:"kind"` // backup|restore|verify|rollback|upload|download|clean
	OS         string        `json:"os"`
	SourceOS   string        `json:"source_os,omitempty"`
	Archive    string        `json:"archive,omitempty"`
	Remote     string        `json:"remote,omitempty"`
	Profiles   []string      `json:"profiles,omitempty"`
	Sessions   int           `json:"sessions,omitempty"`
	Counts     HistoryCounts `json:"counts,omitempty"`
	SizeBytes  int64         `json:"size_bytes,omitempty"`
	ElapsedMs  int64         `json:"elapsed_ms,omitempty"`
	Quarantine []string      `json:"quarantine,omitempty"`
	Journal    string        `json:"journal,omitempty"`
	Status     string        `json:"status"` // ok|error
	Error      string        `json:"error,omitempty"`
}

// Dir returns the default configuration directory for SessionBridge.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		home, _ := os.UserHomeDir()
		d = filepath.Join(home, ".config")
	}
	return filepath.Join(d, "sessionbridge")
}

// DefaultPath returns the path to config.json.
func DefaultPath() string { return filepath.Join(Dir(), "config.json") }

// SecretsPath returns secrets.json next to cfgPath.
func SecretsPath(cfgPath string) string { return filepath.Join(filepath.Dir(cfgPath), "secrets.json") }

// StatePath returns state.json next to cfgPath.
func StatePath(cfgPath string) string { return filepath.Join(filepath.Dir(cfgPath), "state.json") }

// HistoryPath returns history.jsonl next to cfgPath.
func HistoryPath(cfgPath string) string { return filepath.Join(filepath.Dir(cfgPath), "history.jsonl") }

// KnownHostsPath returns known_hosts next to cfgPath.
func KnownHostsPath(cfgPath string) string {
	return filepath.Join(filepath.Dir(cfgPath), "known_hosts")
}

// DefaultConfig returns a Config initialized with sensible defaults.
func DefaultConfig() Config {
	home, _ := os.UserHomeDir()
	av := true
	return Config{
		UIMode:     UIModeGUI,
		Dest:       filepath.Join(home, "sessionbridge-backups"),
		AutoVerify: &av,
		OnConflict: ConflictSmart,
		Overrides:  map[string]string{},
		Presets:    map[string]Preset{},
		Remote: RemoteConfig{
			Provider:  "HOSTTIER",
			Protocol:  "sftp",
			Port:      22,
			Auth:      "password",
			RemoteDir: "/backups/sessionbridge",
		},
	}
}

func (c *Config) normalize() {
	if c.Dest == "" {
		home, _ := os.UserHomeDir()
		c.Dest = filepath.Join(home, "sessionbridge-backups")
	}
	if c.Overrides == nil {
		c.Overrides = map[string]string{}
	}
	if c.Presets == nil {
		c.Presets = map[string]Preset{}
	}
	if c.Remote.Provider == "" {
		c.Remote.Provider = "HOSTTIER"
	}
	if c.Remote.Protocol == "" {
		c.Remote.Protocol = ProtocolSFTP
	}
	if c.Remote.Port <= 0 {
		c.Remote.Port = 22
	}
	if c.Remote.Auth == "" {
		c.Remote.Auth = "password"
	}
	if c.Remote.RemoteDir == "" {
		c.Remote.RemoteDir = "/backups/sessionbridge"
	}
	if c.OnConflict == "" {
		c.OnConflict = ConflictSmart
	}
	if c.UIMode == "" {
		c.UIMode = UIModeGUI
	}
}

// Load reads config.json, returning defaults if missing.
func Load(path string) (Config, error) {
	c := DefaultConfig()
	if path == "" {
		return c, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	c.normalize()
	return c, nil
}

// Save writes config.json atomically.
func Save(path string, c Config) error {
	c.normalize()
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(b, '\n'), 0o600)
}

// LoadSecrets reads secrets.json, returning empty Secrets if missing.
func LoadSecrets(path string) (Secrets, error) {
	var s Secrets
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// SaveSecrets writes secrets.json atomically with 0600 permissions.
func SaveSecrets(path string, s Secrets) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(b, '\n'), 0o600)
}

// LoadState reads state.json, returning initialized State if missing.
func LoadState(path string) (State, error) {
	s := State{VerifiedArchives: map[string]time.Time{}}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", path, err)
	}
	if s.VerifiedArchives == nil {
		s.VerifiedArchives = map[string]time.Time{}
	}
	return s, nil
}

// SaveState writes state.json atomically.
func SaveState(path string, s State) error {
	if s.VerifiedArchives == nil {
		s.VerifiedArchives = map[string]time.Time{}
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(b, '\n'), 0o600)
}

// UpdateState applies change to state.json as it is now, not as this process last read it, so the
// desktop app, the terminal and auto-sync do not erase each other's records. cur is used only when
// the file cannot be read.
func UpdateState(path string, cur State, change func(*State)) (State, error) {
	if path == "" {
		change(&cur)
		return cur, nil
	}
	defer lockState(path)()
	st, err := LoadState(path)
	if err != nil {
		st = cur
	}
	change(&st)
	return st, SaveState(path, st)
}

// ReloadState reads state.json without crossing another process's update.
func ReloadState(path string) (State, error) {
	defer lockState(path)()
	return LoadState(path)
}

// lockState waits briefly for other SessionBridge processes and returns the unlock. The operating
// system holds the lock, so it ends with the process. An update takes milliseconds, so rather than
// fail the caller it goes on without the lock when that does not work out.
func lockState(path string) func() {
	if path == "" {
		return func() {}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return func() {}
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(path), "state.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	for end := time.Now().Add(3 * time.Second); !tryLockFile(f) && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	return func() { _ = f.Close() } // closing releases it; the file stays
}

// AddRecent pushes p to the front of a capped list (max 10) without duplicates.
func AddRecent(list []string, p string, max int) []string {
	p = strings.TrimSpace(p)
	if p == "" {
		return list
	}
	if max <= 0 {
		max = 10
	}
	out := []string{p}
	for _, existing := range list {
		if existing != p {
			out = append(out, existing)
			if len(out) >= max {
				break
			}
		}
	}
	return out
}

// AppendHistory appends a HistoryEntry to history.jsonl.
func AppendHistory(path string, e HistoryEntry) error {
	if path == "" {
		return nil
	}
	if e.ID == "" {
		e.ID = newID()
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// ReadHistory reads history.jsonl newest-first (capped at limit if > 0).
func ReadHistory(path string, limit int) ([]HistoryEntry, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []HistoryEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e HistoryEntry
		if json.Unmarshal([]byte(line), &e) == nil {
			entries = append(entries, e)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	// Reverse to newest-first.
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

// ClearHistory truncates history.jsonl so the operation log is cleared without
// touching backups, sessions, or rollback journals.
func ClearHistory(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Lock represents an acquired advisory lockfile.
type Lock struct {
	path string
}

// AcquireLock creates an exclusive advisory lockfile in dir to prevent concurrent mutating runs.
func AcquireLock(dir string) (*Lock, error) {
	if dir == "" {
		dir = Dir()
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "sessionbridge.lock")
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%d\n%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
			_ = f.Close()
			return &Lock{path: p}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if !isLockAlive(p) {
			_ = os.Remove(p)
			continue
		}
		return nil, fmt.Errorf("another sessionbridge operation is already running (lock: %s)", p)
	}
	return nil, fmt.Errorf("could not acquire lock %s", p)
}

// Release removes the lockfile.
func (l *Lock) Release() {
	if l != nil && l.path != "" {
		_ = os.Remove(l.path)
	}
}

func isLockAlive(p string) bool {
	st, err := os.Stat(p)
	if err != nil {
		return false
	}
	if time.Since(st.ModTime()) > 6*time.Hour {
		return false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return true
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) == 0 {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || pid <= 0 {
		return false
	}
	if pid == os.Getpid() {
		return true
	}
	return pidRunning(pid)
}

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}

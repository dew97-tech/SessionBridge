package restore

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/sqlitesnap"
)

// PreflightCheck is one validation item in a pre-flight report.
type PreflightCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // "ok", "warn", "block"
	Detail string `json:"detail"`
	Hint   string `json:"hint,omitempty"`
}

// RunningProcInfo describes a running app blocking restore.
type RunningProcInfo struct {
	Profile string   `json:"profile"`
	Procs   []string `json:"procs"`
	Hint    string   `json:"hint"`
}

// TargetDirInfo summarizes disk space & writability for one target root.
type TargetDirInfo struct {
	Profile   string `json:"profile"`
	RootID    string `json:"root_id"`
	Dir       string `json:"dir"`
	Writable  bool   `json:"writable"`
	FreeBytes uint64 `json:"free_bytes"`
	NeedBytes uint64 `json:"need_bytes"`
}

// PreflightReport summarizes environment readiness before executing a restore.
type PreflightReport struct {
	ArchiveHost    string            `json:"archive_host"`
	ArchiveOS      string            `json:"archive_os"`
	HostOS         string            `json:"host_os"`
	CrossOS        bool              `json:"cross_os"`
	DirectionLabel string            `json:"direction_label"`
	Checks         []PreflightCheck  `json:"checks"`
	RunningProcs   []RunningProcInfo `json:"running_procs,omitempty"`
	TargetDirs     []TargetDirInfo   `json:"target_dirs,omitempty"`
	SchemaWarnings []string          `json:"schema_warnings,omitempty"`
	PBWarnings     []string          `json:"pb_warnings,omitempty"`
	CanProceed     bool              `json:"can_proceed"`
}

// Preflight inspects running processes, target directory writability, disk space,
// SQLite schema compatibility, and cross-OS .pb caveats without modifying anything.
func Preflight(o Options) (*PreflightReport, error) {
	if o.Procs == nil {
		o.Procs = proc.List
	}
	m, err := archive.ReadManifest(o.Archive)
	if err != nil {
		return nil, err
	}
	sessionMode := len(o.Sessions) > 0 || m.Partial
	cross := m.OS != hostOS
	dirLabel := fmt.Sprintf("Same OS (%s)", prettyOS(hostOS))
	if cross {
		dirLabel = fmt.Sprintf("%s → %s", prettyOS(m.OS), prettyOS(hostOS))
	}
	rep := &PreflightReport{
		ArchiveHost:    m.Host,
		ArchiveOS:      m.OS,
		HostOS:         hostOS,
		CrossOS:        cross,
		DirectionLabel: dirLabel,
		CanProceed:     true,
	}

	if cross && !sessionMode {
		rep.CanProceed = false
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Restore Mode",
			Status: "block",
			Detail: fmt.Sprintf("Archive is from %s; whole-profile restore is same-OS only.", m.OS),
			Hint:   "Select individual sessions to migrate across OSes.",
		})
	} else {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "OS Direction",
			Status: "ok",
			Detail: dirLabel,
		})
	}

	var entries []archive.ProfileEntry
	var chosen []archive.SessionEntry
	if sessionMode {
		chosen, err = selectSessions(m, o.Sessions)
		if err != nil {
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
	} else {
		entries, err = selectEntries(m, o.Profiles)
		if err != nil {
			return nil, err
		}
	}

	// Process check.
	procs, perr := o.Procs()
	if perr != nil {
		rep.CanProceed = false
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Running Apps",
			Status: "block",
			Detail: fmt.Sprintf("Cannot inspect running processes: %v", perr),
			Hint:   "Run SessionBridge from a standard user terminal.",
		})
	} else {
		for _, pe := range entries {
			p, _ := profile.Get(pe.Name)
			if b := profile.BusyProcs(p, procs); len(b) > 0 {
				hint := fmt.Sprintf("Quit %s completely (check tray icon).", pe.Name)
				if strings.HasPrefix(pe.Name, "antigravity") {
					if hostOS == "windows" {
						hint = "Quit Antigravity and end any leftover sidecar_sdk process in Task Manager."
					} else {
						hint = "Quit Antigravity and run `pkill sidecar_sdk` if a background worker remains."
					}
				}
				rep.RunningProcs = append(rep.RunningProcs, RunningProcInfo{Profile: pe.Name, Procs: b, Hint: hint})
			}
		}
		if len(rep.RunningProcs) > 0 {
			rep.CanProceed = false
			rep.Checks = append(rep.Checks, PreflightCheck{
				Name:   "Running Apps",
				Status: "block",
				Detail: fmt.Sprintf("%d app(s) still running", len(rep.RunningProcs)),
				Hint:   rep.RunningProcs[0].Hint,
			})
		} else {
			rep.Checks = append(rep.Checks, PreflightCheck{
				Name:   "Running Apps",
				Status: "ok",
				Detail: "All target apps are closed",
			})
		}
	}

	// Target directories, disk space, and schema drift.
	var totalBytes int64
	byPath := map[string]archive.FileEntry{}
	for _, f := range m.Files {
		byPath[f.Path] = f
		totalBytes += f.Size
	}
	needBytes := uint64(totalBytes * 2)
	if needBytes < 16*1024*1024 {
		needBytes = 16 * 1024 * 1024
	}
	seenRoot := map[string]bool{}
	for _, pe := range entries {
		for _, re := range pe.Roots {
			key := pe.Name + "/" + re.ID
			if seenRoot[key] {
				continue
			}
			seenRoot[key] = true
			p, r, rerr := rootFor(pe.Name, re.ID)
			if rerr != nil {
				continue
			}
			dir := profile.Resolve(p, r, o.Overrides)
			if dir == "" {
				var ferr error
				dir, ferr = fallbackDir(re.Path, cross)
				if ferr != nil {
					rep.CanProceed = false
					rep.Checks = append(rep.Checks, PreflightCheck{
						Name:   "Target Folder (" + pe.Name + ")",
						Status: "block",
						Detail: ferr.Error(),
						Hint:   "Open the app once on this machine or configure a root override.",
					})
					continue
				}
			}
			writable := checkDirWritable(existingAncestor(dir))
			free, _ := freeBytes(dir)
			rep.TargetDirs = append(rep.TargetDirs, TargetDirInfo{
				Profile:   pe.Name,
				RootID:    re.ID,
				Dir:       dir,
				Writable:  writable,
				FreeBytes: free,
				NeedBytes: needBytes,
			})
			if !writable {
				rep.CanProceed = false
				rep.Checks = append(rep.Checks, PreflightCheck{
					Name:   "Permissions (" + pe.Name + ")",
					Status: "block",
					Detail: fmt.Sprintf("Target folder %s is not writable.", dir),
					Hint:   "Check folder permissions or mount flags.",
				})
			}
			if free > 0 && free < needBytes {
				rep.CanProceed = false
				rep.Checks = append(rep.Checks, PreflightCheck{
					Name:   "Disk Space (" + pe.Name + ")",
					Status: "block",
					Detail: fmt.Sprintf("Only %d MB free at %s (need ~%d MB for staging + quarantine).", free>>20, dir, needBytes>>20),
					Hint:   "Free up disk space or clean old .sessionbridge-prerestore-* folders.",
				})
			}

			// SQLite SchemaFP drift check on conversation_summaries.db / state.vscdb.
			for _, dbName := range []string{"conversation_summaries.db", "state.vscdb"} {
				liveDB := filepath.Join(dir, dbName)
				if fe, ok := byPath[pe.Name+"/"+re.ID+"/"+dbName]; ok && fe.SQLite != nil && sqlitesnap.IsSQLite(liveDB) {
					if info, err := sqlitesnap.Inspect(liveDB); err == nil && info.SchemaFP != "" && fe.SQLite.SchemaFP != "" && info.SchemaFP != fe.SQLite.SchemaFP {
						rep.SchemaWarnings = append(rep.SchemaWarnings, fmt.Sprintf("%s/%s: live schema (%s) differs from archive (%s)", pe.Name, dbName, info.SchemaFP, fe.SQLite.SchemaFP))
					}
				}
			}
		}
	}

	if cross {
		for _, s := range chosen {
			if s.Format == "pb" {
				rep.PBWarnings = append(rep.PBWarnings, fmt.Sprintf("%s (%s): legacy .pb conversation may not open cross-OS", s.Title, s.ID))
			}
		}
	}
	if len(rep.SchemaWarnings) > 0 {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "SQLite Schema",
			Status: "warn",
			Detail: strings.Join(rep.SchemaWarnings, "; "),
			Hint:   "Upsert only writes columns present in the live database; verify after launch.",
		})
	}
	if len(rep.PBWarnings) > 0 {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Legacy .pb Format",
			Status: "warn",
			Detail: fmt.Sprintf("%d legacy .pb Antigravity session(s) selected for cross-OS restore", len(rep.PBWarnings)),
			Hint:   "Newer .db sessions are confirmed portable; .pb files are machine-encrypted in some versions.",
		})
	}
	if len(rep.TargetDirs) > 0 && rep.CanProceed {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Storage & Permissions",
			Status: "ok",
			Detail: fmt.Sprintf("%d target root(s) writable with sufficient free space", len(rep.TargetDirs)),
		})
	}
	return rep, nil
}

func checkDirWritable(dir string) bool {
	if dir == "" {
		return false
	}
	f, err := os.CreateTemp(dir, ".sb-check-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func prettyOS(osName string) string {
	switch osName {
	case "windows":
		return "Windows 11"
	case "linux":
		return "Omarchy Linux"
	default:
		return osName
	}
}

// detectClaudeDesktopSubdir finds the existing <org>/<user> directory under
// <claude-desktop data>/claude-code-sessions/ if unique, so cross-OS Code-tab JSONs
// land in the current machine's active org/user directory.
func detectClaudeDesktopSubdir(dataDir string) (string, bool) {
	base := filepath.Join(dataDir, "claude-code-sessions")
	var found []string
	orgs, err := os.ReadDir(base)
	if err != nil {
		return "", false
	}
	for _, org := range orgs {
		if !org.IsDir() {
			continue
		}
		users, err := os.ReadDir(filepath.Join(base, org.Name()))
		if err != nil {
			continue
		}
		for _, usr := range users {
			if usr.IsDir() {
				found = append(found, org.Name()+"/"+usr.Name())
			}
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return "", false
}

// remapClaudeDesktopRel rewrites "claude-code-sessions/<oldOrg>/<oldUser>/local_..." to the
// target machine's unique <org>/<user> subdir when available.
func remapClaudeDesktopRel(rel, targetOrgUser string) string {
	if targetOrgUser == "" || !strings.HasPrefix(rel, "claude-code-sessions/") {
		return rel
	}
	rest := strings.TrimPrefix(rel, "claude-code-sessions/")
	parts := strings.SplitN(rest, "/", 3)
	if len(parts) != 3 {
		return rel
	}
	return "claude-code-sessions/" + targetOrgUser + "/" + parts[2]
}

// unused guard for io/fs import if needed later
var _ = fs.SkipDir

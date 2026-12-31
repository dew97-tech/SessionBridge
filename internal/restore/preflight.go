package restore

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
	dirLabel := fmt.Sprintf("Same system, %s", prettyOS(hostOS))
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
			Name:   "Whole apps",
			Status: "block",
			Detail: fmt.Sprintf("This backup is from %s. Whole apps can only be restored on the same system.", prettyOS(m.OS)),
			Hint:   "Pick single chats instead.",
		})
	} else {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "System",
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
			Name:   "Open apps",
			Status: "block",
			Detail: fmt.Sprintf("Could not check which apps are open: %v", perr),
			Hint:   "Start SessionBridge as your normal user.",
		})
	} else {
		for _, pe := range entries {
			p, _ := profile.Get(pe.Name)
			if b := profile.BusyProcs(p, procs); len(b) > 0 {
				hint := fmt.Sprintf("Quit %s completely, including its tray icon.", p.Label())
				if strings.HasPrefix(pe.Name, "antigravity") {
					if hostOS == "windows" {
						hint = "Quit Antigravity. If it still shows as open, end sidecar_sdk in Task Manager."
					} else {
						hint = "Quit Antigravity. If it still shows as open, run: pkill sidecar_sdk"
					}
				}
				rep.RunningProcs = append(rep.RunningProcs, RunningProcInfo{Profile: pe.Name, Procs: b, Hint: hint})
			}
		}
		if len(rep.RunningProcs) > 0 {
			rep.CanProceed = false
			rep.Checks = append(rep.Checks, PreflightCheck{
				Name:   "Open apps",
				Status: "block",
				Detail: count(len(rep.RunningProcs), "app is", "apps are") + " still open",
				Hint:   rep.RunningProcs[0].Hint,
			})
		} else {
			rep.Checks = append(rep.Checks, PreflightCheck{
				Name:   "Open apps",
				Status: "ok",
				Detail: "All closed",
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
				if ferr != nil && sessionMode && !slices.ContainsFunc(chosen, func(s archive.SessionEntry) bool { return s.Profile == pe.Name }) {
					rep.Checks = append(rep.Checks, PreflightCheck{
						Name:   p.Label() + " folder",
						Status: "warn",
						Detail: fmt.Sprintf("%s was not found on this computer. The chats are restored without their %s entry.", p.Label(), p.Label()),
					})
					continue
				}
				if ferr != nil {
					rep.CanProceed = false
					rep.Checks = append(rep.Checks, PreflightCheck{
						Name:   p.Label() + " folder",
						Status: "block",
						Detail: ferr.Error(),
						Hint:   "Open the app once on this computer, or set its folder in Settings.",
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
					Name:   p.Label() + " folder",
					Status: "block",
					Detail: fmt.Sprintf("SessionBridge may not write to %s.", dir),
					Hint:   "Check who owns the folder, and that the drive is not read-only.",
				})
			}
			if free > 0 && free < needBytes {
				rep.CanProceed = false
				rep.Checks = append(rep.Checks, PreflightCheck{
					Name:   "Free space",
					Status: "block",
					Detail: fmt.Sprintf("Only %d MB free in %s. This restore needs about %d MB.", free>>20, dir, needBytes>>20),
					Hint:   "Free up space, or clear old undo files in History.",
				})
			}

			// SQLite SchemaFP drift check on conversation_summaries.db / state.vscdb.
			for _, dbName := range []string{"conversation_summaries.db", "state.vscdb"} {
				liveDB := filepath.Join(dir, dbName)
				if fe, ok := byPath[pe.Name+"/"+re.ID+"/"+dbName]; ok && fe.SQLite != nil && sqlitesnap.IsSQLite(liveDB) {
					if info, err := sqlitesnap.Inspect(liveDB); err == nil && info.SchemaFP != "" && fe.SQLite.SchemaFP != "" && info.SchemaFP != fe.SQLite.SchemaFP {
						rep.SchemaWarnings = append(rep.SchemaWarnings, fmt.Sprintf("%s has changed how it stores its list of chats (%s) since this backup", p.Label(), dbName))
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
			Name:   "App version",
			Status: "warn",
			Detail: strings.Join(rep.SchemaWarnings, "; "),
			Hint:   "Only details the app still uses are restored. Open the app afterwards and check that the chat is listed.",
		})
	}
	if len(rep.PBWarnings) > 0 {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Older chats",
			Status: "warn",
			Detail: count(len(rep.PBWarnings), "older Antigravity chat", "older Antigravity chats") + " may not open on a different system",
			Hint:   "Some versions of Antigravity lock these chats to one computer. Restoring them does no harm.",
		})
	}
	if len(rep.TargetDirs) > 0 && rep.CanProceed {
		rep.Checks = append(rep.Checks, PreflightCheck{
			Name:   "Space and access",
			Status: "ok",
			Detail: "Enough free space, and the folders can be written to",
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

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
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

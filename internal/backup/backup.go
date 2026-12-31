// Package backup collects each profile's selected files into a staged tree (SQLite via
// consistent snapshots, JSON configs redacted) and packs it into an archive.
package backup

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/match"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/redact"
	"sessionbridge/internal/sqlitesnap"
	"sessionbridge/internal/version"
)

// ToolVersion is stamped into manifests.
const ToolVersion = "0.1.0-phase1"

var secretRe = regexp.MustCompile(profile.SecretKeyRegex)

// ErrUnreadable means none of the selected chats could be read.
var ErrUnreadable = errors.New("none of the selected chats could be read, so nothing was backed up")

const envSkipReason = "environment file: may hold passwords or keys"

// Options control a backup run.
type Options struct {
	Profiles  []string          // empty: every profile whose data is found
	Dest      string            // directory for the archive
	TempDir   string            // optional override for backup staging directory
	Label     string            // optional filename prefix, e.g. "pre-restore"
	Optional  bool              // include Optional patterns (LevelDB caches, recordings, ...)
	Sessions  []string          // session keys ("<profile>:<id>"): back up only these (partial archive)
	Overrides map[string]string // "<profile>.<root>" -> path
	Procs     proc.Lister
	Versions  func([]proc.Process) map[string]string
	Now       func() time.Time
	Progress  progress.Func
	Log       io.Writer
}

func (o *Options) defaults() {
	if o.Procs == nil {
		o.Procs = proc.List
	}
	if o.Versions == nil {
		o.Versions = version.Detect
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Log == nil {
		o.Log = io.Discard
	}
}

// Select returns the requested profiles (all when names is empty).
func Select(names []string) ([]profile.Profile, error) {
	if len(names) == 0 {
		return profile.All(), nil
	}
	var out []profile.Profile
	for _, n := range names {
		p, ok := profile.Get(n)
		if !ok {
			return nil, fmt.Errorf("unknown profile %q", n)
		}
		out = append(out, p)
	}
	return out, nil
}

// CheckDestWritable ensures dir exists and is writable before staging starts.
func CheckDestWritable(dir string) error {
	if dir == "" {
		return errors.New("backup destination directory is empty")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return wrapDestError(dir, err)
	}
	f, err := os.CreateTemp(dir, ".sessionbridge-writecheck-*")
	if err != nil {
		return wrapDestError(dir, err)
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return nil
}

func wrapDestError(dir string, err error) error {
	msg := strings.ToLower(err.Error())
	if runtime.GOOS == "linux" && (strings.Contains(msg, "read-only file system") || errors.Is(err, os.ErrPermission)) {
		return fmt.Errorf("backup destination %s is not writable (%w); if this is a shared Windows NTFS drive, disable Windows Fast Startup or choose a Linux folder", dir, err)
	}
	return fmt.Errorf("backup destination %s is not writable: %w", dir, err)
}

// Run performs a backup and returns the archive path and its manifest.
func Run(o Options) (string, *archive.Manifest, error) {
	o.defaults()
	profiles, err := Select(o.Profiles)
	if err != nil {
		return "", nil, err
	}
	if err := CheckDestWritable(o.Dest); err != nil {
		return "", nil, err
	}
	progress.Emit(o.Progress, progress.Event{Stage: "Scanning", Label: "Inspecting running apps and profiles"})
	procs, perr := o.Procs()
	if perr != nil {
		fmt.Fprintf(o.Log, "warning: cannot list processes (%v); treating apps as running\n", perr)
	}
	versions := o.Versions(procs)

	stageParent := o.TempDir
	if stageParent == "" {
		stageParent = o.Dest
	}
	if stageParent != "" {
		if err := os.MkdirAll(stageParent, 0o700); err != nil {
			return "", nil, err
		}
	}
	stage, err := os.MkdirTemp(stageParent, ".sessionbridge-stage-")
	if err != nil {
		return "", nil, err
	}
	defer os.RemoveAll(stage)

	now := o.Now().UTC().Truncate(time.Second)
	host, _ := os.Hostname()
	m := &archive.Manifest{Format: archive.Format, ToolVersion: ToolVersion, CreatedUTC: now, Host: host, OS: runtime.GOOS, Arch: runtime.GOARCH}

	if len(o.Sessions) > 0 {
		if err := collectSessions(o, procs, perr != nil, versions, stage, m); err != nil {
			return "", nil, err
		}
		profiles = nil // session mode replaces the whole-profile walk
	}
	for pi, p := range profiles {
		pe := archive.ProfileEntry{Name: p.Name, AppVersion: versions[p.Name], Optional: o.Optional, Counts: map[string]int{}}
		pe.RunningProcs = profile.BusyProcs(p, procs)
		pe.AppRunning = len(pe.RunningProcs) > 0 || perr != nil
		before := len(m.Files)
		progress.Emit(o.Progress, progress.Event{Stage: "Snapshotting", Index: pi + 1, Total: len(profiles), Label: p.Name})
		for _, r := range p.Roots {
			dir := profile.Resolve(p, r, o.Overrides)
			if dir == "" {
				continue
			}
			pe.Roots = append(pe.Roots, archive.RootEntry{ID: r.ID, Path: dir})
			files, skipped, err := collectRoot(p, r, dir, stage, o.Optional, pe.AppRunning, &pe, o.Progress)
			if err != nil {
				return "", nil, fmt.Errorf("%s/%s: %w", p.Name, r.ID, err)
			}
			m.Files = append(m.Files, files...)
			pe.Skipped = append(pe.Skipped, skipped...)
		}
		if len(pe.Roots) == 0 {
			fmt.Fprintf(o.Log, "%-16s not found on this machine, skipped\n", p.Name)
			continue
		}
		countFiles(p, m.Files[before:], pe.Counts)
		m.Profiles = append(m.Profiles, pe)
		state := "closed"
		if pe.AppRunning {
			state = "RUNNING (SQLite via online snapshot; LevelDB skipped)"
		}
		fmt.Fprintf(o.Log, "%-16s %4d files  app %s  %v\n", p.Name, len(m.Files)-before, state, pe.Counts)
		for _, s := range pe.Skipped {
			fmt.Fprintf(o.Log, "  skipped %s: %s\n", s.Path, s.Reason)
		}
	}
	if len(m.Files) == 0 && len(o.Sessions) > 0 {
		for _, pe := range m.Profiles {
			for _, s := range pe.Skipped {
				return "", nil, fmt.Errorf("%w: %s: %s", ErrUnreadable, s.Path, s.Reason)
			}
		}
		return "", nil, ErrUnreadable
	}
	if len(m.Files) == 0 {
		return "", nil, errors.New("nothing to back up: no profile data found")
	}
	if !m.Partial {
		indexSessions(o, procs, m)
	}
	m.Note = strings.TrimSpace(o.Label)
	var out string
	for out == "" || exists(out) {
		out = filepath.Join(o.Dest, archiveName(now.Local(), host, runtime.GOOS, newID(), m)+archive.Ext)
	}
	if err := archive.WriteWithProgress(out, stage, m, o.Progress); err != nil {
		return "", nil, err
	}
	return out, m, nil
}

func entryFor(s catalog.Session) archive.SessionEntry {
	return archive.SessionEntry{Key: s.Key, Profile: s.Profile, ID: s.ID, Title: s.Title, Project: s.Project, ProjectPath: s.ProjectPath,
		Format: s.Format, Updated: s.Updated.UTC(), Size: s.Size, SummaryRow: s.SummaryRow}
}

func rootByID(p profile.Profile, id string) (profile.Root, bool) {
	for _, r := range p.Roots {
		if r.ID == id {
			return r, true
		}
	}
	return profile.Root{}, false
}

// collectSessions stages only the files of the selected sessions (Manifest.Partial). A chat whose
// conversation file cannot be read is left out, so nothing takes it for backed up.
func collectSessions(o Options, procs []proc.Process, procsUnknown bool, versions map[string]string, stage string, m *archive.Manifest) error {
	all, err := catalog.Scan(catalog.Options{Overrides: o.Overrides, Procs: procs})
	if err != nil {
		return err
	}
	byKey := map[string]catalog.Session{}
	for _, s := range all {
		byKey[s.Key] = s
	}
	m.Partial = true
	entries := map[string]*archive.ProfileEntry{}
	var order []string
	entry := func(name string) *archive.ProfileEntry {
		if pe, ok := entries[name]; ok {
			return pe
		}
		p, _ := profile.Get(name)
		pe := &archive.ProfileEntry{Name: name, AppVersion: versions[name], Counts: map[string]int{"sessions": 0}}
		pe.RunningProcs = profile.BusyProcs(p, procs)
		pe.AppRunning = len(pe.RunningProcs) > 0 || procsUnknown
		for _, r := range p.Roots {
			if dir := profile.Resolve(p, r, o.Overrides); dir != "" {
				pe.Roots = append(pe.Roots, archive.RootEntry{ID: r.ID, Path: dir})
			}
		}
		entries[name] = pe
		order = append(order, name)
		return pe
	}
	seen := map[string]bool{}
	for si, key := range o.Sessions {
		s, ok := byKey[key]
		if !ok {
			return fmt.Errorf("unknown session %q (see `sessionbridge sessions`)", key)
		}
		progress.Emit(o.Progress, progress.Event{Stage: "Snapshotting", Index: si + 1, Total: len(o.Sessions), Label: s.Title})
		se := entryFor(s)
		own := entry(s.Profile)
		var staged []archive.FileEntry
		lost := false
		for _, f := range s.Files {
			p, _ := profile.Get(f.Profile)
			r, ok := rootByID(p, f.Root)
			if !ok {
				continue
			}
			pe := entry(f.Profile)
			ap := f.ArchivePath()
			if err := archive.SafeRel(ap); err != nil {
				pe.Skipped = append(pe.Skipped, archive.Skipped{Path: f.Root + "/" + f.Rel, Reason: err.Error()})
				lost = lost || f.Abs == s.PrimaryPath
				continue
			}
			if profile.IsEnvFile(f.Rel) {
				pe.Skipped = append(pe.Skipped, archive.Skipped{Path: f.Root + "/" + f.Rel, Reason: envSkipReason})
				continue
			}
			if !seen[ap] {
				fe, err := stageFile(f.Abs, filepath.Join(stage, filepath.FromSlash(ap)), f.Rel, r, pe.AppRunning, pe)
				if err != nil {
					pe.Skipped = append(pe.Skipped, archive.Skipped{Path: f.Root + "/" + f.Rel, Reason: err.Error()})
					lost = lost || f.Abs == s.PrimaryPath
					continue
				}
				fe.Path = ap
				staged = append(staged, fe)
				seen[ap] = true
			}
			se.Files = append(se.Files, ap)
		}
		if lost || len(se.Files) == 0 {
			for _, fe := range staged {
				delete(seen, fe.Path)
			}
			fmt.Fprintf(o.Log, "WARN %q could not be read and is not in this backup\n", s.Title)
			continue
		}
		own.Counts["sessions"]++
		m.Files = append(m.Files, staged...)
		m.Sessions = append(m.Sessions, se)
	}
	for _, name := range order {
		pe := entries[name]
		m.Profiles = append(m.Profiles, *pe)
		state := "closed"
		if pe.AppRunning {
			state = "RUNNING (SQLite via online snapshot)"
		}
		fmt.Fprintf(o.Log, "%-16s %d sessions  app %s\n", name, pe.Counts["sessions"], state)
		for _, s := range pe.Skipped {
			fmt.Fprintf(o.Log, "  skipped %s: %s\n", s.Path, s.Reason)
		}
	}
	return nil
}

// indexSessions records, for a full backup, every session whose files are all in the archive,
// so sessions can later be restored one by one.
func indexSessions(o Options, procs []proc.Process, m *archive.Manifest) {
	var names []string
	for _, pe := range m.Profiles {
		names = append(names, pe.Name)
	}
	all, err := catalog.Scan(catalog.Options{Profiles: names, Overrides: o.Overrides, Procs: procs})
	if err != nil {
		fmt.Fprintf(o.Log, "warning: session index not written: %v\n", err)
		return
	}
	have := map[string]bool{}
	for _, f := range m.Files {
		have[f.Path] = true
	}
	for _, s := range all {
		se := entryFor(s)
		complete := len(s.Files) > 0
		for _, f := range s.Files {
			ap := f.ArchivePath()
			if !have[ap] {
				if f.Profile == s.Profile && !profile.IsEnvFile(f.Rel) { // a missing Code-tab JSON (other profile not backed up) is fine
					complete = false
				}
				continue
			}
			se.Files = append(se.Files, ap)
		}
		if complete {
			m.Sessions = append(m.Sessions, se)
		}
	}
}

// Managed lists files under dir that a backup of root r would select (used by restore).
func Managed(r profile.Root, dir string, optional bool) ([]string, error) {
	var out []string
	err := walkSelected(r, dir, optional, nil, func(rel, _ string) error { out = append(out, rel); return nil })
	sort.Strings(out)
	return out, err
}

func walkSelected(r profile.Root, dir string, optional bool, onSkip func(rel, reason string), fn func(rel, full string) error) error {
	return filepath.WalkDir(dir, func(full string, d fs.DirEntry, err error) error {
		if err != nil {
			if full == dir {
				return err
			}
			return nil // unreadable subtree: ignore
		}
		rel, _ := filepath.Rel(dir, full)
		rel = filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			if onSkip != nil && (r.Selected(rel, optional) || r.Selected(rel+"/x", optional)) {
				onSkip(rel, "symlink")
			}
			return nil
		}
		if d.IsDir() {
			if full != dir && !mayContain(r, rel, optional) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if !r.Selected(rel, optional) {
			if onSkip != nil && profile.IsEnvFile(rel) && r.Selected(path.Join(path.Dir(rel), "x"), optional) {
				onSkip(rel, envSkipReason)
			}
			return nil
		}
		return fn(rel, full)
	})
}

// mayContain prunes top-level directories no pattern can reach (vm_bundles, caches, ...).
func mayContain(r profile.Root, relDir string, optional bool) bool {
	if strings.Contains(relDir, "/") {
		return true
	}
	pats := r.Include
	if optional {
		pats = append(append([]string{}, r.Include...), r.Optional...)
	}
	for _, p := range pats {
		first := strings.SplitN(p, "/", 2)[0]
		if first == "**" || (strings.Contains(p, "/") && match.Match(first, relDir)) {
			return true
		}
	}
	return false
}

func collectRoot(p profile.Profile, r profile.Root, dir, stage string, optional, live bool, pe *archive.ProfileEntry, prog progress.Func) ([]archive.FileEntry, []archive.Skipped, error) {
	var files []archive.FileEntry
	var skipped []archive.Skipped
	err := walkSelected(r, dir, optional, func(rel, reason string) {
		skipped = append(skipped, archive.Skipped{Path: r.ID + "/" + rel, Reason: reason})
	}, func(rel, full string) error {
		if live && match.Any(r.LevelDB, rel) {
			skipped = append(skipped, archive.Skipped{Path: r.ID + "/" + rel, Reason: "LevelDB store; app running"})
			return nil
		}
		ap := p.Name + "/" + r.ID + "/" + rel
		if err := archive.SafeRel(ap); err != nil { // reading the archive back would reject it
			skipped = append(skipped, archive.Skipped{Path: r.ID + "/" + rel, Reason: err.Error()})
			return nil
		}
		progress.Emit(prog, progress.Event{Stage: "Snapshotting", Label: ap})
		fe, err := stageFile(full, filepath.Join(stage, filepath.FromSlash(ap)), rel, r, live, pe)
		if err != nil {
			skipped = append(skipped, archive.Skipped{Path: r.ID + "/" + rel, Reason: err.Error()})
			return nil
		}
		fe.Path = ap
		files = append(files, fe)
		return nil
	})
	return files, skipped, err
}

func stageFile(src, dst, rel string, r profile.Root, live bool, pe *archive.ProfileEntry) (archive.FileEntry, error) {
	st, err := os.Stat(src)
	if err != nil {
		return archive.FileEntry{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return archive.FileEntry{}, err
	}
	fe := archive.FileEntry{Kind: archive.KindFile, ModTime: st.ModTime().UTC()}
	switch {
	case sqlitesnap.IsSQLite(src):
		info, err := sqlitesnap.Snapshot(src, dst, live)
		if err != nil {
			return fe, err
		}
		for _, rs := range r.RedactSQL {
			if !match.Match(rs.File, rel) {
				continue
			}
			keys, err := sqlitesnap.Redact(dst, rs.Table, rs.KeyCol, rs.KeyRegex)
			if err != nil {
				return fe, fmt.Errorf("redact: %w", err)
			}
			for _, k := range keys {
				pe.Redacted = append(pe.Redacted, rel+": "+rs.Table+"["+k+"]")
			}
			if info, err = sqlitesnap.Inspect(dst); err != nil {
				return fe, err
			}
		}
		fe.Kind, fe.SQLite = archive.KindSQLite, &info
	case match.Any(r.RedactJSON, rel):
		data, err := os.ReadFile(src)
		if err != nil {
			return fe, err
		}
		if len(bytes.TrimSpace(data)) == 0 { // empty config: nothing to redact
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				return fe, err
			}
			break
		}
		out, paths, err := redact.JSON(data, secretRe)
		if err != nil {
			return fe, fmt.Errorf("not archived: cannot parse JSON to redact secrets (%v)", err)
		}
		if len(paths) == 0 {
			out = data // nothing secret: keep original bytes/formatting
		} else {
			fe.Kind = archive.KindJSONRedacted
			for _, p := range paths {
				pe.Redacted = append(pe.Redacted, rel+": "+p)
			}
		}
		if err := os.WriteFile(dst, out, 0o644); err != nil {
			return fe, err
		}
	default:
		if err := copyFile(src, dst, live && strings.HasSuffix(rel, ".jsonl")); err != nil {
			return fe, err
		}
	}
	os.Chtimes(dst, st.ModTime(), st.ModTime())
	fe.Size, fe.SHA256, err = archive.HashFile(dst)
	return fe, err
}

// copyFile copies src to dst; trimPartial drops a trailing incomplete line (JSONL being appended).
func copyFile(src, dst string, trimPartial bool) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if !trimPartial {
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
	data, err := io.ReadAll(bufio.NewReader(in))
	if err != nil {
		out.Close()
		return err
	}
	if i := bytes.LastIndexByte(data, '\n'); i >= 0 && i < len(data)-1 {
		data = data[:i+1]
	}
	if _, err := out.Write(data); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func countFiles(p profile.Profile, files []archive.FileEntry, counts map[string]int) {
	for label, spec := range p.Counts {
		rootID, pat, _ := strings.Cut(spec, ":")
		counts[label] = 0
		for _, f := range files {
			if _, root, rel := f.Split(); root == rootID && match.Match(pat, rel) {
				counts[label]++
			}
		}
	}
}

// archiveName reads at a glance and sorts by date:
// 2026-12-18_14-30_omarchy-linux_12-chats[_before-reinstall]_3fa9c1. Restore reads the manifest, never
// the name. The random id keeps computers with the same host name from replacing each other's backups
// in a shared folder, where an upload overwrites a file of the same name.
func archiveName(local time.Time, host, goos, id string, m *archive.Manifest) string {
	what := "full-profiles"
	if m.Partial {
		what = fmt.Sprintf("%d-chats", len(m.Sessions))
		if len(m.Sessions) == 1 {
			what = "1-chat"
		}
	}
	name := fmt.Sprintf("%s_%s-%s_%s", local.Format("2006-01-02_15-04"), strings.ToLower(sanitize(host)), goos, what)
	if note := strings.ToLower(sanitize(m.Note)); note != "" {
		if len(note) > 40 {
			note = strings.TrimRight(note[:40], "-")
		}
		name += "_" + note
	}
	return name + "_" + id
}

func newID() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func sanitize(s string) string {
	return strings.Trim(regexp.MustCompile(`[^A-Za-z0-9-]+`).ReplaceAllString(s, "-"), "-")
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

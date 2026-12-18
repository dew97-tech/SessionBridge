// Package catalog lists individual sessions/conversations per app, with the files that make
// up each one, so they can be selected, backed up and restored one by one.
package catalog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/sqlitesnap"
)

// File is one file belonging to a session.
type File struct {
	Profile string // profile owning the root (a Claude Code session also owns its Code-tab JSON)
	Root    string
	Rel     string // slash path inside the root
	Abs     string
}

// ArchivePath is the file's path inside an archive.
func (f File) ArchivePath() string { return f.Profile + "/" + f.Root + "/" + f.Rel }

// Session is one selectable conversation.
type Session struct {
	Key          string // "<profile>:<id>", unique
	Profile      string
	ID           string
	Title        string
	Project      string // display name (last path segment of the workspace)
	ProjectPath  string
	PrimaryPath  string // main transcript/conversation file path on disk
	MessageCount int    // message/step count when known
	Updated      time.Time
	Size         int64
	Format       string // jsonl, db, pb, memory, json
	NoiseReason  string `json:"NoiseReason,omitempty"` // "", "empty", "sidechain", "memory-plugin", "temp-workspace", "probe"
	Files        []File
	SummaryRow   sqlitesnap.Row // Antigravity index row, restored with the conversation
}

// Options for Scan.
type Options struct {
	Profiles  []string // empty = all session-capable profiles
	Overrides map[string]string
	Procs     []proc.Process // used to decide live vs. closed SQLite reads
}

// Scan lists sessions on this machine, newest first.
func Scan(o Options) ([]Session, error) {
	want := map[string]bool{}
	for _, p := range o.Profiles {
		want[p] = true
	}
	use := func(n string) bool { return len(want) == 0 || want[n] }
	var out []Session
	if use("claude-code") || use("claude-desktop") {
		s, err := claudeCode(o.Overrides, use("claude-code"), use("claude-desktop"))
		if err != nil {
			return nil, err
		}
		out = append(out, s...)
	}
	for _, n := range []string{"antigravity", "antigravity-ide", "antigravity-cli"} {
		if !use(n) {
			continue
		}
		p, _ := profile.Get(n)
		live := len(profile.BusyProcs(p, o.Procs)) > 0
		s, err := antigravity(p, o.Overrides, live)
		if err != nil {
			return nil, err
		}
		out = append(out, s...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

// ---------------------------------------------------------------- Claude Code

type codeTab struct {
	SessionID         string   `json:"sessionId"`
	CliSessionID      string   `json:"cliSessionId"`
	PriorCliSessionID []string `json:"priorCliSessionIds"`
	Title             string   `json:"title"`
	Cwd               string   `json:"cwd"`
}

func claudeCode(overrides map[string]string, wantCC, wantCD bool) ([]Session, error) {
	cc, _ := profile.Get("claude-code")
	home := profile.Resolve(cc, cc.Roots[0], overrides)

	// Code-tab metadata (Claude Desktop) linked by cliSessionId.
	type tabEntry struct {
		meta codeTab
		file File
	}
	tabs := map[string]tabEntry{}
	var allTabs []tabEntry
	cd, _ := profile.Get("claude-desktop")
	if dataDir := profile.Resolve(cd, cd.Roots[0], overrides); dataDir != "" {
		base := filepath.Join(dataDir, "claude-code-sessions")
		filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasPrefix(d.Name(), "local_") || !strings.HasSuffix(d.Name(), ".json") {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			var m codeTab
			if json.Unmarshal(b, &m) != nil || (m.CliSessionID == "" && m.SessionID == "") {
				return nil
			}
			rel, _ := filepath.Rel(dataDir, p)
			f := File{Profile: "claude-desktop", Root: "data", Rel: filepath.ToSlash(rel), Abs: p}
			te := tabEntry{meta: m, file: f}
			allTabs = append(allTabs, te)
			if m.CliSessionID != "" {
				for _, id := range append([]string{m.CliSessionID}, m.PriorCliSessionID...) {
					tabs[id] = te
				}
			}
			return nil
		})
	}

	var out []Session
	matchedTabFiles := map[string]bool{}
	if wantCC && home != "" {
		projects := filepath.Join(home, "projects")
		if dirs, err := os.ReadDir(projects); err == nil {
			for _, d := range dirs {
				if !d.IsDir() {
					continue
				}
				pdir := filepath.Join(projects, d.Name())
				ents, _ := os.ReadDir(pdir)
				var projectPath string
				var projSessions []int
				for _, e := range ents {
					if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
						continue
					}
					id := strings.TrimSuffix(e.Name(), ".jsonl")
					full := filepath.Join(pdir, e.Name())
					st, err := e.Info()
					if err != nil {
						continue
					}
					s := Session{Key: "claude-code:" + id, Profile: "claude-code", ID: id, Format: "jsonl", PrimaryPath: full, Updated: st.ModTime()}
					s.Files = append(s.Files, File{"claude-code", "home", "projects/" + d.Name() + "/" + e.Name(), full})
					s.Files = append(s.Files, dirFiles("claude-code", "home", home, filepath.Join(pdir, id))...)
					info := scanTranscript(full)
					s.ProjectPath = info.cwd
					s.MessageCount = info.msgCount
					if t, ok := tabs[id]; ok {
						s.Files = append(s.Files, t.file)
						matchedTabFiles[t.file.Abs] = true
						if t.meta.Title != "" {
							info.title = t.meta.Title
						}
						if s.ProjectPath == "" {
							s.ProjectPath = t.meta.Cwd
						}
					}
					s.Title = firstNonEmpty(info.title, info.aiTitle, info.lastPrompt, info.firstUser, "(untitled "+short(id)+")")
					s.NoiseReason = ClassifyNoise("claude-code", s.Title, "", s.ProjectPath, s.MessageCount, info.isSidechain)
					if s.ProjectPath != "" && projectPath == "" {
						projectPath = s.ProjectPath
					}
					out = append(out, s)
					projSessions = append(projSessions, len(out)-1)
				}
				// Project memory is a project-level item, selectable like a session.
				if mem := dirFiles("claude-code", "home", home, filepath.Join(pdir, "memory")); len(mem) > 0 {
					s := Session{Key: "claude-code:memory:" + d.Name(), Profile: "claude-code", ID: "memory:" + d.Name(), Format: "memory", PrimaryPath: filepath.Join(pdir, "memory"), MessageCount: len(mem), Title: "(project memory)", Files: mem}
					for _, f := range mem {
						if st, err := os.Stat(f.Abs); err == nil && st.ModTime().After(s.Updated) {
							s.Updated = st.ModTime()
						}
					}
					out = append(out, s)
					projSessions = append(projSessions, len(out)-1)
				}
				if projectPath == "" {
					projectPath = d.Name()
				}
				for _, i := range projSessions {
					if out[i].ProjectPath == "" {
						out[i].ProjectPath = projectPath
					}
					out[i].Project = lastSegment(out[i].ProjectPath)
					if out[i].NoiseReason == "" {
						isSidechain := false
						out[i].NoiseReason = ClassifyNoise(out[i].Profile, out[i].Title, out[i].Project, out[i].ProjectPath, out[i].MessageCount, isSidechain)
					}
				}
			}
		}
	}

	// Unmatched Claude Desktop Code-tab metadata sessions (e.g. when Claude Code dir is absent).
	if wantCD {
		for _, te := range allTabs {
			if matchedTabFiles[te.file.Abs] {
				continue
			}
			st, err := os.Stat(te.file.Abs)
			if err != nil {
				continue
			}
			id := firstNonEmpty(te.meta.SessionID, te.meta.CliSessionID, strings.TrimSuffix(filepath.Base(te.file.Abs), ".json"))
			title := firstNonEmpty(te.meta.Title, "(desktop session "+short(id)+")")
			proj := lastSegment(te.meta.Cwd)
			if proj == "" {
				proj = "(no workspace)"
			}
			out = append(out, Session{
				Key:          "claude-desktop:" + id,
				Profile:      "claude-desktop",
				ID:           id,
				Title:        title,
				Project:      proj,
				ProjectPath:  te.meta.Cwd,
				PrimaryPath:  te.file.Abs,
				MessageCount: 1,
				Updated:      st.ModTime(),
				Format:       "json",
				Files:        []File{te.file},
			})
		}
	}

	for i := range out {
		out[i].Size = sizeOf(out[i].Files)
	}
	return out, nil
}

type transcriptInfo struct {
	cwd, title, aiTitle, lastPrompt, firstUser string
	msgCount, lineCount                        int
	isSidechain                                bool
}

// scanTranscript reads only the lines that can carry a title, cwd, or message type.
func scanTranscript(path string) transcriptInfo {
	var ti transcriptInfo
	f, err := os.Open(path)
	if err != nil {
		return ti
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			ti.lineCount++
			ti.consider(line)
		}
		if err != nil {
			if err != io.EOF {
				return ti
			}
			break
		}
	}
	return ti
}

func (ti *transcriptInfo) consider(line []byte) {
	has := func(s string) bool { return bytes.Contains(line, []byte(s)) }
	if !ti.isSidechain && (has(`"isSidechain":true`) || has(`"isSidechain": true`)) {
		ti.isSidechain = true
	}
	if has(`"type":"user"`) || has(`"type": "user"`) || has(`"type":"assistant"`) || has(`"type": "assistant"`) {
		ti.msgCount++
	}
	switch {
	case has(`"type":"custom-title"`):
		var v struct {
			CustomTitle string `json:"customTitle"`
		}
		if json.Unmarshal(line, &v) == nil && v.CustomTitle != "" {
			ti.title = v.CustomTitle // last one wins
		}
	case has(`"type":"ai-title"`):
		var v map[string]any
		if json.Unmarshal(line, &v) == nil {
			for _, k := range []string{"aiTitle", "title"} {
				if s, ok := v[k].(string); ok && s != "" {
					ti.aiTitle = s
				}
			}
		}
	case has(`"type":"last-prompt"`):
		var v struct {
			LastPrompt string `json:"lastPrompt"`
		}
		if json.Unmarshal(line, &v) == nil && v.LastPrompt != "" {
			ti.lastPrompt = oneLine(v.LastPrompt)
		}
	case ti.firstUser == "" && has(`"type":"user"`):
		var v struct {
			Cwd     string `json:"cwd"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &v) == nil {
			if ti.cwd == "" {
				ti.cwd = v.Cwd
			}
			ti.firstUser = oneLine(contentText(v.Message.Content))
		}
	}
	if ti.cwd == "" && has(`"cwd":"`) {
		var v struct {
			Cwd string `json:"cwd"`
		}
		if json.Unmarshal(line, &v) == nil {
			ti.cwd = v.Cwd
		}
	}
}

func contentText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		if strings.HasPrefix(strings.TrimSpace(s), "<") { // harness text: <local-command-caveat>, <command-name>…
			return ""
		}
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		for _, p := range parts {
			if p.Type == "text" && p.Text != "" && !strings.HasPrefix(p.Text, "<") {
				return p.Text
			}
		}
	}
	return ""
}

// ---------------------------------------------------------------- Antigravity

func antigravity(p profile.Profile, overrides map[string]string, live bool) ([]Session, error) {
	root := p.Roots[0]
	dir := profile.Resolve(p, root, overrides)
	if dir == "" {
		return nil, nil
	}
	var rows map[string]sqlitesnap.Row
	if sdb := filepath.Join(dir, "conversation_summaries.db"); fileExists(sdb) {
		tmp, err := os.MkdirTemp("", "sessionbridge-catalog-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
		snap := filepath.Join(tmp, "s.db")
		if _, err := sqlitesnap.Snapshot(sdb, snap, live); err == nil {
			rows, _ = sqlitesnap.ReadRows(snap, "conversation_summaries", "conversation_id")
		}
	}
	ents, err := os.ReadDir(filepath.Join(dir, "conversations"))
	if err != nil {
		return nil, nil
	}
	var out []Session
	for _, e := range ents {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || (ext != ".db" && ext != ".pb") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ext)
		st, err := e.Info()
		if err != nil {
			continue
		}
		primary := filepath.Join(dir, "conversations", e.Name())
		s := Session{Key: p.Name + ":" + id, Profile: p.Name, ID: id, Format: ext[1:], PrimaryPath: primary, Updated: st.ModTime()}
		s.Files = append(s.Files, File{p.Name, root.ID, "conversations/" + e.Name(), primary})
		s.Files = append(s.Files, dirFiles(p.Name, root.ID, dir, filepath.Join(dir, "brain", id))...)
		if a := filepath.Join(dir, "annotations", id+".pbtxt"); fileExists(a) {
			s.Files = append(s.Files, File{p.Name, root.ID, "annotations/" + id + ".pbtxt", a})
		}
		if r, ok := rows[id]; ok {
			s.SummaryRow = r
			s.Title = firstNonEmpty(r["title"].String(), oneLine(r["preview"].String()))
			if n, err := strconv.Atoi(r["step_count"].String()); err == nil && n > 0 {
				s.MessageCount = n
			}
			for _, k := range []string{"last_user_input_time", "last_modified_time"} {
				if t, ok := parseTime(r[k].String()); ok { // "0001-01-01" placeholders are rejected
					s.Updated = t
					break
				}
			}
			var uris []string
			if json.Unmarshal([]byte(r["workspace_uris"].String()), &uris) == nil && len(uris) > 0 {
				s.ProjectPath = uriPath(uris[0])
			}
		}
		if s.MessageCount == 0 {
			s.MessageCount = brainMessageCount(filepath.Join(dir, "brain", id))
		}
		if s.Title == "" {
			s.Title = brainTitle(filepath.Join(dir, "brain", id))
		}
		if s.Title == "" {
			s.Title = "(untitled " + short(id) + ")"
		}
		s.Project = lastSegment(s.ProjectPath)
		if s.Project == "" {
			s.Project = "(no workspace)"
		}
		s.NoiseReason = ClassifyNoise(s.Profile, s.Title, s.Project, s.ProjectPath, s.MessageCount, false)
		s.Size = sizeOf(s.Files)
		out = append(out, s)
	}
	return out, nil
}

// brainTitle uses the first user step of transcript_full.jsonl (IDE has no summaries DB).
func brainTitle(brain string) string {
	f, err := os.Open(filepath.Join(brain, ".system_generated", "logs", "transcript_full.jsonl"))
	if err != nil {
		return ""
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for i := 0; i < 50; i++ {
		line, err := r.ReadBytes('\n')
		var v struct {
			Source  string `json:"source"`
			Content string `json:"content"`
		}
		if json.Unmarshal(line, &v) == nil && strings.Contains(strings.ToUpper(v.Source), "USER") && v.Content != "" {
			return oneLine(v.Content)
		}
		if err != nil {
			break
		}
	}
	return ""
}

func brainMessageCount(brain string) int {
	f, err := os.Open(filepath.Join(brain, ".system_generated", "logs", "transcript_full.jsonl"))
	if err != nil {
		return 0
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	count := 0
	for {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			count++
		}
		if err != nil {
			break
		}
	}
	return count
}

func parseTime(s string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", time.RFC3339Nano, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil && t.Year() > 2000 {
			return t, true
		}
	}
	return time.Time{}, false
}

func uriPath(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "file" {
		return u
	}
	path := p.Path
	if len(path) > 2 && path[0] == '/' && path[2] == ':' {
		path = path[1:]
	}
	return path
}

// ---------------------------------------------------------------- helpers

func dirFiles(prof, root, rootDir, dir string) []File {
	var out []File
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(rootDir, p)
		out = append(out, File{prof, root, filepath.ToSlash(rel), p})
		return nil
	})
	return out
}

func sizeOf(files []File) int64 {
	var n int64
	for _, f := range files {
		if st, err := os.Stat(f.Abs); err == nil {
			n += st.Size()
		}
	}
	return n
}

func lastSegment(p string) string {
	p = strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// wrapperTag matches prompt wrappers such as <USER_REQUEST>; upper-case only, so code like <div> survives.
var wrapperTag = regexp.MustCompile(`</?[A-Z][A-Z_]*>`)

func oneLine(s string) string {
	s = strings.Join(strings.Fields(wrapperTag.ReplaceAllString(s, " ")), " ")
	if r := []rune(s); len(r) > 90 {
		return string(r[:89]) + "…"
	}
	return s
}

func short(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// ClassifyNoise flags auxiliary, empty, subagent, or automated-probe sessions so backups can skip them safely.
// Passing msgCount < 0 indicates message count is unknown (e.g. legacy archive manifests).
func ClassifyNoise(profile, title, project, projectPath string, msgCount int, isSidechain bool) string {
	if isSidechain {
		return "sidechain"
	}
	if isMemoryPluginSession(project, projectPath) {
		return "memory-plugin"
	}
	if isTempOrObserverProject(project, projectPath) {
		return "temp-workspace"
	}
	if isProbePrompt(title, msgCount) {
		return "probe"
	}
	t := strings.TrimSpace(title)
	if (msgCount == 0 || msgCount < 0) && (t == "" || strings.HasPrefix(t, "(untitled ")) {
		return "empty"
	}
	return ""
}

func isTempOrObserverProject(project, projectPath string) bool {
	proj := strings.ToLower(strings.TrimSpace(project))
	if proj == "" && projectPath != "" {
		proj = strings.ToLower(strings.TrimSpace(lastSegment(projectPath)))
	}
	if strings.HasPrefix(proj, "scratch-") || proj == "tmp" || proj == "temp" {
		return true
	}
	norm := strings.ToLower(strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(projectPath), `\`, "/"), "/"))
	switch norm {
	case "/tmp", "/var/tmp", "/private/tmp":
		return true
	}
	return false
}

// isMemoryPluginSession matches the background sessions the claude-mem plugin runs on its own,
// e.g. ~/.claude-mem/observer-sessions/-31: the last folder alone ("-31") says nothing.
func isMemoryPluginSession(project, projectPath string) bool {
	if strings.EqualFold(strings.TrimSpace(project), "observer-sessions") {
		return true
	}
	norm := "/" + strings.Trim(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(projectPath), `\`, "/")), "/") + "/"
	return strings.Contains(norm, "/observer-sessions/") || strings.Contains(norm, "/.claude-mem/")
}

func isProbePrompt(title string, msgCount int) bool {
	norm := strings.ToLower(strings.TrimSpace(title))
	norm = strings.TrimRight(norm, ".!?")
	switch norm {
	case "reply with exactly ok",
		"read readme.md and reply with its first line only":
		return true
	case "say ok", "respond with ok", "ping":
		return msgCount <= 4
	}
	return false
}

func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

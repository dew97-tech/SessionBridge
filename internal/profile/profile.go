// Package profile declares, per app, where its data lives and which files are worth keeping.
//
// Paths marked "verified" were inspected on Windows 11 (2026-11-20). Linux candidates are
// unverified until the Phase 0 Omarchy run; override them in config if discovery misses.
package profile

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"sessionbridge/internal/match"
	"sessionbridge/internal/proc"
)

// SQLRedact removes matching key/value rows from a SQLite snapshot before archiving.
type SQLRedact struct {
	File     string // pattern relative to the root
	Table    string
	KeyCol   string
	KeyRegex string
}

// Root is one directory an app keeps data in.
type Root struct {
	ID         string
	Candidates func() []string `json:"-"` // first candidate containing a Marker wins
	Markers    []string
	Include    []string // always backed up
	Optional   []string // backed up with --optional
	Exclude    []string // never, even if included
	LevelDB    []string // copied only while the app is closed
	RedactJSON []string // string values under secret-looking keys are replaced
	RedactSQL  []SQLRedact
}

// Profile is one app (or app variant).
type Profile struct {
	Name   string
	Desc   string
	Roots  []Root
	Busy   func(proc.Process) bool `json:"-"` // process belongs to this app
	Counts map[string]string       // label -> pattern "<rootID>:<glob>" counted over archived files
}

// GlobalExclude applies to every root: SQLite sidecars (snapshots fold them in), leftovers, locks.
var GlobalExclude = []string{"**/*-wal", "**/*-shm", "**/*-journal", "**/*.bak-*", "**/*.backup", "**/LOCK", "**/*.tmp"}

// Sensitive basenames are never read or archived, wherever they appear.
var Sensitive = map[string]bool{
	"Cookies": true, "Cookies-journal": true, "Local State": true, "Login Data": true,
	"buddy-tokens.json": true, "ant-did": true, "ant-device-registry.json": true,
	"oauth_creds.json": true, "google_accounts.json": true, ".credentials.json": true,
	"config.json":     true, // Claude Desktop: holds oauth:tokenCache / trusted-device tokens (verified)
	"installation_id": true,
}

// SecretKeyRegex flags JSON keys / KV keys whose string values must not leave the machine.
const SecretKeyRegex = `(?i)(token|secret|passw(or)?d|api[_-]?key|oauth|credential|private[_-]?key|bearer|cookie|authorization)`

func IsEnvFile(rel string) bool {
	b := strings.ToLower(path.Base(rel))
	switch b {
	case ".env.example", ".env.sample", ".env.template":
		return false
	}
	return b == ".env" || strings.HasPrefix(b, ".env.") || strings.HasSuffix(b, ".env")
}

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

func env(k string) string { return os.Getenv(k) }

func xdgConfig() string {
	if v := env("XDG_CONFIG_HOME"); v != "" {
		return v
	}
	return filepath.Join(home(), ".config")
}

func globs(patterns ...string) []string {
	var out []string
	for _, p := range patterns {
		m, _ := filepath.Glob(p)
		sort.Strings(m)
		out = append(out, m...)
	}
	return out
}

func antigravityData(dir string) Root {
	return Root{
		ID:         "data",
		Candidates: func() []string { return []string{filepath.Join(home(), ".gemini", dir)} },
		Markers:    []string{"conversations", "brain"},
		Include: []string{
			"conversations/*.db", "conversations/*.pb", "conversation_summaries.db",
			"brain/**", "annotations/**", "knowledge/**", "implicit/**", "code_tracker/**",
			"context_state/**", "html_artifacts/**", "playground/**",
			"agyhub_summaries_proto.pb", "antigravity_state.pbtxt",
			"jetbox_summaries_proto.pb", "jetski_state.pbtxt", "history.jsonl", "settings.json", "mcp_config.json",
		},
		Optional:   []string{"browser_recordings/**", "mcp/**", "plugin_data/**", "sidecar_data/**"},
		RedactJSON: []string{"settings.json", "mcp_config.json"},
	}
}

// All returns every known profile, in a stable order.
func All() []Profile {
	return []Profile{
		{
			Name: "claude-desktop",
			Desc: "Claude Desktop: Code-tab sessions, Cowork sessions, desktop config (claude.ai chats are server-side)",
			Roots: []Root{{
				ID: "data",
				Candidates: func() []string {
					if runtime.GOOS == "windows" {
						return append(globs(filepath.Join(env("LOCALAPPDATA"), "Claude-Data", "claude_*")), // MSIX, verified
							filepath.Join(env("APPDATA"), "Claude"))
					}
					return append([]string{filepath.Join(xdgConfig(), "Claude"), filepath.Join(xdgConfig(), "claude-desktop")},
						globs(filepath.Join(home(), ".var", "app", "*", "config", "Claude"))...)
				},
				Markers:    []string{"claude-code-sessions", "claude_desktop_config.json"},
				Include:    []string{"claude-code-sessions/**", "local-agent-mode-sessions/**", "claude_desktop_config.json", "ccd-session-presets.json", "git-worktrees.json"},
				Optional:   []string{"IndexedDB/**", "Local Storage/**"},
				LevelDB:    []string{"IndexedDB/**", "Local Storage/**"},
				RedactJSON: []string{"claude_desktop_config.json"},
			}},
			Busy:   isClaudeDesktop,
			Counts: map[string]string{"code_sessions": "data:claude-code-sessions/**/local_*.json", "cowork_task_files": "data:local-agent-mode-sessions/*/*/scheduled-tasks.json"},
		},
		{
			Name: "claude-code",
			Desc: "Claude Code: transcripts (~/.claude/projects), history, settings, user skills/agents",
			Roots: []Root{{
				ID: "home",
				Candidates: func() []string {
					if v := env("CLAUDE_CONFIG_DIR"); v != "" {
						return []string{v}
					}
					return []string{filepath.Join(home(), ".claude")}
				},
				Markers:    []string{"projects", "settings.json"},
				Include:    []string{"projects/**", "history.jsonl", "settings.json", "CLAUDE.md", "plans/**", "file-history/**", "hooks/**", "agents/**", "commands/**", "skills/**"},
				RedactJSON: []string{"settings.json"}, // verified: env.ANTHROPIC_API_KEY lives here
			}},
			Busy:   isClaudeCode,
			Counts: map[string]string{"transcripts": "home:projects/*/*.jsonl"},
		},
		{
			Name:   "antigravity",
			Desc:   "Antigravity App: conversations (.db/.pb), summaries index, brain artifacts",
			Roots:  []Root{antigravityData("antigravity")},
			Busy:   isAntigravity,
			Counts: map[string]string{"conversations_db": "data:conversations/*.db", "conversations_pb": "data:conversations/*.pb"},
		},
		{
			Name: "antigravity-ide",
			Desc: "Antigravity IDE: conversations + state.vscdb index (backup/restore only; no merge planned)",
			Roots: []Root{antigravityData("antigravity-ide"), {
				ID: "state",
				Candidates: func() []string {
					if runtime.GOOS == "windows" {
						return []string{filepath.Join(env("APPDATA"), "Antigravity IDE", "User", "globalStorage")} // verified
					}
					return []string{filepath.Join(xdgConfig(), "Antigravity IDE", "User", "globalStorage")}
				},
				Markers:    []string{"state.vscdb"},
				Include:    []string{"state.vscdb", "storage.json"},
				RedactJSON: []string{"storage.json"},
				RedactSQL:  []SQLRedact{{File: "state.vscdb", Table: "ItemTable", KeyCol: "key", KeyRegex: SecretKeyRegex + `|^secret://`}},
			}},
			Busy:   isAntigravity,
			Counts: map[string]string{"conversations_db": "data:conversations/*.db", "conversations_pb": "data:conversations/*.pb"},
		},
		{
			Name:   "antigravity-cli",
			Desc:   "Antigravity CLI: conversations + its own summaries index",
			Roots:  []Root{antigravityData("antigravity-cli")},
			Busy:   isAntigravity,
			Counts: map[string]string{"conversations_db": "data:conversations/*.db"},
		},
	}
}

// Get returns the named profile.
// Label is the app's name as people know it.
func (p Profile) Label() string {
	return map[string]string{
		"claude-desktop": "Claude Desktop", "claude-code": "Claude Code", "antigravity": "Antigravity",
		"antigravity-ide": "Antigravity IDE", "antigravity-cli": "Antigravity CLI",
	}[p.Name]
}

func Get(name string) (Profile, bool) {
	for _, p := range All() {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

// Resolve finds a root's directory: an override ("<profile>.<root>") wins, else the first
// candidate that contains a marker. Returns "" when nothing qualifies.
func Resolve(p Profile, r Root, overrides map[string]string) string {
	if v, ok := overrides[p.Name+"."+r.ID]; ok {
		return v
	}
	for _, c := range r.Candidates() {
		for _, m := range r.Markers {
			if _, err := os.Stat(filepath.Join(c, m)); err == nil {
				return c
			}
		}
	}
	return ""
}

// Selected reports whether rel (slash path inside the root) belongs in a backup.
func (r Root) Selected(rel string, optional bool) bool {
	if Sensitive[filepath.Base(rel)] || IsEnvFile(rel) || match.Any(GlobalExclude, rel) || match.Any(r.Exclude, rel) {
		return false
	}
	return match.Any(r.Include, rel) || (optional && match.Any(r.Optional, rel))
}

// BusyProcs returns descriptions of running processes owned by the profile (excluding ourselves).
func BusyProcs(p Profile, procs []proc.Process) []string {
	self := os.Getpid()
	seen := map[string]bool{}
	var out []string
	for _, pr := range procs {
		if pr.PID == self || !p.Busy(pr) {
			continue
		}
		d := pr.Name
		if pr.Exe != "" {
			d = pr.Exe
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out
}

// BusyPIDs returns sorted unique PIDs of running processes owned by the profile (excluding ourselves).
func BusyPIDs(p Profile, procs []proc.Process) []int {
	self := os.Getpid()
	seen := map[int]bool{}
	var out []int
	for _, pr := range procs {
		if pr.PID <= 1 || pr.PID == self || !p.Busy(pr) || seen[pr.PID] {
			continue
		}
		seen[pr.PID] = true
		out = append(out, pr.PID)
	}
	sort.Ints(out)
	return out
}

// ---- process ownership heuristics

func norm(s string) string { return strings.ToLower(strings.ReplaceAll(s, `\`, "/")) }

func where(p proc.Process) string {
	s := norm(p.Exe)
	if len(p.Args) > 0 {
		s += " " + norm(p.Args[0])
	}
	return s
}

func base(p proc.Process) string {
	for _, c := range []string{p.Exe, firstArg(p), p.Name} {
		if c != "" {
			return strings.ToLower(filepath.Base(strings.ReplaceAll(c, `\`, "/")))
		}
	}
	return ""
}

func firstArg(p proc.Process) string {
	if len(p.Args) > 0 {
		return p.Args[0]
	}
	return ""
}

func anyArg(p proc.Process, sub string) bool {
	for _, a := range p.Args {
		if strings.Contains(strings.ToLower(a), sub) {
			return true
		}
	}
	return false
}

func isClaudeDesktop(p proc.Process) bool {
	w, b := where(p), base(p)
	if p.Exe == "" && b == "claude.exe" { // path unknown on Windows: assume the worst
		return true
	}
	return strings.Contains(w, "/windowsapps/claude_") || strings.Contains(w, "/anthropicclaude/") ||
		strings.Contains(w, "/programs/claude/") || strings.Contains(w, "/claude-desktop") ||
		strings.Contains(w, "/opt/claude/") || (strings.HasPrefix(b, "electron") && anyArg(p, "claude-desktop"))
}

// names returns the lowercase basenames of the executable, argv[0] and the process name.
// Native Claude Code on Linux runs from ~/.local/share/claude/versions/<ver>, so the
// executable's basename is a version number while argv[0]/comm say "claude".
func names(p proc.Process) map[string]bool {
	out := map[string]bool{}
	for _, c := range []string{p.Exe, firstArg(p), p.Name} {
		if c != "" {
			out[strings.ToLower(filepath.Base(strings.ReplaceAll(c, `\`, "/")))] = true
		}
	}
	return out
}

func isClaudeCode(p proc.Process) bool {
	n := names(p)
	cli := n["claude"] || n["claude.exe"] || strings.Contains(norm(p.Exe), "/claude/versions/")
	if cli && (p.Exe == "" || !isClaudeDesktop(p)) {
		return true
	}
	return strings.HasPrefix(base(p), "node") && anyArg(p, "@anthropic-ai/claude-code")
}

func isAntigravity(p proc.Process) bool { return strings.Contains(where(p), "antigravity") }

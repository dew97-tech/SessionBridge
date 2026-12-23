package profile

import (
	"testing"

	"sessionbridge/internal/proc"
)

// Paths observed on the Windows 11 workstation (2026-11-20).
func TestBusyHeuristics(t *testing.T) {
	desktop := proc.Process{Name: "claude.exe", Exe: `C:\Program Files\WindowsApps\Claude_6.6395.0.0_x64__pzs8sxrjxfjjc\app\Claude.exe`}
	ccFromDesktop := proc.Process{Name: "claude.exe", Exe: `C:\Users\DEW\AppData\Local\Claude-Data\claude_pzs8sxrjxfjjc\claude-code\2.1.326\d31a4581af92\claude.exe`}
	unknownPath := proc.Process{Name: "claude.exe"}
	ag := proc.Process{Name: "Antigravity.exe", Exe: `C:\Users\DEW\AppData\Local\Programs\antigravity\Antigravity.exe`}
	ls := proc.Process{Name: "language_server.exe", Exe: `C:\Users\DEW\AppData\Local\Programs\antigravity\resources\bin\language_server.exe`}
	linuxCC := proc.Process{Name: "claude", Exe: "/home/david/.local/share/claude/versions/2.1.326", Args: []string{"claude"}}
	linuxDesktop := proc.Process{Name: "electron", Exe: "/usr/lib/electron37/electron", Args: []string{"/usr/lib/electron37/electron", "/usr/lib/claude-desktop/app.asar"}}
	vscode := proc.Process{Name: "Code.exe", Exe: `C:\Users\DEW\AppData\Local\Programs\Microsoft VS Code\Code.exe`}

	cases := []struct {
		name string
		fn   func(proc.Process) bool
		p    proc.Process
		want bool
	}{
		{"desktop is desktop", isClaudeDesktop, desktop, true},
		{"desktop is not claude-code", isClaudeCode, desktop, false},
		{"desktop-spawned CLI is claude-code", isClaudeCode, ccFromDesktop, true},
		{"desktop-spawned CLI is not desktop", isClaudeDesktop, ccFromDesktop, false},
		{"unknown path counts as desktop", isClaudeDesktop, unknownPath, true},
		{"unknown path counts as claude-code", isClaudeCode, unknownPath, true},
		{"antigravity app", isAntigravity, ag, true},
		{"antigravity language server", isAntigravity, ls, true},
		{"linux claude-code (argv0 'claude')", isClaudeCode, linuxCC, true},
		{"linux electron desktop", isClaudeDesktop, linuxDesktop, true},
		{"vscode is nothing", isAntigravity, vscode, false},
		{"vscode not claude", isClaudeCode, vscode, false},
	}
	for _, c := range cases {
		if got := c.fn(c.p); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestSelected(t *testing.T) {
	p, _ := Get("claude-desktop")
	r := p.Roots[0]
	for rel, want := range map[string]bool{
		"claude-code-sessions/a/b/local_1.json": true,
		"config.json":                           false, // oauth token cache
		"Network/Cookies":                       false,
		"vm_bundles/x.vhdx":                     false,
		"IndexedDB/https_claude.ai_0.indexeddb.leveldb/000003.log": false, // optional only
		"local-agent-mode-sessions/a/b/scheduled-tasks.json":       true,
	} {
		if got := r.Selected(rel, false); got != want {
			t.Errorf("Selected(%q) = %v", rel, got)
		}
	}
	if !r.Selected("IndexedDB/https_claude.ai_0.indexeddb.leveldb/000003.log", true) {
		t.Error("optional LevelDB not selected with --optional")
	}
}

func TestEnvFilesAreNotSelected(t *testing.T) {
	p, _ := Get("claude-code")
	for rel, want := range map[string]bool{
		"skills/a/.env": false, "skills/a/.env.local": false, "hooks/prod.env": false,
		"skills/a/.env.example": true, "skills/a/environment.md": true, "skills/a/SKILL.md": true,
	} {
		if got := p.Roots[0].Selected(rel, false); got != want {
			t.Errorf("Selected(%q) = %v", rel, got)
		}
	}
}

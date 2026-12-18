package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTitlesSkipHarnessText(t *testing.T) {
	var ti transcriptInfo
	for _, l := range []string{
		`{"type":"user","cwd":"/p","message":{"content":"<local-command-caveat>The command below was run directly</local-command-caveat>"}}`,
		`{"type":"user","message":{"content":"<command-name>/effort</command-name>"}}`,
		`{"type":"user","message":{"content":"Fix the <div> layout"}}`,
	} {
		ti.consider([]byte(l))
	}
	if ti.firstUser != "Fix the <div> layout" {
		t.Fatalf("firstUser = %q", ti.firstUser)
	}
	if got := oneLine("<USER_REQUEST> We have a new CR </USER_REQUEST>"); got != "We have a new CR" {
		t.Fatalf("oneLine = %q", got)
	}
}

func TestClassifyNoise(t *testing.T) {
	cases := []struct {
		name        string
		title       string
		project     string
		projectPath string
		msgCount    int
		sidechain   bool
		want        string
	}{
		{"sidechain", "Subagent task", "SessionBridge", "/home/u/SessionBridge", 8, true, "sidechain"},
		{"observer", "Track memory", "observer-sessions", "/home/u/observer-sessions", 6, false, "memory-plugin"},
		{"observer-numbered", "claude-mem observer", "-31", "/home/u/.claude-mem/observer-sessions/-31", 2, false, "memory-plugin"},
		{"observer-numbered-plain", "claude-mem observer", "24", "/home/u/.claude-mem/observer-sessions/24", 2, false, "memory-plugin"},
		{"claude-mem-root", "Plugin setup", ".claude-mem", "/home/u/.claude-mem", 5, false, "memory-plugin"},
		{"claude-mem-windows", "claude-mem observer", "-3", `C:\Users\u\.claude-mem\observer-sessions\-3`, 2, false, "memory-plugin"},
		{"real-chat-about-mem", "Fix claude-mem config", "claude-mem-docs", "/home/u/work/claude-mem-docs", 9, false, ""},
		{"scratch", "Quick test", "scratch-2026-11-21-30c151", "/tmp/scratch-2026-11-21-30c151", 4, false, "temp-workspace"},
		{"tmp-exact", "Check", "tmp", "/tmp", 2, false, "temp-workspace"},
		{"probe-ok", "Reply with exactly OK", "seo_api", "/home/u/seo_api", 2, false, "probe"},
		{"probe-readme", "Read README.md and reply with its first line only.", "seo_api", "/home/u/seo_api", 2, false, "probe"},
		{"empty-untitled", "(untitled 1a2b3c4d)", "seo_api", "/home/u/seo_api", 0, false, "empty"},
		{"legacy-untitled", "(untitled 1a2b3c4d)", "seo_api", "/home/u/seo_api", -1, false, "empty"},
		{"real-chat", "Fix login redirect bug", "seo_api", "/home/u/seo_api", 12, false, ""},
		{"real-temp-subdir-test", "Machine A Chat", "projA", "/tmp/TestSync123/home/projA", 2, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyNoise("claude-code", tc.title, tc.project, tc.projectPath, tc.msgCount, tc.sidechain)
			if got != tc.want {
				t.Fatalf("ClassifyNoise(%q) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestClaudeCodeEmptyTranscriptZeroMessages(t *testing.T) {
	home := t.TempDir()
	projDir := filepath.Join(home, ".claude", "projects", "-home-u-seo_api")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Only queue/system metadata lines, zero user/assistant messages.
	data := `{"type":"queue-operation","operation":"enqueue"}` + "\n" +
		`{"type":"system","cwd":"/home/u/seo_api"}` + "\n"
	if err := os.WriteFile(filepath.Join(projDir, "11111111-2222-3333-4444-555555555555.jsonl"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	sessions, err := claudeCode(map[string]string{"claude-code.home": filepath.Join(home, ".claude")}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	if sessions[0].MessageCount != 0 {
		t.Fatalf("expected MessageCount == 0 for metadata-only transcript, got %d", sessions[0].MessageCount)
	}
	if sessions[0].NoiseReason != "empty" {
		t.Fatalf("expected NoiseReason == %q, got %q", "empty", sessions[0].NoiseReason)
	}
}

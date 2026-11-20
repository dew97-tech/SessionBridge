package tui

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"sessionbridge/internal/archive"
)

func press(m model, keys ...string) model {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "space":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

func TestRestoreDestinationPicker(t *testing.T) {
	src := filepath.Join(t.TempDir(), "old project")
	other := t.TempDir() // an existing project folder on "this machine"
	m := newModel(Config{Dest: t.TempDir()})
	m.width, m.height = 120, 30
	m.backup.tree = NewTree([]Item{{Key: "claude-code:x", Profile: "claude-code", Project: "other", ProjectPath: other, Title: "elsewhere", Updated: time.Now()}})
	sess := archive.SessionEntry{Key: "claude-code:s1", Profile: "claude-code", Title: "Fix migration", Project: "old project", ProjectPath: src}
	m.archive = &archiveInfo{path: "x", m: &archive.Manifest{OS: runtime.GOOS, Sessions: []archive.SessionEntry{sess}}}
	m.restore = pane{tree: NewTree([]Item{{Key: sess.Key, Profile: sess.Profile, Title: sess.Title, Project: sess.Project}})}
	m.tab, m.phase = tabRestore, phBrowse
	m.restore.tree.Toggle(Line{0, -1})

	m = press(m, "r")
	if m.phase != phDest || !strings.Contains(m.View(), "→ "+src) || !strings.Contains(m.View(), "does not exist yet") {
		t.Fatalf("destination screen:\n%s", m.View())
	}
	m = press(m, "enter") // picker: type path / default / known folders
	if m.phase != phPickDir || !strings.Contains(m.View(), other) {
		t.Fatalf("picker:\n%s", m.View())
	}
	m = press(m, "down", "down", "enter")
	if m.targets[sess.Key] != other || !strings.Contains(m.View(), "(chosen)") {
		t.Fatalf("choice not applied: %v\n%s", m.targets, m.View())
	}
	m = press(m, "enter", "enter") // type a path
	m.typed = ""
	m = press(m, "relative/path", "enter")
	if !strings.Contains(m.status, "full path") || m.targets[sess.Key] != other {
		t.Fatalf("relative path must be rejected: %q %v", m.status, m.targets)
	}
}

func TestBackupScreenFlow(t *testing.T) {
	m := newModel(Config{Dest: "/home/david/sessionbridge-backups"})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 20})
	m = next.(model)
	next, _ = m.Update(scanMsg{items: sample().Groups[0].Items, running: map[string][]string{"antigravity": {"Antigravity"}}})
	m = next.(model)

	v := m.View()
	for _, want := range []string{"Back up", "Restore", "▸ [ ] Claude Code · RigNexus", "running: Antigravity", "0 selected"} {
		if !strings.Contains(v, want) {
			t.Fatalf("initial view missing %q:\n%s", want, v)
		}
	}
	m = press(m, "enter", "down", "space") // open project, select first session
	v = m.View()
	if !strings.Contains(v, "[x] Fix migration") || !strings.Contains(v, "▾ [-]") || !strings.Contains(v, "1 selected") {
		t.Fatalf("after selecting one:\n%s", v)
	}
	m = press(m, "b")
	if m.phase != phConfirm || !strings.Contains(m.View(), "Back up 1 sessions") {
		t.Fatalf("confirm screen:\n%s", m.View())
	}
	m = press(m, "n")
	if m.phase != phBrowse {
		t.Fatal("n should return to the list")
	}
}

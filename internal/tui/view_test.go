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

func TestEscFromRestoreListReturnsToArchives(t *testing.T) {
	m := newModel(Config{Dest: t.TempDir()})
	m.width, m.height = 120, 30
	sess := archive.SessionEntry{Key: "claude-code:s1", Profile: "claude-code", Title: "x", Project: "p"}
	m.archive = &archiveInfo{path: "x", m: &archive.Manifest{OS: runtime.GOOS, Sessions: []archive.SessionEntry{sess}}}
	m.restore = pane{tree: NewTree([]Item{{Key: sess.Key, Profile: sess.Profile, Title: "x", Project: "p", Updated: time.Now()}})}
	m.tab, m.phase = tabRestore, phBrowse
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // used to panic: nil tree in clamp()
	if got := next.(model); got.phase != phPickArchive || got.archive != nil {
		t.Fatalf("phase %v archive %v", got.phase, got.archive)
	}
}

func TestBannerSpinnerAndMouseOffset(t *testing.T) {
	m := newModel(Config{Dest: "/x"})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(model)
	next, _ = m.Update(scanMsg{items: sample().Groups[0].Items})
	m = next.(model)
	v := m.View()
	t.Log("\n" + v)
	for _, want := range []string{bridgeArt[0], bridgeArt[2], "SessionBridge", "Windows ⇄ Omarchy", "0 selected", "of "} {
		if !strings.Contains(v, want) {
			t.Fatalf("banner view missing %q", want)
		}
	}
	// the first list row is headerLines() rows down: a click there must toggle the first group
	if m.headerLines() != 6 || len(strings.Split(v, "\n")) > 40 {
		t.Fatalf("header %d rows, view %d rows", m.headerLines(), len(strings.Split(v, "\n")))
	}
	next, _ = m.Update(tea.MouseMsg{X: 1, Y: m.headerLines(), Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(model)
	if keys, _ := m.backup.tree.Selected(); len(keys) == 0 {
		t.Fatal("click on the first row did not select it")
	}
	// short terminals drop the banner
	next, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 20})
	if strings.Contains(next.(model).View(), bridgeArt[2]) {
		t.Fatal("banner shown on a short terminal")
	}

	// working screen animates and a tick advances it; ticks stop once the job is over
	m.phase, m.text, m.failed = phWorking, "working…", false
	f := m.frame
	next, cmd := m.Update(tickMsg{})
	if next.(model).frame != f+1 || cmd == nil || !strings.Contains(next.(model).View(), "Working") {
		t.Fatal("tick did not advance the spinner")
	}
	m.phase = phResult
	if _, cmd := m.Update(tickMsg{}); cmd != nil {
		t.Fatal("tick loop must stop when not working")
	}
	m.failed = true
	if !strings.Contains(m.View(), "✖ Failed") {
		t.Fatal("failed result not labelled")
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

func TestBatchDestPolicyFilterAndSwitchToGUI(t *testing.T) {
	p1 := t.TempDir()
	p2 := t.TempDir()
	m := newModel(Config{Dest: t.TempDir()})
	m.width, m.height = 120, 30
	s1 := archive.SessionEntry{Key: "claude-code:s1", Profile: "claude-code", Title: "One", Project: "projA", ProjectPath: p1}
	s2 := archive.SessionEntry{Key: "claude-code:s2", Profile: "claude-code", Title: "Two", Project: "projA", ProjectPath: p1}
	s3 := archive.SessionEntry{Key: "antigravity:s3", Profile: "antigravity", Title: "Three", Project: "projB", ProjectPath: p2}
	m.archive = &archiveInfo{path: "x", m: &archive.Manifest{OS: runtime.GOOS, Sessions: []archive.SessionEntry{s1, s2, s3}}}
	m.restore = pane{tree: NewTree([]Item{
		{Key: s1.Key, Profile: s1.Profile, Title: s1.Title, Project: s1.Project, ProjectPath: p1},
		{Key: s2.Key, Profile: s2.Profile, Title: s2.Title, Project: s2.Project, ProjectPath: p1},
		{Key: s3.Key, Profile: s3.Profile, Title: s3.Title, Project: s3.Project, ProjectPath: p2},
	})}
	m.tab, m.phase = tabRestore, phBrowse

	// App filter chip "2" isolates claude-code; "0" resets.
	m = press(m, "2")
	if len(m.restore.tree.Lines()) != 1 {
		t.Fatalf("expected 1 group under claude-code filter, got %d", len(m.restore.tree.Lines()))
	}
	m = press(m, "0", "a") // clear filter, select all
	m = press(m, "r")      // open phDest
	if m.phase != phDest || len(m.dest) != 3 {
		t.Fatalf("expected phDest with 3 rows, got phase=%v len=%d", m.phase, len(m.dest))
	}

	// Manually pick folder on row 0, then 'p' applies to s2 (same SourceProject) but not s3.
	target := t.TempDir()
	m.targets[m.dest[0].Key] = target
	m = press(m, "p")
	if m.targets[s2.Key] != target || m.targets[s3.Key] == target {
		t.Fatalf("batch same-project apply unexpected: %+v", m.targets)
	}
	// 'A' applies to all.
	m = press(m, "A")
	if m.targets[s3.Key] != target {
		t.Fatalf("apply-all did not set s3: %+v", m.targets)
	}
	// 'c' cycles conflict policy.
	m = press(m, "c")
	if m.policy != "keep-newer" {
		t.Fatalf("expected keep-newer after c, got %q", m.policy)
	}

	// 'g' switches to Desktop GUI.
	m = press(m, "esc", "g")
	if !m.switchToGUI {
		t.Fatal("expected g to trigger switchToGUI")
	}
}

func TestDeleteSessionDoubleWarningTUI(t *testing.T) {
	m := newModel(Config{Dest: t.TempDir()})
	m.width, m.height = 120, 30
	it := Item{
		Key: "claude-code:s1", Profile: "claude-code", Title: "Refactor auth",
		Project: "api", ProjectPath: "/home/u/api", PrimaryPath: "/home/u/.claude/projects/api/s1.jsonl",
		MessageCount: 14, Updated: time.Now(), Size: 4096,
	}
	m.backup = pane{tree: NewTree([]Item{it})}
	m.tab, m.phase = tabBackup, phBrowse

	// Open project group, move onto session, press 'D' -> Warning 1.
	m = press(m, "enter", "down", "D")
	if m.phase != phDelete1 {
		t.Fatalf("expected phDelete1, got %v", m.phase)
	}
	v1 := m.View()
	if !strings.Contains(v1, "Warning 1 of 2") || !strings.Contains(v1, "Refactor auth") || !strings.Contains(v1, "14") {
		t.Fatalf("missing details in warning 1:\n%s", v1)
	}

	// Cancel from Warning 1 returns to browse.
	m = press(m, "n")
	if m.phase != phBrowse {
		t.Fatalf("expected n to cancel back to phBrowse, got %v", m.phase)
	}

	// Proceed to Warning 2 -> requires typing DELETE.
	m = press(m, "D", "y")
	if m.phase != phDelete2 {
		t.Fatalf("expected phDelete2, got %v", m.phase)
	}
	v2 := m.View()
	if !strings.Contains(v2, "IRREVERSIBLE") || !strings.Contains(v2, "DELETE") {
		t.Fatalf("missing irreversible warning in step 2:\n%s", v2)
	}
	// Wrong input keeps phDelete2 and sets status hint.
	m = press(m, "wrong", "enter")
	if m.phase != phDelete2 || !strings.Contains(m.status, "DELETE") {
		t.Fatalf("expected wrong text to remain on phDelete2, got phase=%v status=%q", m.phase, m.status)
	}
	// Esc cancels safely.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if next.(model).phase != phBrowse {
		t.Fatalf("expected esc to cancel phDelete2, got %v", next.(model).phase)
	}
}

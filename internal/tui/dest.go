package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/restore"
)

// destRow is one selected session on the "where does it go" screen.
type destRow struct {
	Key, Title, App string
	Default         string // folder used if the user picks nothing ("" = none known)
}

func (m model) where(r destRow) string {
	if t := m.targets[r.Key]; t != "" {
		return t
	}
	return r.Default
}

func (m model) sessionByKey() map[string]archive.SessionEntry {
	out := map[string]archive.SessionEntry{}
	for _, s := range m.archive.m.Sessions {
		out[s.Key] = s
	}
	return out
}

// openDest shows every selected session with the project folder it will be restored to.
func (m model) openDest() (tea.Model, tea.Cmd) {
	keys, _ := m.restore.tree.Selected()
	if len(keys) == 0 {
		m.status = "nothing selected"
		return m, nil
	}
	byKey := m.sessionByKey()
	m.dest = nil
	for _, k := range keys {
		s := byKey[k]
		def, _ := restore.DefaultTarget(s, m.archive.m.OS, m.cfg.PathMap)
		m.dest = append(m.dest, destRow{Key: k, Title: s.Title, App: AppName(s.Profile), Default: def})
	}
	if m.dcursor >= len(m.dest) {
		m.dcursor = 0
	}
	m.phase, m.status = phDest, ""
	return m, nil
}

func (m model) keyDest(s string) (tea.Model, tea.Cmd) {
	switch s {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.dcursor > 0 {
			m.dcursor--
		}
	case "down", "j":
		if m.dcursor < len(m.dest)-1 {
			m.dcursor++
		}
	case "enter":
		return m.openPicker()
	case "esc":
		m.phase = phBrowse
	case "r":
		for _, r := range m.dest {
			if m.where(r) == "" {
				m.status = "choose a folder for: " + r.Title
				return m, nil
			}
		}
		return m.planRestore()
	}
	return m, nil
}

// folders lists project folders that exist on this machine (from the Back up tab's scan).
func (m model) knownFolders() []string {
	seen := map[string]bool{}
	var out []string
	if m.backup.tree != nil {
		for _, g := range m.backup.tree.Groups {
			for _, it := range g.Items {
				p := it.ProjectPath
				if p == "" || seen[p] || !filepath.IsAbs(filepath.FromSlash(p)) {
					continue
				}
				seen[p] = true
				if st, err := os.Stat(p); err == nil && st.IsDir() {
					out = append(out, p)
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// picker rows: 0 = type a path, 1 = keep default (if any), then known folders.
func (m model) pickerRows() []string {
	r := m.dest[m.dcursor]
	rows := []string{"Type a path…"}
	if r.Default != "" {
		rows = append(rows, "Default: "+r.Default)
	}
	return append(rows, m.folders...)
}

func (m model) openPicker() (tea.Model, tea.Cmd) {
	if len(m.dest) == 0 {
		return m, nil
	}
	m.folders, m.pcursor, m.phase = m.knownFolders(), 0, phPickDir
	return m, nil
}

func (m model) keyPicker(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	r := m.dest[m.dcursor]
	if m.typing {
		switch k.Type {
		case tea.KeyEsc:
			m.typing = false
		case tea.KeyEnter:
			p := strings.TrimSpace(m.typed)
			if !filepath.IsAbs(p) {
				m.status = "enter a full path, e.g. " + filepath.Join(string(filepath.Separator)+"home", "you", "project")
				return m, nil
			}
			m.targets[r.Key], m.typing, m.phase, m.status = filepath.Clean(p), false, phDest, ""
		case tea.KeyBackspace:
			if rs := []rune(m.typed); len(rs) > 0 {
				m.typed = string(rs[:len(rs)-1])
			}
		case tea.KeyRunes, tea.KeySpace:
			m.typed += string(k.Runes)
		}
		return m, nil
	}
	rows := m.pickerRows()
	switch k.String() {
	case "up", "k":
		if m.pcursor > 0 {
			m.pcursor--
		}
	case "down", "j":
		if m.pcursor < len(rows)-1 {
			m.pcursor++
		}
	case "esc":
		m.phase = phDest
	case "enter":
		switch {
		case m.pcursor == 0:
			m.typing, m.typed = true, m.where(r)
		case r.Default != "" && m.pcursor == 1:
			delete(m.targets, r.Key)
			m.phase = phDest
		default:
			m.targets[r.Key] = rows[m.pcursor]
			m.phase = phDest
		}
	}
	return m, nil
}

func (m model) viewDest() string {
	var b strings.Builder
	b.WriteString("  Where should each conversation go? (project folder on this machine)\n\n")
	h := m.listHeight() - 2
	start := 0
	if m.dcursor >= h {
		start = m.dcursor - h + 1
	}
	for i := start; i < len(m.dest) && i < start+h; i++ {
		r := m.dest[i]
		to := m.where(r)
		mark := ""
		switch {
		case to == "":
			to, mark = "⚠ choose a folder", ""
		case m.targets[r.Key] != "":
			mark = "  (chosen)"
		}
		if to != "⚠ choose a folder" {
			if st, err := os.Stat(to); err != nil || !st.IsDir() {
				mark += "  ⚠ folder does not exist yet"
			}
		}
		row := fmt.Sprintf("  %-15s %s\n      → %s%s", r.App, r.Title, to, mark)
		if i == m.dcursor {
			row = stCursor.Render(row)
		}
		b.WriteString(row + "\n")
	}
	return b.String()
}

func (m model) viewPicker() string {
	r := m.dest[m.dcursor]
	var b strings.Builder
	fmt.Fprintf(&b, "  Folder for %q\n\n", r.Title)
	if m.typing {
		b.WriteString("  path: " + m.typed + "▏\n")
		return b.String()
	}
	rows := m.pickerRows()
	h := m.listHeight() - 2
	start := 0
	if m.pcursor >= h {
		start = m.pcursor - h + 1
	}
	for i := start; i < len(rows) && i < start+h; i++ {
		row := "  " + rows[i]
		if i == m.pcursor {
			row = stCursor.Render(pad(row, m.width-1))
		}
		b.WriteString(row + "\n")
	}
	return b.String()
}

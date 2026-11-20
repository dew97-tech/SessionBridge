// Package tui is sessionbridge's terminal UI: pick sessions with checkboxes, back them up,
// and restore selected sessions from an archive.
package tui

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/restore"
)

// Config is what the UI needs from the CLI config.
type Config struct {
	Dest      string
	Overrides map[string]string
	PathMap   pathmap.Map
}

// Run starts the UI.
func Run(cfg Config) error {
	_, err := tea.NewProgram(newModel(cfg), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

type tab int

const (
	tabBackup tab = iota
	tabRestore
)

type phase int

const (
	phBrowse phase = iota
	phConfirm
	phWorking
	phResult
	phPickArchive
	phDest    // where each selected session goes
	phPickDir // choosing one session's folder
)

type pane struct {
	tree           *Tree
	cursor, offset int
}

type archiveInfo struct {
	path     string
	m        *archive.Manifest
	size     int64
	sessions int
}

type model struct {
	cfg           Config
	tab           tab
	phase         phase
	backup        pane
	restore       pane
	filtering     bool
	width, height int
	running       map[string][]string // profile -> processes
	status        string
	text          string // confirm / result body
	archives      []archiveInfo
	acursor       int
	archive       *archiveInfo
	scanning      bool
	leftovers     string            // quarantine folders from earlier restores, summarised
	dest          []destRow         // phDest rows
	dcursor       int               //
	targets       map[string]string // session key -> chosen folder
	folders       []string          // phPickDir candidates
	pcursor       int               //
	typing        bool              // typing a path in phPickDir
	typed         string            //
	frame         int               // spinner frame while phWorking
	started       time.Time         // when the current job began
	failed        bool              // the last result is an error
}

// ---- messages

type scanMsg struct {
	items   []Item
	running map[string][]string
	err     error
}
type archivesMsg struct {
	list      []archiveInfo
	leftovers string
}
type doneMsg struct {
	text string
	err  error
	next phase
}

func newModel(cfg Config) model {
	return model{cfg: cfg, scanning: true, width: 100, height: 30, targets: map[string]string{}}
}

func (m model) Init() tea.Cmd { return m.scan() }

func (m model) scan() tea.Cmd {
	return func() tea.Msg {
		procs, _ := proc.List()
		running := map[string][]string{}
		for _, p := range profile.All() {
			if b := profile.BusyProcs(p, procs); len(b) > 0 {
				running[p.Name] = b
			}
		}
		ss, err := catalog.Scan(catalog.Options{Overrides: m.cfg.Overrides, Procs: procs})
		items := make([]Item, 0, len(ss))
		for _, s := range ss {
			items = append(items, Item{Key: s.Key, Profile: s.Profile, Title: s.Title, Project: s.Project, ProjectPath: s.ProjectPath, Format: s.Format, Updated: s.Updated, Size: s.Size})
		}
		return scanMsg{items, running, err}
	}
}

func (m model) loadArchives() tea.Cmd {
	return func() tea.Msg {
		var paths []string
		for _, pat := range []string{"*" + archive.Ext, filepath.Join("pre-restore", "*"+archive.Ext), filepath.Join("*", "*"+archive.Ext)} {
			p, _ := filepath.Glob(filepath.Join(m.cfg.Dest, pat))
			paths = append(paths, p...)
		}
		seen := map[string]bool{}
		var out []archiveInfo
		for _, p := range paths {
			if seen[p] {
				continue
			}
			seen[p] = true
			mf, err := archive.ReadManifest(p)
			if err != nil {
				continue
			}
			st, _ := os.Stat(p)
			out = append(out, archiveInfo{path: p, m: mf, size: st.Size(), sessions: len(mf.Sessions)})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].m.CreatedUTC.After(out[j].m.CreatedUTC) })
		var left string
		if l := restore.Leftovers(m.cfg.Overrides); len(l) > 0 {
			var size int64
			for _, d := range l {
				filepath.WalkDir(d, func(_ string, e os.DirEntry, err error) error {
					if err == nil && !e.IsDir() {
						if st, err := e.Info(); err == nil {
							size += st.Size()
						}
					}
					return nil
				})
			}
			left = fmt.Sprintf("%d folders of files replaced by earlier restores (%s); `sessionbridge list` shows where", len(l), human(size))
		}
		return archivesMsg{out, left}
	}
}

func (m *model) pane() *pane {
	if m.tab == tabRestore {
		return &m.restore
	}
	return &m.backup
}

func (m model) listHeight() int {
	h := m.height - m.headerLines() - 3 // header above; status, help and a spare line below
	if h < 3 {
		h = 3
	}
	return h
}

// ---- update

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case scanMsg:
		m.scanning = false
		m.running = msg.running
		if msg.err != nil {
			m.status = "scan error: " + msg.err.Error()
		}
		old := m.backup.tree
		m.backup.tree = NewTree(msg.items)
		if old != nil { // keep selection and open groups across rescans
			m.backup.tree.Sel = old.Sel
			open := map[string]bool{}
			for _, g := range old.Groups {
				open[g.Label] = g.Open
			}
			for _, g := range m.backup.tree.Groups {
				g.Open = open[g.Label]
			}
		}
		return m, nil
	case archivesMsg:
		m.archives, m.leftovers = msg.list, msg.leftovers
		m.acursor = 0
		return m, nil
	case tickMsg:
		if m.phase == phWorking { // the loop ends by itself when the job does
			m.frame++
			return m, tick()
		}
		return m, nil
	case doneMsg:
		m.text, m.phase, m.failed = msg.text, msg.next, msg.err != nil
		if msg.err != nil {
			m.text = strings.TrimSpace(msg.text + "\n\nERROR: " + msg.err.Error())
			m.phase = phResult
		}
		return m, nil
	case tea.MouseMsg:
		return m.mouse(msg)
	case tea.KeyMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m model) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	if s == "ctrl+c" {
		return m, tea.Quit
	}
	if m.filtering {
		p := m.pane()
		switch k.Type {
		case tea.KeyEsc:
			p.tree.Filter, m.filtering = "", false
		case tea.KeyEnter:
			m.filtering = false
		case tea.KeyBackspace:
			if r := []rune(p.tree.Filter); len(r) > 0 {
				p.tree.Filter = string(r[:len(r)-1])
			}
		case tea.KeyRunes, tea.KeySpace:
			p.tree.Filter += string(k.Runes)
		}
		p.cursor, p.offset = 0, 0
		return m, nil
	}
	switch m.phase {
	case phConfirm:
		switch s {
		case "y", "Y":
			m.phase, m.text, m.started = phWorking, "working…", time.Now()
			return m, tea.Batch(m.apply(), tick())
		case "n", "N", "esc", "q":
			m.phase = phBrowse
		}
		return m, nil
	case phWorking:
		return m, nil
	case phResult:
		m.phase = phBrowse
		if m.tab == tabRestore && m.archive == nil {
			m.phase = phPickArchive
		}
		return m, m.scan()
	case phPickArchive:
		return m.keyArchives(s)
	case phDest:
		return m.keyDest(s)
	case phPickDir:
		return m.keyPicker(k)
	}

	p := m.pane()
	if p.tree == nil {
		if s == "q" {
			return m, tea.Quit
		}
		if s == "tab" {
			return m.switchTab()
		}
		return m, nil
	}
	lines := p.tree.Lines()
	switch s {
	case "q":
		return m, tea.Quit
	case "tab":
		return m.switchTab()
	case "up", "k":
		p.cursor--
	case "down", "j":
		p.cursor++
	case "pgup":
		p.cursor -= m.listHeight()
	case "pgdown":
		p.cursor += m.listHeight()
	case "home", "g":
		p.cursor = 0
	case "end", "G":
		p.cursor = len(lines) - 1
	case " ", "x":
		if p.cursor < len(lines) {
			p.tree.Toggle(lines[p.cursor])
		}
	case "a":
		p.tree.ToggleAll()
	case "enter", "right", "l", "left", "h":
		if p.cursor < len(lines) {
			l := lines[p.cursor]
			g := p.tree.Groups[l.Group]
			switch {
			case l.Item >= 0 && (s == "left" || s == "h"):
				g.Open = false
				for i, ln := range p.tree.Lines() {
					if ln.Group == l.Group && ln.Item == -1 {
						p.cursor = i
					}
				}
			case l.Item == -1 && s == "enter":
				g.Open = !g.Open
			case l.Item == -1:
				g.Open = s == "right" || s == "l"
			case s == "enter":
				p.tree.Toggle(l)
			}
		}
	case "/":
		m.filtering = true
	case "esc":
		if p.tree.Filter != "" {
			p.tree.Filter = ""
		} else if m.tab == tabRestore {
			m.archive, m.phase, m.restore = nil, phPickArchive, pane{}
			return m, nil // the pane has no tree now; clamp() below would dereference it
		}
	case "b":
		if m.tab == tabBackup {
			return m.confirmBackup()
		}
	case "r":
		if m.tab == tabRestore {
			return m.openDest()
		}
		if !m.scanning {
			m.scanning = true
			return m, m.scan()
		}
	}
	m.clamp()
	return m, nil
}

func (m model) keyArchives(s string) (tea.Model, tea.Cmd) {
	switch s {
	case "q":
		return m, tea.Quit
	case "tab":
		return m.switchTab()
	case "up", "k":
		if m.acursor > 0 {
			m.acursor--
		}
	case "down", "j":
		if m.acursor < len(m.archives)-1 {
			m.acursor++
		}
	case "enter":
		if m.acursor < len(m.archives) {
			a := m.archives[m.acursor]
			if a.sessions == 0 {
				m.status = "this archive has no session index (made before session support); use `sessionbridge restore` on the command line"
				return m, nil
			}
			var items []Item
			for _, s := range a.m.Sessions {
				items = append(items, Item{Key: s.Key, Profile: s.Profile, Title: s.Title, Project: s.Project, Format: s.Format, Updated: s.Updated, Size: s.Size})
			}
			m.archive, m.restore, m.phase, m.status = &a, pane{tree: NewTree(items)}, phBrowse, ""
			m.targets = map[string]string{} // folder choices belong to one archive
		}
	}
	return m, nil
}

func (m model) switchTab() (tea.Model, tea.Cmd) {
	m.filtering, m.status = false, ""
	if m.tab == tabBackup {
		m.tab = tabRestore
		if m.archive == nil {
			m.phase = phPickArchive
			return m, m.loadArchives()
		}
		m.phase = phBrowse
		return m, nil
	}
	m.tab, m.phase = tabBackup, phBrowse
	return m, nil
}

func (m model) mouse(e tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.phase != phBrowse || m.filtering {
		return m, nil
	}
	p := m.pane()
	if p.tree == nil {
		return m, nil
	}
	switch e.Button {
	case tea.MouseButtonWheelUp:
		p.cursor--
	case tea.MouseButtonWheelDown:
		p.cursor++
	case tea.MouseButtonLeft:
		if e.Action != tea.MouseActionPress {
			return m, nil
		}
		row := e.Y - m.headerLines() + p.offset
		lines := p.tree.Lines()
		if row >= 0 && row < len(lines) {
			p.cursor = row
			l := lines[row]
			if l.Item == -1 && e.X > 4 { // click on a group name opens it; on its box selects it
				p.tree.Groups[l.Group].Open = !p.tree.Groups[l.Group].Open
			} else {
				p.tree.Toggle(l)
			}
		}
	}
	m.clamp()
	return m, nil
}

func (m *model) clamp() {
	p := m.pane()
	n := len(p.tree.Lines())
	if p.cursor >= n {
		p.cursor = n - 1
	}
	if p.cursor < 0 {
		p.cursor = 0
	}
	h := m.listHeight()
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+h {
		p.offset = p.cursor - h + 1
	}
}

// ---- actions

func (m model) confirmBackup() (tea.Model, tea.Cmd) {
	keys, size := m.backup.tree.Selected()
	if len(keys) == 0 {
		m.status = "nothing selected: space toggles a session, space on a project row selects the whole project"
		return m, nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Back up %d sessions (%s) to\n  %s\n", len(keys), human(size), m.cfg.Dest)
	if len(m.running) > 0 {
		b.WriteString("\nRunning apps (their databases are snapshotted live, which is safe):\n")
		for _, n := range sortedKeys(m.running) {
			fmt.Fprintf(&b, "  %s\n", AppName(n))
		}
	}
	b.WriteString("\nSecrets are never written to archives. Proceed? [y/n]")
	m.text, m.phase = b.String(), phConfirm
	return m, nil
}

func (m model) planRestore() (tea.Model, tea.Cmd) {
	keys, _ := m.restore.tree.Selected()
	if len(keys) == 0 {
		m.status = "nothing selected"
		return m, nil
	}
	arch, dest, ov, pm, tg := m.archive.path, m.cfg.Dest, m.cfg.Overrides, m.cfg.PathMap, maps.Clone(m.targets)
	m.phase, m.text, m.started = phWorking, "checking…", time.Now()
	return m, tea.Batch(tick(), func() tea.Msg {
		var buf bytes.Buffer
		_, err := restore.Run(restore.Options{Archive: arch, Sessions: keys, Targets: tg, SafetyDest: filepath.Join(dest, "pre-restore"), Overrides: ov, PathMap: pm, Log: &buf})
		if err != nil {
			return doneMsg{text: buf.String(), err: err}
		}
		text := strings.Replace(buf.String(), "dry run: nothing changed. Re-run with --yes to apply.", "", 1)
		return doneMsg{text: strings.TrimSpace(text) + "\n\nReplaced files are kept aside, never deleted.\nRestore these sessions? [y/n]", next: phConfirm}
	})
}

func (m model) apply() tea.Cmd {
	dest, ov := m.cfg.Dest, m.cfg.Overrides
	if m.tab == tabBackup {
		keys, _ := m.backup.tree.Selected()
		return func() tea.Msg {
			var buf bytes.Buffer
			out, mf, err := backup.Run(backup.Options{Sessions: keys, Dest: dest, Overrides: ov, Log: &buf})
			if err != nil {
				return doneMsg{text: buf.String(), err: err}
			}
			st, _ := os.Stat(out)
			return doneMsg{text: fmt.Sprintf("%s\nBacked up %d sessions (%d files, %s compressed):\n  %s\n\nPress any key.", buf.String(), len(mf.Sessions), len(mf.Files), human(st.Size()), out), next: phResult}
		}
	}
	keys, _ := m.restore.tree.Selected()
	arch, pm, tg := m.archive.path, m.cfg.PathMap, maps.Clone(m.targets)
	return func() tea.Msg {
		var buf bytes.Buffer
		_, err := restore.Run(restore.Options{Archive: arch, Sessions: keys, Targets: tg, Yes: true, SafetyDest: filepath.Join(dest, "pre-restore"), Overrides: ov, PathMap: pm, Log: &buf})
		return doneMsg{text: buf.String() + "\nPress any key.", err: err, next: phResult}
	}
}

// ---- view

var (
	stTitle  = lipgloss.NewStyle().Bold(true)
	stTabOn  = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	stTabOff = lipgloss.NewStyle().Faint(true).Padding(0, 1)
	stCursor = lipgloss.NewStyle().Reverse(true)
	stGroup  = lipgloss.NewStyle().Bold(true)
	stDim    = lipgloss.NewStyle().Faint(true)
	stWarn   = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	stHelp   = lipgloss.NewStyle().Faint(true)
	stBox    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
)

func (m model) View() string {
	var b strings.Builder
	banner := m.height >= bannerMinHeight
	if banner {
		b.WriteString(m.banner())
	}
	tabs := []string{" Back up ", " Restore "}
	for i, t := range tabs {
		if tab(i) == m.tab {
			b.WriteString(stTabOn.Render(t))
		} else {
			b.WriteString(stTabOff.Render(t))
		}
	}
	if banner {
		b.WriteString("  " + stDim.Render(m.cfg.Dest) + "\n")
	} else {
		b.WriteString("  " + stTitle.Render("SessionBridge") + stDim.Render(" — "+m.cfg.Dest) + "\n")
	}
	b.WriteString(m.warnLine() + "\n\n")

	switch {
	case m.phase == phConfirm || m.phase == phWorking || m.phase == phResult:
		w := m.width - 4
		if w < 40 {
			w = 40
		}
		title, col, body := "? Confirm", "214", m.text
		switch {
		case m.phase == phWorking:
			title, col, body = "Working", "110", m.working()
		case m.phase == phResult && m.failed:
			title, col = "✖ Failed", "203"
		case m.phase == phResult:
			title, col = "✔ Done", "78"
		}
		head := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(col)).Render(title)
		b.WriteString(stBox.BorderForeground(lipgloss.Color(col)).Width(w).Render(head + "\n\n" + body))
		return b.String()
	case m.phase == phDest:
		b.WriteString(m.viewDest())
	case m.phase == phPickDir:
		b.WriteString(m.viewPicker())
	case m.tab == tabRestore && m.phase == phPickArchive:
		b.WriteString(m.viewArchives())
	case m.pane().tree == nil:
		b.WriteString("  scanning sessions…\n")
	default:
		b.WriteString(m.viewTree())
	}
	b.WriteString("\n" + m.footer())
	return b.String()
}

func (m model) warnLine() string {
	if m.tab == tabRestore {
		if m.archive != nil {
			return stDim.Render(fmt.Sprintf("archive: %s  (%s/%s, %s)", filepath.Base(m.archive.path), m.archive.m.Host, m.archive.m.OS, m.archive.m.CreatedUTC.Local().Format("2006-01-02 15:04")))
		}
		return stDim.Render("choose an archive")
	}
	if len(m.running) == 0 {
		return stOK.Render("● all apps closed")
	}
	var names []string
	for _, n := range sortedKeys(m.running) {
		names = append(names, AppName(n))
	}
	return stWarn.Render("● running: " + strings.Join(names, ", ") + " (backup is still safe; restore needs them closed)")
}

func (m model) viewTree() string {
	p := m.pane()
	lines := p.tree.Lines()
	if len(lines) == 0 {
		if p.tree.Filter != "" {
			return emptyArt("no sessions match the filter", "esc clears it")
		}
		return emptyArt("no sessions found", "open an app once, then press r to rescan")
	}
	h := m.listHeight()
	var b strings.Builder
	for i := p.offset; i < len(lines) && i < p.offset+h; i++ {
		b.WriteString(m.renderLine(p.tree, lines[i], i == p.cursor) + "\n")
	}
	for i := len(lines) - p.offset; i < h; i++ {
		b.WriteString("\n")
	}
	return b.String()
}

// renderLine draws one row; the cursor row is plain text in reverse video, others are coloured.
func (m model) renderLine(t *Tree, l Line, cur bool) string {
	w := m.width
	if w < 60 {
		w = 60
	}
	g := t.Groups[l.Group]
	if l.Item == -1 {
		arrow := "▸"
		if g.Open || t.Filter != "" {
			arrow = "▾"
		}
		right := fmt.Sprintf("%3d  %9s", len(t.Visible(l.Group)), human(g.GroupSize()))
		left := fmt.Sprintf("%s [%s] %s", arrow, t.State(l.Group), g.Label)
		plain := pad(left, w-len(right)-1)
		if cur {
			return stCursor.Render(plain + " " + right)
		}
		return paintGroup(plain) + " " + stDim.Render(right)
	}
	it := g.Items[l.Item]
	box := " "
	if t.Sel[it.Key] {
		box = "x"
	}
	tag := ""
	if it.Format == "pb" {
		tag = " (.pb)"
	}
	right := fmt.Sprintf("%s  %9s", it.Updated.Local().Format("2006-01-02 15:04"), human(it.Size))
	left := fmt.Sprintf("    [%s] %s%s", box, it.Title, tag)
	plain := pad(left, w-len(right)-1)
	if cur {
		return stCursor.Render(plain + " " + right)
	}
	return paintBox(plain) + " " + stDim.Render(right)
}

func (m model) viewArchives() string {
	if len(m.archives) == 0 {
		return emptyArt("no archives yet in "+m.cfg.Dest, "press tab, select sessions, then b to back up")
	}
	var b strings.Builder
	h := m.listHeight()
	start := 0
	if m.acursor >= h {
		start = m.acursor - h + 1
	}
	for i := start; i < len(m.archives) && i < start+h; i++ {
		a := m.archives[i]
		kind := "full"
		if a.m.Partial {
			kind = "selected"
		}
		rel, _ := filepath.Rel(m.cfg.Dest, a.path)
		row := fmt.Sprintf("  %s  %-9s %4d sessions  %9s  %s/%s  %s", a.m.CreatedUTC.Local().Format("2006-01-02 15:04"), kind, a.sessions, human(a.size), a.m.Host, a.m.OS, rel)
		if i == m.acursor {
			row = stCursor.Render(pad(row, m.width-1))
		} else if a.m.Partial {
			row = strings.Replace(row, kind, appStyle("Antigravity").Render(kind), 1)
		} else {
			row = strings.Replace(row, kind, stOn.Render(kind), 1)
		}
		b.WriteString(row + "\n")
	}
	if m.leftovers != "" {
		b.WriteString("\n  " + stDim.Render(m.leftovers) + "\n")
	}
	return b.String()
}

func (m model) footer() string {
	var status string
	if m.filtering {
		status = "filter: " + m.pane().tree.Filter + "▏  (enter keep · esc clear)"
	} else if m.status != "" {
		status = stWarn.Render(m.status)
	} else if m.tab == tabBackup && m.backup.tree != nil {
		keys, size := m.backup.tree.Selected()
		status = fmt.Sprintf("%s %d selected · %s of %s", meter(size, m.backup.tree.Total()), len(keys), human(size), human(m.backup.tree.Total()))
		if m.backup.tree.Filter != "" {
			status += "   filter: " + m.backup.tree.Filter
		}
	} else if m.tab == tabRestore && m.restore.tree != nil {
		keys, size := m.restore.tree.Selected()
		status = fmt.Sprintf("%s %d selected · %s of %s", meter(size, m.restore.tree.Total()), len(keys), human(size), human(m.restore.tree.Total()))
	}
	help := "space select · enter open/close · a all · / filter · b back up · r rescan · tab restore · q quit"
	if m.tab == tabRestore {
		help = "space select · enter open/close · a all · / filter · r restore selected · esc archives · tab back up · q quit"
		switch m.phase {
		case phPickArchive:
			help = "↑/↓ choose · enter open archive · tab back up · q quit"
		case phDest:
			help = "↑/↓ move · enter change folder · r continue to restore · esc back to sessions"
		case phPickDir:
			help = "↑/↓ choose · enter use this folder · esc cancel"
			if m.typing {
				help = "type a full path · enter use it · esc cancel"
			}
		}
	}
	return status + "\n" + helpChips(help)
}

// ---- helpers

func pad(s string, w int) string {
	r := []rune(s)
	if w < 1 {
		w = 1
	}
	if lipgloss.Width(s) > w {
		for lipgloss.Width(string(r)) > w-1 && len(r) > 0 {
			r = r[:len(r)-1]
		}
		return string(r) + "…"
	}
	return s + strings.Repeat(" ", w-lipgloss.Width(s))
}

func human(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d B", n)
}

func sortedKeys(m map[string][]string) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	sort.Strings(k)
	return k
}

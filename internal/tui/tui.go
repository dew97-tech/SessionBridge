// Package tui is sessionbridge's terminal UI: pick sessions with checkboxes, back them up,
// restore selected sessions, inspect history/rollback, and manage paths & your server sync.
package tui

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sessionbridge/internal/app"
	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/proc"
	"sessionbridge/internal/profile"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/restore"
)

// Config is what the UI needs when launched standalone (or in tests).
type Config struct {
	Dest      string
	Overrides map[string]string
	PathMap   pathmap.Map
}

// Result reports how the TUI exited (including switching to Desktop GUI).
type Result struct {
	SwitchToGUI bool
}

// Run starts the standalone TUI.
func Run(cfg Config) error {
	_, err := tea.NewProgram(newModel(cfg), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}

// RunWithService starts the TUI wired to the shared app.Service.
func RunWithService(svc *app.Service) (Result, error) {
	m := newModelWithService(svc)
	final, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	if err != nil {
		return Result{}, err
	}
	if fm, ok := final.(model); ok {
		return Result{SwitchToGUI: fm.switchToGUI}, nil
	}
	return Result{}, nil
}

type tab int

const (
	tabBackup tab = iota
	tabRestore
	tabHistory
	tabSettings
)

type phase int

const (
	phBrowse phase = iota
	phConfirm
	phWorking
	phResult
	phPickArchive
	phDest     // where each selected session goes
	phPickDir  // choosing one session's folder
	phWaitApps // waiting for running apps to close before restore
	phEditDest // editing backup destination path
	phDelete1  // first delete warning
	phDelete2  // second irreversible delete confirmation (type DELETE)
)

type pane struct {
	tree           *Tree
	cursor, offset int
}

type archiveInfo struct {
	path      string
	m         *archive.Manifest
	size      int64
	sessions  int
	verified  bool
	isRemote  bool
	remoteName string
	encrypted bool
}

type model struct {
	svc              *app.Service
	cfg              Config
	tab              tab
	phase            phase
	backup           pane
	restore          pane
	filtering        bool
	width, height    int
	running          map[string][]string // profile -> processes
	status           string
	text             string // confirm / result body
	boxOffset        int    // scroll offset for phConfirm / phResult
	archives         []archiveInfo
	acursor          int
	archive          *archiveInfo
	remoteArchives   bool
	plainOK          string
	scanning         bool
	leftovers        string            // quarantine folders from earlier restores, summarised
	dest             []destRow         // phDest rows
	dcursor          int               //
	targets          map[string]string // session key -> chosen folder
	folders          []string          // phPickDir candidates
	pcursor          int               //
	typing           bool              // typing a path in phPickDir
	editingDest      bool              // typing backup dest
	typed            string            //
	frame            int               // spinner frame while phWorking
	started          time.Time         // when the current job began
	failed           bool              // the last result is an error
	policy           string            // conflict policy
	wholeProfiles    bool              // backup mode toggle: sessions vs whole profiles
	uploadAfter      bool              // backup + upload to your server
	switchToGUI      bool
	history          []config.HistoryEntry
	hcursor          int
	settingsProfiles []app.ProfileInfo
	osInfo           app.OSDetails
	pendingOp        string // "", "rollback", "clean"
	pendingTarget    string
	progCh           chan progress.Event
	progEv           progress.Event
	delTarget        *Item
	delInput         string
}

// ---- messages

type scanMsg struct {
	items   []Item
	running map[string][]string
	err     error
}
type procPollMsg struct {
	running map[string][]string
}
type archivesMsg struct {
	list      []archiveInfo
	leftovers string
	err       error
}
type progMsg progress.Event
type doneMsg struct {
	text string
	err  error
	next phase
	arch *archiveInfo
}

func newModel(cfg Config) model {
	return model{cfg: cfg, scanning: true, width: 100, height: 30, targets: map[string]string{}, policy: restore.PolicySmart}
}

func newModelWithService(svc *app.Service) model {
	c := svc.Config()
	return model{
		svc:      svc,
		cfg:      Config{Dest: c.Dest, Overrides: c.Overrides, PathMap: c.PathMap},
		scanning: true,
		width:    100,
		height:   30,
		targets:  map[string]string{},
		policy:   c.EffectiveConflict(),
		osInfo:   svc.OSInfo(),
	}
}

func (m model) effectivePolicy() string {
	if m.policy == "" {
		return restore.PolicySmart
	}
	return m.policy
}

func nextPolicy(cur string) string {
	order := []string{restore.PolicySmart, restore.PolicyKeepNewer, restore.PolicyKeepRicher, restore.PolicySkipExisting, restore.PolicyPreferArchive}
	for i, p := range order {
		if p == cur {
			return order[(i+1)%len(order)]
		}
	}
	return restore.PolicySmart
}

func (m model) Init() tea.Cmd { return tea.Batch(m.scan(), procPollTick()) }

type procPollTickMsg time.Time

func procPollTick() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return procPollTickMsg(t) })
}

func (m model) pollProcs() tea.Cmd {
	return func() tea.Msg {
		procs, _ := proc.List()
		running := map[string][]string{}
		for _, p := range profile.All() {
			if b := profile.BusyProcs(p, procs); len(b) > 0 {
				running[p.Name] = b
			}
		}
		return procPollMsg{running: running}
	}
}

func waitProg(ch <-chan progress.Event) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return progMsg(ev)
	}
}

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
			items = append(items, Item{
				Key: s.Key, Profile: s.Profile, Title: s.Title, Project: s.Project,
				ProjectPath: s.ProjectPath, PrimaryPath: s.PrimaryPath, MessageCount: s.MessageCount,
				Format: s.Format, Updated: s.Updated, Size: s.Size,
			})
		}
		return scanMsg{items, running, err}
	}
}

func (m model) loadArchives() tea.Cmd {
	return func() tea.Msg {
		var out []archiveInfo
		if m.remoteArchives && m.svc != nil {
			ctx, cancel := context.WithTimeout(context.Background(), m.svc.StatusTimeout())
			defer cancel()
			list, err := m.svc.RemoteList(ctx)
			if err != nil {
				return archivesMsg{err: err}
			}
			for _, ra := range list {
				sessions := 0
				if ra.Manifest != nil {
					sessions = len(ra.Manifest.Sessions)
				}
				out = append(out, archiveInfo{
					remoteName: ra.Name,
					m:          ra.Manifest,
					size:       ra.Size,
					sessions:   sessions,
					isRemote:   true,
					encrypted:  ra.Encrypted,
				})
			}
			return archivesMsg{list: out}
		}

		if m.svc != nil {
			list, err := m.svc.ListLocalArchives(m.cfg.Dest)
			if err != nil {
				return archivesMsg{err: err}
			}
			for _, la := range list {
				out = append(out, archiveInfo{
					path:     la.Path,
					m:        la.Manifest,
					size:     la.Size,
					sessions: la.Sessions,
					verified: la.Verified,
				})
			}
		} else {
			var paths []string
			for _, pat := range []string{"*" + archive.Ext, filepath.Join("pre-restore", "*"+archive.Ext), filepath.Join("*", "*"+archive.Ext)} {
				p, _ := filepath.Glob(filepath.Join(m.cfg.Dest, pat))
				paths = append(paths, p...)
			}
			seen := map[string]bool{}
			for _, p := range paths {
				if seen[p] {
					continue
				}
				seen[p] = true
				mf, _, err := archive.ReadSidecarOrManifest(p)
				if err != nil {
					continue
				}
				st, _ := os.Stat(p)
				out = append(out, archiveInfo{path: p, m: mf, size: st.Size(), sessions: len(mf.Sessions)})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].m.CreatedUTC.After(out[j].m.CreatedUTC) })
		}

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
			left = fmt.Sprintf("%d quarantine folder(s) from earlier restores (%s)", len(l), human(size))
		}
		return archivesMsg{list: out, leftovers: left}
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
		if old != nil { // keep selection, filter, sort, and open groups across rescans
			m.backup.tree.Sel = old.Sel
			m.backup.tree.ProfileFilter = old.ProfileFilter
			m.backup.tree.SortMode = old.SortMode
			m.backup.tree.Resort()
			open := map[string]bool{}
			for _, g := range old.Groups {
				open[g.Label] = g.Open
			}
			for _, g := range m.backup.tree.Groups {
				g.Open = open[g.Label]
			}
		}
		return m, nil
	case procPollTickMsg:
		if m.tab == tabRestore || m.phase == phWaitApps {
			return m, tea.Batch(m.pollProcs(), procPollTick())
		}
		return m, procPollTick()
	case procPollMsg:
		m.running = msg.running
		if m.phase == phWaitApps && len(m.running) == 0 {
			return m.planRestore()
		}
		return m, nil
	case archivesMsg:
		m.archives, m.leftovers = msg.list, msg.leftovers
		if msg.err != nil {
			m.status = "could not open the backup: " + msg.err.Error()
		}
		m.acursor = 0
		return m, nil
	case historyLoadedMsg:
		m.history = msg.entries
		if msg.err != nil {
			m.status = "history error: " + msg.err.Error()
		}
		return m, nil
	case settingsDataMsg:
		m.settingsProfiles = msg.profiles
		if msg.osInfo.OS != "" {
			m.osInfo = msg.osInfo
		}
		return m, nil
	case progMsg:
		m.progEv = progress.Event(msg)
		if m.phase == phWorking && m.progCh != nil {
			return m, waitProg(m.progCh)
		}
		return m, nil
	case tickMsg:
		if m.phase == phWorking { // the loop ends by itself when the job does
			m.frame++
			return m, tick()
		}
		return m, nil
	case doneMsg:
		if m.progCh != nil {
			m.progCh = nil
		}
		m.progEv = progress.Event{}
		m.text, m.phase, m.failed, m.boxOffset = msg.text, msg.next, msg.err != nil, 0
		if msg.arch != nil {
			m.archive = msg.arch
			var items []Item
			for _, s := range msg.arch.m.Sessions {
				items = append(items, Item{Key: s.Key, Profile: s.Profile, Title: s.Title, Project: s.Project, ProjectPath: s.ProjectPath, Format: s.Format, Updated: s.Updated, Size: s.Size})
			}
			m.restore = pane{tree: NewTree(items)}
			m.targets = map[string]string{}
			m.phase = phBrowse
			return m, nil
		}
		if msg.err != nil {
			fe := app.FriendlyError(msg.err)
			body := fe.Summary
			if fe.Hint != "" {
				body += "\n\nHint: " + fe.Hint
			}
			if fe.Detail != "" && fe.Detail != fe.Summary {
				body += "\n\nDetail: " + fe.Detail
			}
			if strings.TrimSpace(msg.text) != "" {
				body = strings.TrimSpace(msg.text) + "\n\nERROR: " + body
			}
			m.text = body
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
	if m.phase == phEditDest && m.editingDest {
		return m.keyEditDest(k)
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
		case "up", "k":
			if m.boxOffset > 0 {
				m.boxOffset--
			}
		case "down", "j":
			m.boxOffset++
		case "pgup":
			m.boxOffset -= 8
			if m.boxOffset < 0 {
				m.boxOffset = 0
			}
		case "pgdown":
			m.boxOffset += 8
		case "c":
			if m.tab == tabRestore && m.pendingOp == "" {
				m.policy = nextPolicy(m.policy)
				return m.planRestore()
			}
		case "y", "Y":
			m.phase, m.text, m.started, m.boxOffset = phWorking, "working…", time.Now(), 0
			ch := make(chan progress.Event, 32)
			m.progCh = ch
			return m, tea.Batch(m.apply(ch), tick(), waitProg(ch))
		case "n", "N", "esc", "q":
			m.pendingOp, m.pendingTarget = "", ""
			m.phase = phBrowse
		}
		return m, nil
	case phWorking:
		return m, nil
	case phWaitApps:
		switch s {
		case "esc", "q":
			m.phase = phDest
		case "r", "enter":
			return m.planRestore()
		}
		return m, nil
	case phResult:
		switch s {
		case "up", "k":
			if m.boxOffset > 0 {
				m.boxOffset--
			}
			return m, nil
		case "down", "j":
			m.boxOffset++
			return m, nil
		case "pgup":
			m.boxOffset -= 8
			if m.boxOffset < 0 {
				m.boxOffset = 0
			}
			return m, nil
		case "pgdown":
			m.boxOffset += 8
			return m, nil
		}
		m.pendingOp, m.pendingTarget = "", ""
		m.phase = phBrowse
		if m.tab == tabRestore && m.archive == nil {
			m.phase = phPickArchive
			return m, tea.Batch(m.scan(), m.loadArchives())
		}
		if m.tab == tabHistory {
			return m, m.loadHistory()
		}
		return m, m.scan()
	case phPickArchive:
		return m.keyArchives(s)
	case phDest:
		return m.keyDest(s)
	case phPickDir:
		return m.keyPicker(k)
	case phDelete1:
		switch s {
		case "y", "Y", "enter":
			m.delInput = ""
			m.phase = phDelete2
		case "n", "N", "esc", "q":
			m.delTarget = nil
			m.phase = phBrowse
		}
		return m, nil
	case phDelete2:
		switch k.Type {
		case tea.KeyEsc:
			m.delTarget, m.delInput = nil, ""
			m.phase = phBrowse
		case tea.KeyBackspace:
			if rs := []rune(m.delInput); len(rs) > 0 {
				m.delInput = string(rs[:len(rs)-1])
			}
		case tea.KeyEnter:
			if strings.TrimSpace(m.delInput) != "DELETE" {
				m.status = "type DELETE in all caps to confirm permanent deletion (esc cancels)"
				return m, nil
			}
			return m.executeDelete()
		case tea.KeyRunes, tea.KeySpace:
			m.delInput += string(k.Runes)
		}
		return m, nil
	}

	if m.tab == tabHistory {
		return m.keyHistory(s)
	}
	if m.tab == tabSettings {
		return m.keySettings(s)
	}

	p := m.pane()
	if p.tree == nil {
		switch s {
		case "q":
			return m, tea.Quit
		case "g":
			m.switchToGUI = true
			return m, tea.Quit
		case "tab":
			return m.switchTab(1)
		case "shift+tab":
			return m.switchTab(-1)
		}
		return m, nil
	}
	lines := p.tree.Lines()
	switch s {
	case "q":
		return m, tea.Quit
	case "g":
		m.switchToGUI = true
		return m, tea.Quit
	case "tab":
		return m.switchTab(1)
	case "shift+tab":
		return m.switchTab(-1)
	case "up", "k":
		p.cursor--
	case "down", "j":
		p.cursor++
	case "pgup":
		p.cursor -= m.listHeight()
	case "pgdown":
		p.cursor += m.listHeight()
	case "home":
		p.cursor = 0
	case "end", "G":
		p.cursor = len(lines) - 1
	case " ", "x":
		if p.cursor < len(lines) {
			p.tree.Toggle(lines[p.cursor])
		}
	case "a":
		p.tree.ToggleAll()
	case "0", "1", "2", "3", "4", "5":
		p.tree.ProfileFilter = profileFilterByKey(s)
		p.cursor, p.offset = 0, 0
	case "s":
		p.tree.SortMode = nextSort(p.tree.SortMode)
		p.tree.Resort()
		p.cursor, p.offset = 0, 0
	case "m":
		if m.tab == tabBackup {
			m.wholeProfiles = !m.wholeProfiles
		}
	case "d":
		if m.tab == tabBackup {
			m.editingDest = true
			m.typed = m.cfg.Dest
			m.phase = phEditDest
			return m, nil
		}
	case "D":
		if m.tab == tabBackup && p.cursor < len(lines) && lines[p.cursor].Item >= 0 {
			l := lines[p.cursor]
			it := p.tree.Groups[l.Group].Items[l.Item]
			m.delTarget = &it
			m.delInput = ""
			m.status = ""
			m.phase = phDelete1
			return m, nil
		}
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
			m.uploadAfter = false
			return m.confirmBackup()
		}
	case "u":
		if m.tab == tabBackup {
			m.uploadAfter = true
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

func profileFilterByKey(k string) string {
	switch k {
	case "1":
		return "claude-desktop"
	case "2":
		return "claude-code"
	case "3":
		return "antigravity"
	case "4":
		return "antigravity-ide"
	case "5":
		return "antigravity-cli"
	default:
		return ""
	}
}

func nextSort(cur string) string {
	switch cur {
	case "", "newest":
		return "largest"
	case "largest":
		return "name"
	default:
		return "newest"
	}
}

func (m model) keyArchives(s string) (tea.Model, tea.Cmd) {
	switch s {
	case "q":
		return m, tea.Quit
	case "g":
		m.switchToGUI = true
		return m, tea.Quit
	case "tab":
		return m.switchTab(1)
	case "shift+tab":
		return m.switchTab(-1)
	case "L":
		m.remoteArchives = false
		m.status = ""
		return m, m.loadArchives()
	case "R":
		m.remoteArchives = true
		m.status = ""
		return m, m.loadArchives()
	case "up", "k":
		if m.acursor > 0 {
			m.acursor--
		}
	case "down", "j":
		if m.acursor < len(m.archives)-1 {
			m.acursor++
		}
	case "v":
		if m.acursor < len(m.archives) && !m.archives[m.acursor].isRemote {
			a := m.archives[m.acursor]
			m.phase, m.text, m.started = phWorking, "verifying checksums…", time.Now()
			ch := make(chan progress.Event, 32)
			m.progCh = ch
			return m, tea.Batch(tick(), waitProg(ch), func() tea.Msg {
				defer close(ch)
				var mf *archive.Manifest
				var err error
				if m.svc != nil {
					mf, err = m.svc.VerifyArchive(a.path, func(ev progress.Event) { ch <- ev })
				} else {
					mf, err = archive.VerifyWithProgress(a.path, func(ev progress.Event) { ch <- ev })
				}
				if err != nil {
					return doneMsg{err: err}
				}
				return doneMsg{text: fmt.Sprintf("Verified %s\n  %d files · SHA-256 checksums match\n  Created: %s (%s/%s)\n\nPress any key.",
					filepath.Base(a.path), len(mf.Files), mf.CreatedUTC.Local().Format("2006-01-02 15:04"), mf.Host, mf.OS), next: phResult}
			})
		}
	case "enter":
		if m.acursor < len(m.archives) {
			a := m.archives[m.acursor]
			if a.isRemote && m.svc != nil {
				if m.svc.Config().Remote.Encrypts() && !a.encrypted && m.plainOK != a.remoteName {
					m.plainOK = a.remoteName
					m.status = "this backup is not encrypted, but encryption is on; press Enter again only if you made it yourself"
					return m, nil
				}
				m.phase, m.text, m.started = phWorking, "downloading from "+m.place()+"…", time.Now()
				ch := make(chan progress.Event, 32)
				m.progCh = ch
				return m, tea.Batch(tick(), waitProg(ch), func() tea.Msg {
					defer close(ch)
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
					defer cancel()
					localPath, err := m.svc.RemoteDownload(ctx, a.remoteName, true, func(ev progress.Event) { ch <- ev })
					if err != nil {
						return doneMsg{err: err}
					}
					mf, err := archive.ReadManifest(localPath)
					if err != nil {
						return doneMsg{err: err}
					}
					st, _ := os.Stat(localPath)
					ai := archiveInfo{path: localPath, m: mf, size: st.Size(), sessions: len(mf.Sessions), verified: true}
					return doneMsg{arch: &ai}
				})
			}
			if a.sessions == 0 {
				m.status = "this backup has no list of chats; use `sessionbridge restore` on the command line"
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

func (m model) switchTab(dir int) (tea.Model, tea.Cmd) {
	m.filtering, m.status = false, ""
	n := (int(m.tab) + dir + 4) % 4
	m.tab = tab(n)
	switch m.tab {
	case tabBackup:
		m.phase = phBrowse
		return m, nil
	case tabRestore:
		if m.archive == nil {
			m.phase = phPickArchive
			return m, m.loadArchives()
		}
		m.phase = phBrowse
		return m, nil
	case tabHistory:
		m.phase = phBrowse
		return m, m.loadHistory()
	case tabSettings:
		m.phase = phBrowse
		return m, m.loadSettings()
	}
	return m, nil
}

func (m model) mouse(e tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.filtering {
		return m, nil
	}
	if m.phase == phConfirm || m.phase == phResult {
		switch e.Button {
		case tea.MouseButtonWheelUp:
			if m.boxOffset > 0 {
				m.boxOffset--
			}
		case tea.MouseButtonWheelDown:
			m.boxOffset++
		}
		return m, nil
	}
	if m.phase != phBrowse {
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
	if p.tree == nil {
		return
	}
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
	if m.wholeProfiles {
		var b strings.Builder
		fmt.Fprintf(&b, "Back up whole app profiles to\n  %s\n", m.cfg.Dest)
		if m.uploadAfter {
			b.WriteString("Then verify and upload to " + m.place() + ".\n")
		}
		b.WriteString("\nSecrets are never written to archives. Proceed? [y/n]")
		m.text, m.phase, m.boxOffset = b.String(), phConfirm, 0
		return m, nil
	}
	keys, size := m.backup.tree.Selected()
	if len(keys) == 0 {
		m.status = "nothing selected: space picks a chat, space on a project row selects the whole project"
		return m, nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Back up %s (%s) to\n  %s\n", chats(len(keys)), human(size), m.cfg.Dest)
	if m.uploadAfter {
		b.WriteString("Then verify and upload to " + m.place() + ".\n")
	}
	if len(m.running) > 0 {
		b.WriteString("\nRunning apps (their databases are snapshotted live, which is safe):\n")
		for _, n := range sortedKeys(m.running) {
			fmt.Fprintf(&b, "  %s\n", AppName(n))
		}
	}
	b.WriteString("\nSecrets are never written to archives. Proceed? [y/n]")
	m.text, m.phase, m.boxOffset = b.String(), phConfirm, 0
	return m, nil
}

func (m model) planRestore() (tea.Model, tea.Cmd) {
	keys, _ := m.restore.tree.Selected()
	if len(keys) == 0 {
		m.status = "nothing selected"
		return m, nil
	}
	arch, dest, ov, pm, tg, pol := m.archive.path, m.cfg.Dest, m.cfg.Overrides, m.cfg.PathMap, maps.Clone(m.targets), m.effectivePolicy()
	m.phase, m.text, m.started, m.boxOffset = phWorking, "running pre-flight checks…", time.Now(), 0
	return m, tea.Batch(tick(), func() tea.Msg {
		rep, rerr := restore.Preflight(restore.Options{
			Archive:   arch,
			Sessions:  keys,
			Targets:   tg,
			PathMap:   pm,
			Overrides: ov,
		})
		if rerr == nil && len(rep.RunningProcs) > 0 {
			var lines []string
			for _, rp := range rep.RunningProcs {
				lines = append(lines, fmt.Sprintf("  • %s: %s\n    %s", AppName(rp.Profile), strings.Join(rp.Procs, ", "), rp.Hint))
			}
			return doneMsg{
				text: "Close these running apps before restoring (this screen auto-updates every 2s):\n\n" + strings.Join(lines, "\n\n") + "\n\nPress r to retry now, or esc to go back.",
				next: phWaitApps,
			}
		}

		var buf bytes.Buffer
		res, err := restore.Run(restore.Options{
			Archive:    arch,
			Sessions:   keys,
			Targets:    tg,
			Policy:     pol,
			SafetyDest: filepath.Join(dest, "pre-restore"),
			Overrides:  ov,
			PathMap:    pm,
			Log:        &buf,
		})
		if err != nil {
			return doneMsg{text: buf.String(), err: err}
		}
		var b strings.Builder
		if rep != nil {
			fmt.Fprintf(&b, "Direction: %s   Policy: %s\n", rep.DirectionLabel, pol)
			for _, w := range rep.PBWarnings {
				fmt.Fprintf(&b, "WARN: %s\n", w)
			}
			for _, w := range rep.SchemaWarnings {
				fmt.Fprintf(&b, "WARN: %s\n", w)
			}
		}
		var add, repC, ident, kept int
		for _, rp := range res.Plan {
			add += len(rp.Add)
			repC += len(rp.Replace)
			ident += len(rp.Identical)
			kept += len(rp.Kept)
		}
		fmt.Fprintf(&b, "Summary: +%d add · ↻%d update · =%d identical · ⊘%d kept\n\n", add, repC, ident, kept)
		text := strings.Replace(buf.String(), "dry run: nothing changed. Re-run with --yes to apply.", "", 1)
		b.WriteString(strings.TrimSpace(text))
		b.WriteString("\n\nReplaced files are kept aside, never deleted. (c changes what happens to chats that exist on both sides)\nRestore these chats? [y/n]")
		return doneMsg{text: b.String(), next: phConfirm}
	})
}

func (m model) apply(ch chan progress.Event) tea.Cmd {
	dest, ov := m.cfg.Dest, m.cfg.Overrides
	if m.pendingOp == "rollback" && m.svc != nil {
		target := m.pendingTarget
		return func() tea.Msg {
			defer close(ch)
			res, err := m.svc.Rollback(target, true, func(ev progress.Event) { ch <- ev })
			if err != nil {
				return doneMsg{err: err}
			}
			return doneMsg{
				text: fmt.Sprintf("Rollback complete!\n  Journal: %s\n  Moves undone: %d\n  Added files moved aside: %d\n  DBs restored: %d\n\nPress any key.",
					filepath.Base(res.Journal), res.MovesUndone, res.AddedMoved, res.DBsRestored),
				next: phResult,
			}
		}
	}
	if m.pendingOp == "clean" && m.svc != nil {
		return func() tea.Msg {
			defer close(ch)
			res, err := m.svc.CleanLeftovers(7*24*time.Hour, true)
			if err != nil {
				return doneMsg{err: err}
			}
			return doneMsg{
				text: fmt.Sprintf("Cleaned %d item(s), freed %s.\n\nPress any key.", res.Removed, human(res.TotalBytes)),
				next: phResult,
			}
		}
	}

	if m.tab == tabBackup {
		var keys []string
		if !m.wholeProfiles {
			keys, _ = m.backup.tree.Selected()
		}
		upload := m.uploadAfter
		if m.svc != nil {
			return func() tea.Msg {
				defer close(ch)
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
				defer cancel()
				sum, err := m.svc.RunBackup(ctx, app.BackupRequest{
					Sessions: keys,
					Dest:     dest,
					Upload:   upload,
				}, func(ev progress.Event) { ch <- ev })
				if err != nil {
					return doneMsg{err: err}
				}
				var b strings.Builder
				fmt.Fprintf(&b, "Backup complete (%s):\n", time.Duration(sum.ElapsedMs)*time.Millisecond)
				fmt.Fprintf(&b, "  Archive:  %s\n", sum.ArchivePath)
				fmt.Fprintf(&b, "  Size:     %s compressed (%s raw)\n", human(sum.SizeBytes), human(sum.UnpackedBytes))
				fmt.Fprintf(&b, "  Contents: %d chats · %d files · %d secrets redacted\n", sum.SessionsCount, sum.FilesCount, sum.RedactedCount)
				if n := len(sum.Unreadable); n > 0 {
					fmt.Fprintf(&b, "  Warning:  %d chat(s) could not be read and are not in this backup\n", n)
				}
				if sum.Verified {
					b.WriteString("  Verified: ✔ SHA-256 checksums match\n")
				}
				if sum.RemoteUploaded != "" {
					fmt.Fprintf(&b, "  Copy:     ✔ Uploaded to %s\n", sum.RemoteUploaded)
				}
				b.WriteString("\nPress any key.")
				return doneMsg{text: b.String(), next: phResult}
			}
		}
		return func() tea.Msg {
			defer close(ch)
			var buf bytes.Buffer
			out, mf, err := backup.Run(backup.Options{Sessions: keys, Dest: dest, Overrides: ov, Progress: func(ev progress.Event) { ch <- ev }, Log: &buf})
			if err != nil {
				return doneMsg{text: buf.String(), err: err}
			}
			st, _ := os.Stat(out)
			return doneMsg{text: fmt.Sprintf("%s\nBacked up %d chats (%d files, %s compressed):\n  %s\n\nPress any key.", buf.String(), len(mf.Sessions), len(mf.Files), human(st.Size()), out), next: phResult}
		}
	}

	keys, _ := m.restore.tree.Selected()
	arch, pm, tg, pol := m.archive.path, m.cfg.PathMap, maps.Clone(m.targets), m.effectivePolicy()
	if m.svc != nil {
		return func() tea.Msg {
			defer close(ch)
			sum, err := m.svc.ApplyRestore(app.RestoreRequest{
				Archive:  arch,
				Sessions: keys,
				Targets:  tg,
				Policy:   pol,
			}, func(ev progress.Event) { ch <- ev })
			if err != nil {
				return doneMsg{err: err}
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Restore complete (%s):\n", time.Duration(sum.ElapsedMs)*time.Millisecond)
			fmt.Fprintf(&b, "  Added: %d · Updated: %d · Identical skipped: %d · Kept live: %d\n", sum.Added, sum.Updated, sum.Identical, sum.Kept)
			if len(sum.Quarantine) > 0 {
				fmt.Fprintf(&b, "  Quarantine: %s\n", strings.Join(sum.Quarantine, ", "))
			}
			if sum.Journal != "" {
				fmt.Fprintf(&b, "  Rollback journal: %s\n", sum.Journal)
			}
			b.WriteString("\nPress any key.")
			return doneMsg{text: b.String(), next: phResult}
		}
	}
	return func() tea.Msg {
		defer close(ch)
		var buf bytes.Buffer
		_, err := restore.Run(restore.Options{Archive: arch, Sessions: keys, Targets: tg, Policy: pol, Yes: true, SafetyDest: filepath.Join(dest, "pre-restore"), Overrides: ov, PathMap: pm, Progress: func(ev progress.Event) { ch <- ev }, Log: &buf})
		return doneMsg{text: buf.String() + "\nPress any key.", err: err, next: phResult}
	}
}

func (m model) executeDelete() (tea.Model, tea.Cmd) {
	if m.delTarget == nil || m.svc == nil {
		m.delTarget, m.delInput, m.phase = nil, "", phBrowse
		return m, nil
	}
	target := *m.delTarget
	m.delTarget, m.delInput = nil, ""
	m.phase, m.text, m.started = phWorking, "deleting chat…", time.Now()
	return m, tea.Batch(tick(), func() tea.Msg {
		res, err := m.svc.DeleteSession(app.DeleteSessionRequest{
			Key:         target.Key,
			ConfirmStep: 2,
			ConfirmText: "DELETE",
		})
		if err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{
			text: fmt.Sprintf("Deleted for good:\n  Title: %s\n  App:   %s\n  Files removed: %d · DB rows removed: %d\n\nPress any key.",
				res.Title, AppName(res.Profile), res.FilesRemoved, res.DBRowsRemoved),
			next: phResult,
		}
	})
}

// ---- view

var (
	stTitle  = lipgloss.NewStyle().Bold(true)
	stTabOn  = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	stTabOff = lipgloss.NewStyle().Faint(true).Padding(0, 1)
	stCursor = lipgloss.NewStyle().Reverse(true)
	stGroup  = lipgloss.NewStyle().Bold(true)
	stDim    = lipgloss.NewStyle().Faint(true)
	stWarn   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#725000", Dark: "#e6c15c"})
	stHelp   = lipgloss.NewStyle().Faint(true)
	stBox    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
)

func (m model) View() string {
	var b strings.Builder
	banner := m.height >= bannerMinHeight
	if banner {
		b.WriteString(m.banner())
	}
	tabs := []string{" Back up ", " Restore ", " History ", " Settings "}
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
	case m.phase == phConfirm || m.phase == phWorking || m.phase == phResult || m.phase == phWaitApps:
		w := m.width - 4
		if w < 40 {
			w = 40
		}
		title, col, body := "? Confirm", "214", m.text
		switch {
		case m.phase == phWorking:
			title, col, body = "Working", "110", m.working()
		case m.phase == phWaitApps:
			title, col = "⏳ Waiting for Apps to Close", "214"
		case m.phase == phResult && m.failed:
			title, col = "✖ Failed", "203"
		case m.phase == phResult:
			title, col = "✔ Done", "78"
		}
		if m.phase == phConfirm || m.phase == phResult {
			body = sliceLines(body, m.boxOffset, m.listHeight())
		}
		head := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(col)).Render(title)
		b.WriteString(stBox.BorderForeground(lipgloss.Color(col)).Width(w).Render(head + "\n\n" + body))
		return b.String()
	case m.phase == phDelete1 && m.delTarget != nil:
		w := m.width - 4
		if w < 44 {
			w = 44
		}
		it := m.delTarget
		p := it.PrimaryPath
		if p == "" {
			p = it.ProjectPath
		}
		body := fmt.Sprintf("This deletes the chat from this computer:\n\n  Title:    %s\n  App:      %s\n  Where:    %s/%s — %s\n  Messages: %d   Size: %s\n\nTo be able to undo it, delete it in the desktop app instead.\nContinue? [y/n]",
			it.Title, AppName(it.Profile), m.osInfo.OS, m.osInfo.PrettyLabel, p, it.MessageCount, human(it.Size))
		head := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#725000", Dark: "#e6c15c"}).Render("⚠ Delete chat (step 1 of 2)")
		b.WriteString(stBox.BorderForeground(lipgloss.AdaptiveColor{Light: "#725000", Dark: "#e6c15c"}).Width(w).Render(head + "\n\n" + body))
		return b.String()
	case m.phase == phDelete2 && m.delTarget != nil:
		w := m.width - 4
		if w < 44 {
			w = 44
		}
		it := m.delTarget
		body := fmt.Sprintf("This can’t be undone.\n\n%q (%s) will be deleted for good. Without a backup you can’t get it back.\n\nType DELETE and press Enter to confirm, or Esc to cancel:\n\n  > %s▏",
			it.Title, AppName(it.Profile), m.delInput)
		head := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#a8123f", Dark: "#ff8fab"}).Render("✖ Delete for good? (step 2 of 2)")
		b.WriteString(stBox.BorderForeground(lipgloss.AdaptiveColor{Light: "#a8123f", Dark: "#ff8fab"}).Width(w).Render(head + "\n\n" + body))
		return b.String()
	case m.phase == phEditDest:
		b.WriteString("  Backup destination folder (~ supported, tab completes):\n\n  path: " + m.typed + "▏\n")
	case m.phase == phDest:
		b.WriteString(m.viewDest())
	case m.phase == phPickDir:
		b.WriteString(m.viewPicker())
	case m.tab == tabRestore && m.phase == phPickArchive:
		b.WriteString(m.viewArchives())
	case m.tab == tabHistory:
		b.WriteString(m.viewHistory())
	case m.tab == tabSettings:
		b.WriteString(m.viewSettings())
	case m.pane().tree == nil:
		b.WriteString("  looking for chats…\n")
	default:
		b.WriteString(m.viewTree())
	}
	b.WriteString("\n" + m.footer())
	return b.String()
}

func sliceLines(text string, offset, maxLines int) string {
	lines := strings.Split(text, "\n")
	if maxLines < 5 {
		maxLines = 5
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(lines) {
		offset = len(lines) - 1
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + maxLines
	if end > len(lines) {
		end = len(lines)
	}
	out := strings.Join(lines[offset:end], "\n")
	if len(lines) > maxLines {
		out += "\n" + stDim.Render(fmt.Sprintf("  (lines %d–%d of %d · ↑/↓ to scroll)", offset+1, end, len(lines)))
	}
	return out
}

func (m model) warnLine() string {
	var parts []string
	if len(m.running) == 0 {
		parts = append(parts, stOK.Render("● all apps closed"))
	} else {
		var names []string
		for _, n := range sortedKeys(m.running) {
			names = append(names, AppName(n))
		}
		parts = append(parts, stWarn.Render("● running: "+strings.Join(names, ", ")))
	}
	if m.tab == tabRestore {
		if m.archive != nil {
			dir := "same OS"
			if m.archive.m.OS != m.osInfo.OS && m.osInfo.OS != "" {
				dir = m.archive.m.OS + " → " + m.osInfo.OS
			}
			parts = append(parts, stDim.Render(fmt.Sprintf("backup: %s (%s, %s)", filepath.Base(m.archive.path), dir, m.archive.m.CreatedUTC.Local().Format("2006-01-02 15:04"))))
		} else if m.remoteArchives {
			parts = append(parts, stDim.Render("from: "+m.place()))
		} else {
			parts = append(parts, stDim.Render("from: this computer"))
		}
	}
	return strings.Join(parts, "   ")
}

func (m model) viewTree() string {
	p := m.pane()
	lines := p.tree.Lines()
	if len(lines) == 0 {
		if p.tree.Filter != "" || p.tree.ProfileFilter != "" {
			return emptyArt("no chats match", "esc or 0 clears it")
		}
		return emptyArt("no chats found", "open an app once, then press r to rescan")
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
		if m.remoteArchives {
			return emptyArt("no backups in "+m.place(), "press L for this computer, or tab then u to back up & upload")
		}
		return emptyArt("no backups yet in "+m.cfg.Dest, "press R for "+m.place()+", or tab to back up")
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
		if a.m != nil && a.m.Partial {
			kind = "selected"
		}
		badge := " "
		if a.verified {
			badge = "✔"
		} else if a.encrypted {
			badge = "🔒"
		}
		created := "unknown"
		from := "unknown"
		if a.m != nil {
			created = a.m.CreatedUTC.Local().Format("2006-01-02 15:04")
			from = a.m.Host + "/" + a.m.OS
		}
		label := a.remoteName
		if !a.isRemote {
			label, _ = filepath.Rel(m.cfg.Dest, a.path)
		}
		row := fmt.Sprintf(" %s %s  %-9s %4d chats  %9s  %s  %s", badge, created, kind, a.sessions, human(a.size), from, label)
		if i == m.acursor {
			row = stCursor.Render(pad(row, m.width-1))
		} else if a.m != nil && a.m.Partial {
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
		mode := "sessions"
		if m.wholeProfiles {
			mode = "WHOLE PROFILES"
		}
		filt := ""
		if m.backup.tree.ProfileFilter != "" {
			filt += " · app=" + AppName(m.backup.tree.ProfileFilter)
		}
		if m.backup.tree.Filter != "" {
			filt += " · filter=" + m.backup.tree.Filter
		}
		status = fmt.Sprintf("%s %d selected · %s of %s · mode=%s%s", meter(size, m.backup.tree.Total()), len(keys), human(size), human(m.backup.tree.Total()), mode, filt)
	} else if m.tab == tabRestore && m.restore.tree != nil {
		keys, size := m.restore.tree.Selected()
		status = fmt.Sprintf("%s %d selected · %s of %s · policy=%s", meter(size, m.restore.tree.Total()), len(keys), human(size), human(m.restore.tree.Total()), m.effectivePolicy())
	}
	help := "space select · 0-5 app · / filter · s sort · m mode · b back up · u +upload · D delete · d dest · g GUI · tab next · q quit"
	switch m.tab {
	case tabRestore:
		help = "space select · 0-5 app · / filter · r restore · esc backups · g GUI · tab next · q quit"
		switch m.phase {
		case phPickArchive:
			help = "↑/↓ choose · enter open · v verify · L local · R server · g GUI · tab next · q quit"
		case phDest:
			help = "↑/↓ move · enter folder · p same-project · A all · s save-pathmap · c policy · r restore · esc back"
		case phPickDir:
			help = "↑/↓ choose · enter use folder · esc cancel"
			if m.typing {
				help = "type path (~ supported) · tab complete · enter use · esc cancel"
			}
		}
	case tabHistory:
		help = "↑/↓ move · u rollback · x clean >7d · r refresh · g GUI · tab next · q quit"
	case tabSettings:
		help = "t test connection · d change dest · r refresh · g GUI · tab next · q quit"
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

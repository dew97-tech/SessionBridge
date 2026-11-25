package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"sessionbridge/internal/config"
)

type historyLoadedMsg struct {
	entries []config.HistoryEntry
	err     error
}

func (m model) loadHistory() tea.Cmd {
	return func() tea.Msg {
		if m.svc == nil {
			return historyLoadedMsg{}
		}
		ents, err := m.svc.History(50)
		return historyLoadedMsg{entries: ents, err: err}
	}
}

func (m model) keyHistory(s string) (tea.Model, tea.Cmd) {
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
		if m.hcursor > 0 {
			m.hcursor--
		}
	case "down", "j":
		if m.hcursor < len(m.history)-1 {
			m.hcursor++
		}
	case "r":
		return m, m.loadHistory()
	case "u":
		if m.svc == nil {
			return m, nil
		}
		var jPath string
		if m.hcursor < len(m.history) && m.history[m.hcursor].Journal != "" {
			jPath = m.history[m.hcursor].Journal
		}
		m.pendingOp = "rollback"
		m.pendingTarget = jPath
		m.phase = phWorking
		m.text = "checking rollback plan…"
		m.started = time.Now()
		return m, tea.Batch(tick(), func() tea.Msg {
			res, err := m.svc.Rollback(jPath, false, nil)
			if err != nil {
				return doneMsg{err: err}
			}
			body := fmt.Sprintf("Rollback preview:\n  Journal: %s\n  Moves to undo: %d\n  Added files to move aside: %d\n  DB snapshots to restore: %d\n\nProceed with rollback? [y/n]",
				filepath.Base(res.Journal), res.MovesUndone, res.AddedMoved, res.DBsRestored)
			return doneMsg{text: body, next: phConfirm}
		})
	case "x":
		if m.svc == nil {
			return m, nil
		}
		m.pendingOp = "clean"
		m.phase = phWorking
		m.text = "scanning old quarantine folders…"
		m.started = time.Now()
		return m, tea.Batch(tick(), func() tea.Msg {
			res, err := m.svc.CleanLeftovers(7*24*time.Hour, false)
			if err != nil {
				return doneMsg{err: err}
			}
			if len(res.Items) == 0 {
				return doneMsg{text: "No quarantine folders or pre-restore archives older than 7 days.\n\nPress any key.", next: phResult}
			}
			body := fmt.Sprintf("Found %d item(s) older than 7 days (%s total).\nDelete them permanently? [y/n]", len(res.Items), human(res.TotalBytes))
			return doneMsg{text: body, next: phConfirm}
		})
	}
	return m, nil
}

func (m model) viewHistory() string {
	if len(m.history) == 0 {
		return emptyArt("no operation history yet", "backups, restores, and verifications appear here")
	}
	var b strings.Builder
	h := m.listHeight()
	start := 0
	if m.hcursor >= h {
		start = m.hcursor - h + 1
	}
	for i := start; i < len(m.history) && i < start+h; i++ {
		e := m.history[i]
		stBadge := stOK.Render("✔")
		if e.Status != "ok" {
			stBadge = stWarn.Render("✖")
		}
		target := filepath.Base(e.Archive)
		if target == "." || target == "" {
			target = e.Remote
		}
		if target == "" && e.Journal != "" {
			target = filepath.Base(e.Journal)
		}
		extra := ""
		if e.Counts.Added > 0 || e.Counts.Updated > 0 {
			extra = fmt.Sprintf("+%d ↻%d =%d", e.Counts.Added, e.Counts.Updated, e.Counts.Identical)
		} else if e.SizeBytes > 0 {
			extra = human(e.SizeBytes)
		}
		row := fmt.Sprintf("  %s  %-9s  %s  %-28s  %s",
			e.Timestamp.Local().Format("2006-01-02 15:04"),
			e.Kind,
			stBadge,
			pad(target, 28),
			extra,
		)
		if i == m.hcursor {
			row = stCursor.Render(pad(row, m.width-1))
		}
		b.WriteString(row + "\n")
	}
	return b.String()
}

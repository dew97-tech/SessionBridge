package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Colours are ANSI-256 numbers; lipgloss degrades them on terminals with fewer colours.
var (
	stOn     = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#1b6640", Dark: "#7fcf9d"}).Bold(true)
	stPart   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#725000", Dark: "#e6c15c"}).Bold(true)
	stOK     = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#1b6640", Dark: "#7fcf9d"})
	stArt    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#bd3d0b", Dark: "#f0703a"})
	stKey    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#bd3d0b", Dark: "#f0703a"}).Bold(true)
	stFilled = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#1b6640", Dark: "#7fcf9d"})
	stChipOn = lipgloss.NewStyle().Foreground(lipgloss.Color("16")).Background(lipgloss.Color("#f0703a")).Bold(true).Padding(0, 1)
	stChip   = lipgloss.NewStyle().Faint(true).Padding(0, 1)
)

// bannerMinHeight is the terminal height from which the logo banner is shown.
const bannerMinHeight = 28

var bridgeArt = [3]string{
	`  ╥╲▁▁▁▁▁▁╱╥  `,
	`  ║ ╲╷╷╷╷╱ ║  `,
	` ═╩════════╩═ `,
}

// headerLines is how many rows sit above the list (mouse and list-height maths use it).
func (m model) headerLines() int {
	if m.height >= bannerMinHeight {
		return 3 + 3
	}
	return 3
}

func (m model) banner() string {
	txt := [3]string{
		stTitle.Render("SessionBridge"),
		appStyle("Claude").Render("Claude") + stDim.Render(" · ") + appStyle("Claude").Render("Claude Code") + stDim.Render(" · ") + appStyle("Antigravity").Render("Antigravity"),
		stDim.Render("Windows ⇄ Omarchy · restore never deletes"),
	}
	var b strings.Builder
	for i, a := range bridgeArt {
		b.WriteString(stArt.Render(a) + " " + txt[i] + "\n")
	}
	return b.String()
}

// appStyle marks an app name by weight only: the accent colour is kept for keys and the current choice.
func appStyle(string) lipgloss.Style { return stGroup }

// paintBox colours the first "[x]" / "[-]" checkbox in s.
func paintBox(s string) string {
	s = strings.Replace(s, "[x]", stOn.Render("[x]"), 1)
	return strings.Replace(s, "[-]", stPart.Render("[-]"), 1)
}

// paintGroup colours a plain group row "▸ [x] <app> · <project> …".
func paintGroup(plain string) string {
	i, j := strings.Index(plain, "] "), strings.Index(plain, " · ")
	if i < 0 || j < i {
		return stGroup.Render(plain)
	}
	app := plain[i+2 : j]
	return paintBox(plain[:i+2]) + appStyle(app).Render(app) + stGroup.Render(plain[j:])
}

// meter is a fixed-width bar showing part of total.
func meter(part, total int64) string {
	const w = 16
	n := 0
	if total > 0 {
		n = int((part*w + total/2) / total)
	}
	if part > 0 && n == 0 {
		n = 1
	}
	return stFilled.Render(strings.Repeat("▰", n)) + stDim.Render(strings.Repeat("▱", w-n))
}

// helpChips styles "key action · key action" so the keys stand out.
func helpChips(help string) string {
	parts := strings.Split(help, " · ")
	for i, p := range parts {
		k, rest, _ := strings.Cut(p, " ")
		parts[i] = stKey.Render(k) + stHelp.Render(" "+rest)
	}
	return strings.Join(parts, stHelp.Render(" · "))
}

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// working renders the spinner, real progress bar (when total > 0) or bouncing bar, and elapsed time.
func (m model) working() string {
	const w = 28
	var bar string
	var pct string
	if m.progEv.BytesTotal > 0 {
		n := int((m.progEv.BytesDone * w) / m.progEv.BytesTotal)
		if n > w {
			n = w
		}
		bar = stFilled.Render(strings.Repeat("█", n)) + stDim.Render(strings.Repeat("░", w-n))
		pct = fmt.Sprintf(" %3d%% (%s / %s)", (m.progEv.BytesDone*100)/m.progEv.BytesTotal, human(m.progEv.BytesDone), human(m.progEv.BytesTotal))
	} else if m.progEv.Total > 0 {
		n := (m.progEv.Index * w) / m.progEv.Total
		if n > w {
			n = w
		}
		bar = stFilled.Render(strings.Repeat("█", n)) + stDim.Render(strings.Repeat("░", w-n))
		pct = fmt.Sprintf(" %d/%d", m.progEv.Index, m.progEv.Total)
	} else {
		p := m.frame % (2 * (w - 1))
		if p >= w {
			p = 2*(w-1) - p
		}
		bar = stArt.Render(strings.Repeat("░", p) + "█" + strings.Repeat("░", w-1-p))
	}
	label := m.text
	if m.progEv.Stage != "" {
		label = m.progEv.Stage
		if m.progEv.Label != "" {
			label += " · " + m.progEv.Label
		}
	}
	return fmt.Sprintf("%s %s\n\n  ▕%s▏%s  %s",
		stArt.Render(spinFrames[m.frame%len(spinFrames)]),
		label,
		bar,
		pct,
		stDim.Render(time.Since(m.started).Truncate(time.Second).String()),
	)
}

// emptyArt is a small empty-box drawing with a message beside it.
func emptyArt(msg, hint string) string {
	return stDim.Render("\n   ┌─────────┐\n   │  ·   ·  │   ") + msg + stDim.Render("\n   │    ‿    │\n   └─────────┘   "+hint) + "\n"
}

func chats(n int) string {
	if n == 1 {
		return "1 chat"
	}
	return fmt.Sprintf("%d chats", n)
}

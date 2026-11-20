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
	stOn     = lipgloss.NewStyle().Foreground(lipgloss.Color("78")).Bold(true)
	stPart   = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	stOK     = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	stArt    = lipgloss.NewStyle().Foreground(lipgloss.Color("110"))
	stKey    = lipgloss.NewStyle().Foreground(lipgloss.Color("141")).Bold(true)
	stFilled = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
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

// appStyle colours an app name: orange for Claude, blue for Antigravity.
func appStyle(name string) lipgloss.Style {
	switch {
	case strings.HasPrefix(name, "Claude"):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)
	case strings.HasPrefix(name, "Antigravity"):
		return lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Bold(true)
	}
	return stGroup
}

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

// working is the spinner, a bouncing bar and the elapsed time.
func (m model) working() string {
	const w = 24
	p := m.frame % (2 * (w - 1))
	if p >= w {
		p = 2*(w-1) - p
	}
	bar := strings.Repeat("░", p) + "█" + strings.Repeat("░", w-1-p)
	return fmt.Sprintf("%s %s\n\n  ▕%s▏  %s", stArt.Render(spinFrames[m.frame%len(spinFrames)]), m.text, stArt.Render(bar), stDim.Render(time.Since(m.started).Truncate(time.Second).String()))
}

// emptyArt is a small empty-box drawing with a message beside it.
func emptyArt(msg, hint string) string {
	return stDim.Render("\n   ┌─────────┐\n   │  ·   ·  │   ") + msg + stDim.Render("\n   │    ‿    │\n   └─────────┘   "+hint) + "\n"
}

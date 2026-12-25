package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"sessionbridge/internal/app"
)

type settingsDataMsg struct {
	profiles []app.ProfileInfo
	osInfo   app.OSDetails
}

func (m model) loadSettings() tea.Cmd {
	return func() tea.Msg {
		if m.svc == nil {
			return settingsDataMsg{}
		}
		profs, _, _ := m.svc.Discover()
		return settingsDataMsg{profiles: profs, osInfo: m.svc.OSInfo()}
	}
}

func (m model) keySettings(s string) (tea.Model, tea.Cmd) {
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
	case "t":
		if m.svc == nil {
			return m, nil
		}
		m.phase = phWorking
		m.text = "testing your server…"
		m.started = time.Now()
		return m, tea.Batch(tick(), func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			tr, err := m.svc.RemoteTest(ctx)
			if err != nil {
				return doneMsg{err: err}
			}
			body := fmt.Sprintf("Connected to your server\n  Host:        %s:%d\n  Folder:      %s\n  Can write:   %v\n  Fingerprint: %s\n  Latency:     %d ms\n\nPress any key.",
				tr.Host, tr.Port, tr.RemoteDir, tr.Writable, tr.Fingerprint, tr.LatencyMs)
			return doneMsg{text: body, next: phResult}
		})
	case "d":
		m.editingDest = true
		m.typed = m.cfg.Dest
		m.phase = phEditDest
		return m, nil
	case "r":
		return m, m.loadSettings()
	}
	return m, nil
}

func (m model) keyEditDest(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyEsc:
		m.editingDest = false
		m.phase = phBrowse
	case tea.KeyTab:
		m.typed = completePath(m.typed)
	case tea.KeyEnter:
		p := expandUserPath(m.typed)
		if p != "" {
			m.cfg.Dest = p
			if m.svc != nil {
				c := m.svc.Config()
				c.Dest = p
				_ = m.svc.SaveConfig(c)
			}
			m.status = "backup dest set to " + p
		}
		m.editingDest = false
		m.phase = phBrowse
	case tea.KeyBackspace:
		if rs := []rune(m.typed); len(rs) > 0 {
			m.typed = string(rs[:len(rs)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.typed += string(k.Runes)
	}
	return m, nil
}

func (m model) viewSettings() string {
	var b strings.Builder
	osLabel := "Auto-detected"
	if m.osInfo.PrettyLabel != "" {
		osLabel = fmt.Sprintf("%s (%s/%s on %s)", m.osInfo.PrettyLabel, m.osInfo.OS, m.osInfo.Arch, m.osInfo.Host)
	}
	fmt.Fprintf(&b, "  %s  %s\n", stGroup.Render("This computer:"), osLabel)
	fmt.Fprintf(&b, "  %s  %s  %s\n", stGroup.Render("Backup folder:"), m.cfg.Dest, stDim.Render("(press d to change)"))

	if m.svc != nil {
		cfg := m.svc.Config()
		sf := m.svc.SecretFlags()
		pwState := "not set"
		if sf.HasRemotePassword {
			pwState = "saved"
		}
		fmt.Fprintf(&b, "  %s  %s@%s:%d  dir=%s  pw=%s  encrypt=%v  %s\n\n",
			stGroup.Render("Your server:"),
			cfg.Remote.User, cfg.Remote.Host, cfg.Remote.Port, cfg.Remote.RemoteDir, pwState, cfg.Remote.Encrypt,
			stDim.Render("(press t to test · edit in GUI or config.json)"))
	} else {
		b.WriteString("\n")
	}

	b.WriteString("  " + stGroup.Render("Where each app keeps its chats:") + "\n")
	for _, pi := range m.settingsProfiles {
		for _, r := range pi.Roots {
			p := r.Path
			if p == "" {
				p = stDim.Render("(not found)")
			}
			fmt.Fprintf(&b, "    %-16s %-6s %s\n", pi.Name, r.ID, p)
		}
	}
	if len(m.cfg.PathMap) > 0 {
		b.WriteString("\n  " + stGroup.Render("Matching folders:") + "\n")
		for _, pm := range m.cfg.PathMap {
			fmt.Fprintf(&b, "    %s  ⇄  %s\n", pm.Windows, pm.Linux)
		}
	}
	return b.String()
}

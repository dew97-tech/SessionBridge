package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const (
	systemdServiceName = "sessionbridge-autosync.service"
	systemdTimerName   = "sessionbridge-autosync.timer"
	windowsTaskName    = "SessionBridgeAutoSync"
)

// AutoSyncStatus describes the state of the background auto-push scheduler.
type AutoSyncStatus struct {
	Supported       bool   `json:"supported"`
	Installed       bool   `json:"installed"`
	Active          bool   `json:"active"`
	IntervalMinutes int    `json:"interval_minutes"`
	Platform        string `json:"platform"`
	UnitPath        string `json:"unit_path,omitempty"`
	Detail          string `json:"detail,omitempty"`
}

var onUnitActiveRe = regexp.MustCompile(`OnUnitActiveSec\s*=\s*(\d+)\s*min`)

func clampAutoSyncInterval(min int) int {
	if min <= 0 {
		return 30
	}
	if min < 5 {
		return 5
	}
	if min > 1440 {
		return 1440
	}
	return min
}

func systemdEscapeArg(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

func renderSystemdUnits(exePath string, intervalMin int) (service, timer string) {
	intervalMin = clampAutoSyncInterval(intervalMin)
	exeQuoted := systemdEscapeArg(exePath)
	service = fmt.Sprintf(`[Unit]
Description=SessionBridge automatic encrypted backup & VPC upload
After=network-online.target

[Service]
Type=oneshot
ExecStart=%s sync --yes --push-only --confirm
Nice=10
IOSchedulingClass=idle
`, exeQuoted)

	timer = fmt.Sprintf(`[Unit]
Description=Run SessionBridge automatic VPC push every %d minutes

[Timer]
OnBootSec=5min
OnUnitActiveSec=%dmin
RandomizedDelaySec=60s
Persistent=true

[Install]
WantedBy=timers.target
`, intervalMin, intervalMin)
	return service, timer
}

func systemdUserDir() (string, error) {
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	if cfgDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cfgDir = filepath.Join(home, ".config")
	}
	return filepath.Join(cfgDir, "systemd", "user"), nil
}

func readSystemdAutoSyncStatus(userDir string, checkSystemctl bool) AutoSyncStatus {
	st := AutoSyncStatus{
		Supported:       true,
		IntervalMinutes: 30,
		Platform:        runtime.GOOS,
	}
	timerPath := filepath.Join(userDir, systemdTimerName)
	st.UnitPath = timerPath
	data, err := os.ReadFile(timerPath)
	if err != nil {
		return st
	}
	st.Installed = true
	if m := onUnitActiveRe.FindStringSubmatch(string(data)); len(m) == 2 {
		if n, perr := strconv.Atoi(m[1]); perr == nil && n > 0 {
			st.IntervalMinutes = n
		}
	}
	if checkSystemctl {
		if out, err := exec.Command("systemctl", "--user", "is-active", systemdTimerName).Output(); err == nil {
			state := strings.TrimSpace(string(out))
			st.Active = state == "active"
			st.Detail = state
		} else {
			if out2, err2 := exec.Command("systemctl", "--user", "is-enabled", systemdTimerName).Output(); err2 == nil {
				st.Detail = strings.TrimSpace(string(out2))
			} else {
				st.Detail = "installed (inactive)"
			}
		}
	}
	return st
}

// AutoSyncStatus inspects the local user scheduler for background VPC backup uploads.
func (s *Service) AutoSyncStatus() AutoSyncStatus {
	switch runtime.GOOS {
	case "linux":
		dir, err := systemdUserDir()
		if err != nil {
			return AutoSyncStatus{Supported: false, Platform: runtime.GOOS, Detail: err.Error()}
		}
		return readSystemdAutoSyncStatus(dir, true)
	case "windows":
		st := AutoSyncStatus{Supported: true, IntervalMinutes: 30, Platform: runtime.GOOS, UnitPath: windowsTaskName}
		out, err := exec.Command("schtasks", "/Query", "/TN", windowsTaskName, "/FO", "LIST").CombinedOutput()
		if err == nil {
			st.Installed = true
			txt := string(out)
			st.Active = !strings.Contains(txt, "Disabled")
			st.Detail = "Scheduled Task (" + windowsTaskName + ")"
		}
		return st
	default:
		return AutoSyncStatus{Supported: false, Platform: runtime.GOOS, Detail: "automatic background sync requires Linux (systemd --user) or Windows Task Scheduler"}
	}
}

// InstallAutoSync registers and starts the periodic sync --yes --push-only --confirm background job (asks in a popup, uploads only changed sessions).
func (s *Service) InstallAutoSync(intervalMinutes int, exePath string) (AutoSyncStatus, error) {
	intervalMinutes = clampAutoSyncInterval(intervalMinutes)
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return AutoSyncStatus{}, err
		}
	}
	absExe, err := filepath.Abs(exePath)
	if err == nil {
		exePath = absExe
	}

	switch runtime.GOOS {
	case "linux":
		dir, err := systemdUserDir()
		if err != nil {
			return AutoSyncStatus{}, err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return AutoSyncStatus{}, err
		}
		svcText, timerText := renderSystemdUnits(exePath, intervalMinutes)
		svcPath := filepath.Join(dir, systemdServiceName)
		timerPath := filepath.Join(dir, systemdTimerName)
		if err := os.WriteFile(svcPath, []byte(svcText), 0o644); err != nil {
			return AutoSyncStatus{}, err
		}
		if err := os.WriteFile(timerPath, []byte(timerText), 0o644); err != nil {
			return AutoSyncStatus{}, err
		}
		if out, err := exec.Command("systemctl", "--user", "daemon-reload").CombinedOutput(); err != nil {
			return AutoSyncStatus{}, fmt.Errorf("systemctl daemon-reload: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		if out, err := exec.Command("systemctl", "--user", "enable", "--now", systemdTimerName).CombinedOutput(); err != nil {
			return AutoSyncStatus{}, fmt.Errorf("systemctl enable timer: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return s.AutoSyncStatus(), nil

	case "windows":
		tr := fmt.Sprintf(`"%s" sync --yes --push-only --confirm`, exePath)
		out, err := exec.Command("schtasks", "/Create", "/F", "/TN", windowsTaskName, "/SC", "MINUTE", "/MO", strconv.Itoa(intervalMinutes), "/TR", tr).CombinedOutput()
		if err != nil {
			return AutoSyncStatus{}, fmt.Errorf("schtasks create: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return s.AutoSyncStatus(), nil

	default:
		return AutoSyncStatus{}, errors.New("automatic background sync is only supported on Linux and Windows")
	}
}

// UninstallAutoSync stops and removes the periodic background upload scheduler.
func (s *Service) UninstallAutoSync() error {
	switch runtime.GOOS {
	case "linux":
		dir, err := systemdUserDir()
		if err != nil {
			return err
		}
		_, _ = exec.Command("systemctl", "--user", "disable", "--now", systemdTimerName).CombinedOutput()
		_ = os.Remove(filepath.Join(dir, systemdTimerName))
		_ = os.Remove(filepath.Join(dir, systemdServiceName))
		_, _ = exec.Command("systemctl", "--user", "daemon-reload").CombinedOutput()
		return nil

	case "windows":
		out, err := exec.Command("schtasks", "/Delete", "/F", "/TN", windowsTaskName).CombinedOutput()
		if err != nil && !strings.Contains(strings.ToLower(string(out)), "does not exist") {
			return fmt.Errorf("schtasks delete: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil

	default:
		return errors.New("automatic background sync is only supported on Linux and Windows")
	}
}

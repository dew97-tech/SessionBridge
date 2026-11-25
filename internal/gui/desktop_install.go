package gui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const svgIcon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none">
  <rect width="64" height="64" rx="14" fill="#131722"/>
  <path d="M10 42h44M14 42V24c5 6 11 9 18 9s13-3 18-9v18" stroke="#7aa2f7" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
  <path d="M22 33v9M32 33v9M42 33v9" stroke="#9ece6a" stroke-width="3" stroke-linecap="round"/>
</svg>`

// InstallDesktop creates an application launcher entry on Omarchy Linux (.desktop) or Windows (Start Menu shortcut).
func InstallDesktop(exePath string) (string, error) {
	if exePath == "" {
		var err error
		exePath, err = os.Executable()
		if err != nil {
			return "", err
		}
	}
	absExe, err := filepath.Abs(exePath)
	if err != nil {
		absExe = exePath
	}

	if runtime.GOOS == "windows" {
		startMenu := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "SessionBridge.lnk")
		ps := `$s = (New-Object -COM WScript.Shell).CreateShortcut($env:SB_LNK); $s.TargetPath = $env:SB_EXE; $s.Arguments = '--gui'; $s.Description = 'SessionBridge Backup & Restore'; $s.Save()`
		cmd := exec.Command("powershell", "-NoProfile", "-Command", ps)
		cmd.Env = append(cmd.Environ(), "SB_LNK="+startMenu, "SB_EXE="+absExe)
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("create Windows shortcut: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return startMenu, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	iconPath := filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps", "sessionbridge.svg")
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(iconPath, []byte(svgIcon), 0o644); err != nil {
		return "", err
	}

	desktopPath := filepath.Join(home, ".local", "share", "applications", "sessionbridge.desktop")
	if err := os.MkdirAll(filepath.Dir(desktopPath), 0o755); err != nil {
		return "", err
	}
	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=SessionBridge
Comment=Backup, restore, and migrate Claude & Antigravity conversations
Exec=%q --gui
Icon=sessionbridge
Terminal=false
Categories=Utility;Archiving;
StartupWMClass=SessionBridge
`, absExe)
	if err := os.WriteFile(desktopPath, []byte(entry), 0o644); err != nil {
		return "", err
	}
	return desktopPath, nil
}

package gui

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// launchWindow opens a chromeless desktop app window pointing at url when Chromium/Edge/Brave
// is installed, falling back to the OS default browser. Returns the spawned Cmd if trackable.
func launchWindow(url, profileDir string) (*exec.Cmd, bool) {
	if profileDir != "" {
		_ = os.MkdirAll(profileDir, 0o700)
	}
	if runtime.GOOS == "windows" {
		for _, cand := range windowsBrowsers() {
			if p, err := exec.LookPath(cand); err == nil {
				args := []string{"--app=" + url, "--new-window"}
				if profileDir != "" {
					args = append(args, "--user-data-dir="+profileDir)
				}
				cmd := exec.Command(p, args...)
				if err := cmd.Start(); err == nil {
					return cmd, true
				}
			}
		}
		cmd := exec.Command("cmd", "/c", "start", "", url)
		_ = cmd.Start()
		return nil, false
	}

	// Linux (Omarchy / Arch): prefer Chromium-based browsers in --app mode for a clean desktop window.
	for _, bin := range []string{"chromium", "google-chrome", "google-chrome-stable", "brave", "brave-browser", "vivaldi", "microsoft-edge"} {
		if p, err := exec.LookPath(bin); err == nil {
			args := []string{"--app=" + url, "--class=SessionBridge", "--new-window"}
			if profileDir != "" {
				args = append(args, "--user-data-dir="+profileDir)
			}
			cmd := exec.Command(p, args...)
			if err := cmd.Start(); err == nil {
				return cmd, true
			}
		}
	}
	cmd := exec.Command("xdg-open", url)
	_ = cmd.Start()
	return nil, false
}

func windowsBrowsers() []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		out = append(out,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
		)
	}
	return append(out, "msedge.exe", "chrome.exe")
}

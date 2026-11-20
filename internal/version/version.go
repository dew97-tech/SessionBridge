// Package version detects installed app versions, best effort (empty when unknown).
package version

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"sessionbridge/internal/proc"
)

var reMSIX = regexp.MustCompile(`(?i)[\\/]Claude_([0-9.]+)_`)
var reCC = regexp.MustCompile(`(?i)[\\/]claude-code[\\/]([0-9][0-9.]+)[\\/]`)

// Detect returns profile name -> version string.
func Detect(procs []proc.Process) map[string]string {
	v := map[string]string{}
	for _, p := range procs {
		if m := reMSIX.FindStringSubmatch(p.Exe); m != nil {
			v["claude-desktop"] = m[1]
		}
		if m := reCC.FindStringSubmatch(p.Exe); m != nil {
			v["claude-code"] = m[1]
		}
	}
	switch runtime.GOOS {
	case "windows":
		ps := `$c=(Get-AppxPackage -Name Claude -ErrorAction SilentlyContinue).Version; $a=Join-Path $env:LOCALAPPDATA 'Programs\antigravity\Antigravity.exe'; $av=if(Test-Path $a){(Get-Item $a).VersionInfo.ProductVersion}; "$c|$av"`
		if out := run("powershell", "-NoProfile", "-NonInteractive", "-Command", ps); out != "" {
			parts := strings.SplitN(out, "|", 2)
			if v["claude-desktop"] == "" && parts[0] != "" {
				v["claude-desktop"] = parts[0]
			}
			if len(parts) == 2 && parts[1] != "" {
				v["antigravity"] = parts[1]
			}
		}
	case "linux":
		for _, line := range strings.Split(run("pacman", "-Q"), "\n") {
			f := strings.Fields(line)
			if len(f) != 2 {
				continue
			}
			switch {
			case strings.Contains(f[0], "claude-desktop"):
				v["claude-desktop"] = f[0] + " " + f[1]
			case strings.Contains(f[0], "antigravity"):
				v["antigravity"] = f[0] + " " + f[1]
			}
		}
	}
	if v["claude-code"] == "" {
		home, _ := os.UserHomeDir()
		if out := run(filepath.Join(home, ".local", "bin", exe("claude")), "--version"); out != "" {
			v["claude-code"] = strings.Fields(out)[0]
		}
	}
	for _, n := range []string{"antigravity-ide", "antigravity-cli"} {
		if v[n] == "" {
			v[n] = v["antigravity"]
		}
	}
	return v
}

func exe(n string) string {
	if runtime.GOOS == "windows" {
		return n + ".exe"
	}
	return n
}

func run(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

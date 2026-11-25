//go:build windows

package gui

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func pickFolderNative(title, initial string) (path string, cancelled bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	ps := `Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description = $env:SB_TITLE; if ($env:SB_INIT) { $d.SelectedPath = $env:SB_INIT }; if ($d.ShowDialog() -eq 'OK') { Write-Output $d.SelectedPath }`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
	cmd.Env = append(cmd.Environ(), "SB_TITLE="+title, "SB_INIT="+initial)
	out, err := cmd.Output()
	if err != nil {
		return "", false, err
	}
	res := strings.TrimSpace(string(out))
	if res == "" {
		return "", true, nil
	}
	return res, false, nil
}

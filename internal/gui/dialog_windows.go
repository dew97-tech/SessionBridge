//go:build windows

package gui

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// Confirm shows a topmost Yes/No box that answers No by itself after 2 minutes.
func Confirm(title, body string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute+30*time.Second)
	defer cancel()
	ps := `(New-Object -ComObject WScript.Shell).Popup($env:SB_BODY, 120, $env:SB_TITLE, 4 + 32 + 4096)`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
	cmd.Env = append(cmd.Environ(), "SB_TITLE="+title, "SB_BODY="+body)
	out, err := cmd.Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "6", nil // 6 = Yes, 7 = No, -1 = timed out
}

// Notify shows a message box that closes by itself after a minute.
func Notify(title, body string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ps := `(New-Object -ComObject WScript.Shell).Popup($env:SB_BODY, 60, $env:SB_TITLE, 0 + 48 + 4096)`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
	cmd.Env = append(cmd.Environ(), "SB_TITLE="+title, "SB_BODY="+body)
	return cmd.Run()
}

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

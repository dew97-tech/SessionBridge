//go:build linux

package gui

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// Confirm shows a desktop notification with Sync/Skip buttons. Skip, dismissal or 2 minutes of silence mean no.
func Confirm(title, body string) (bool, error) {
	if _, err := exec.LookPath("notify-send"); err != nil {
		return false, errors.New("confirmation popup unavailable (install libnotify for notify-send)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute+10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "notify-send", "--app-name=SessionBridge", "--urgency=critical",
		"--expire-time=120000", "--action=sync=Sync", "--action=skip=Skip", title, body).Output()
	if ctx.Err() != nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "sync", nil
}

// Notify shows a desktop notification and does not wait for an answer.
func Notify(title, body string) error {
	return exec.Command("notify-send", "--app-name=SessionBridge", title, body).Run()
}

var errPickerUnavailable = errors.New("native folder picker unavailable (install zenity or kdialog)")

func pickFolderNative(title, initial string) (path string, cancelled bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if _, lerr := exec.LookPath("zenity"); lerr == nil {
		args := []string{"--file-selection", "--directory", "--title=" + title}
		if initial != "" {
			args = append(args, "--filename="+strings.TrimRight(initial, "/")+"/")
		}
		out, cerr := exec.CommandContext(ctx, "zenity", args...).Output()
		if cerr != nil {
			var ee *exec.ExitError
			if errors.As(cerr, &ee) && (ee.ExitCode() == 1 || ee.ExitCode() == 5) {
				return "", true, nil
			}
			return "", false, cerr
		}
		return strings.TrimSpace(string(out)), false, nil
	}

	if _, lerr := exec.LookPath("kdialog"); lerr == nil {
		args := []string{"--getexistingdirectory"}
		if initial != "" {
			args = append(args, initial)
		} else {
			args = append(args, "~")
		}
		args = append(args, "--title", title)
		out, cerr := exec.CommandContext(ctx, "kdialog", args...).Output()
		if cerr != nil {
			var ee *exec.ExitError
			if errors.As(cerr, &ee) && ee.ExitCode() == 1 {
				return "", true, nil
			}
			return "", false, cerr
		}
		return strings.TrimSpace(string(out)), false, nil
	}

	return "", false, errPickerUnavailable
}

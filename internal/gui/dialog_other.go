//go:build !linux && !windows

package gui

import "errors"

// Confirm has no native popup here; callers treat the error as "do nothing".
func Confirm(title, body string) (bool, error) {
	return false, errors.New("confirmation popup unavailable on this OS")
}

// Notify has no native message here.
func Notify(title, body string) error { return errors.New("notifications unavailable on this OS") }

func pickFolderNative(title, initial string) (string, bool, error) {
	return "", false, errors.New("native folder picker unavailable on this OS")
}

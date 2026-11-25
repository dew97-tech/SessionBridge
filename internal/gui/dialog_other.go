//go:build !linux && !windows

package gui

import "errors"

func pickFolderNative(title, initial string) (string, bool, error) {
	return "", false, errors.New("native folder picker unavailable on this OS")
}

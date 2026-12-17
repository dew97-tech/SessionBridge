//go:build !windows && !linux

package proc

import "errors"

// List is unsupported on this OS.
func List() ([]Process, error) { return nil, errors.New("process listing not supported on this OS") }

// Kill is unsupported on this OS.
func Kill(pid int) error { return errors.New("process termination not supported on this OS") }

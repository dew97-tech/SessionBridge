//go:build linux

package proc

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// List reads /proc. Exe is empty for processes owned by other users.
func List() ([]Process, error) {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		dir := filepath.Join("/proc", e.Name())
		comm, _ := os.ReadFile(filepath.Join(dir, "comm"))
		exe, _ := os.Readlink(filepath.Join(dir, "exe"))
		cmd, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		var args []string
		if s := strings.TrimRight(string(cmd), "\x00"); s != "" {
			args = strings.Split(s, "\x00")
		}
		out = append(out, Process{PID: pid, Name: strings.TrimSpace(string(comm)), Exe: exe, Args: args})
	}
	return out, nil
}

// Kill sends SIGTERM to pid, waits briefly for exit, and escalates to SIGKILL if needed.
func Kill(pid int) error {
	if pid <= 1 || pid == os.Getpid() {
		return nil
	}
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		return err
	}
	for i := 0; i < 8; i++ {
		time.Sleep(100 * time.Millisecond)
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return nil
		}
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

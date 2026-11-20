// Package proc lists running processes with their executable paths.
package proc

// Process is one running process. Exe may be empty when the OS denies access.
type Process struct {
	PID  int
	Name string
	Exe  string
	Args []string // Linux only (from /proc/<pid>/cmdline)
}

// Lister returns the current process list; injectable for tests.
type Lister func() ([]Process, error)

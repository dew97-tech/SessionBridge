//go:build !windows

package restore

import (
	"path/filepath"

	"golang.org/x/sys/unix"
)

func freeBytes(path string) (uint64, error) {
	p := existingAncestor(path)
	var st unix.Statfs_t
	if err := unix.Statfs(p, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}

func existingAncestor(p string) string {
	cur := filepath.Clean(p)
	for {
		var st unix.Statfs_t
		if err := unix.Statfs(cur, &st); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur
		}
		cur = parent
	}
}

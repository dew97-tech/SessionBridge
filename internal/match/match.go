// Package match implements slash-path globbing with '**' (zero or more segments).
package match

import (
	"path"
	"strings"
)

// Match reports whether the slash-separated relative path rel matches pattern.
// Within a segment, pattern syntax is path.Match ('*', '?', '[...]'); a '**' segment
// matches zero or more whole segments.
func Match(pattern, rel string) bool {
	return segs(strings.Split(pattern, "/"), strings.Split(rel, "/"))
}

// Any reports whether rel matches at least one pattern.
func Any(patterns []string, rel string) bool {
	for _, p := range patterns {
		if Match(p, rel) {
			return true
		}
	}
	return false
}

func segs(p, s []string) bool {
	for len(p) > 0 {
		if p[0] == "**" {
			if len(p) == 1 {
				return true
			}
			for i := 0; i <= len(s); i++ {
				if segs(p[1:], s[i:]) {
					return true
				}
			}
			return false
		}
		if len(s) == 0 {
			return false
		}
		if ok, err := path.Match(p[0], s[0]); err != nil || !ok {
			return false
		}
		p, s = p[1:], s[1:]
	}
	return len(s) == 0
}

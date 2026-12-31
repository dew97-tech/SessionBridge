// Package pathmap rewrites absolute paths between Windows and Linux using user-confirmed
// prefix pairs (ported from phase0/cv0.py, same rules and test cases).
package pathmap

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Pair maps one Windows prefix to one Linux prefix.
type Pair struct {
	Windows string `json:"windows"`
	Linux   string `json:"linux"`
}

// Map is a list of pairs; the longest matching prefix wins.
type Map []Pair

var winAbs = regexp.MustCompile(`^[A-Za-z]:[\\/]`)

// Path converts an absolute path for target ("windows" or "linux"). Native paths pass
// through; ok=false means a foreign path with no matching pair.
func (m Map) Path(s, target string) (string, bool) {
	pairs := make([]Pair, len(m))
	for i, p := range m {
		pairs[i] = Pair{strings.TrimRight(p.Windows, `\/`), strings.TrimRight(p.Linux, "/")}
	}
	if target == "linux" {
		if !winAbs.MatchString(s) {
			return s, true
		}
		sort.SliceStable(pairs, func(i, j int) bool { return len(pairs[i].Windows) > len(pairs[j].Windows) })
		norm := strings.ReplaceAll(s, "/", `\`)
		for _, p := range pairs {
			w := strings.ReplaceAll(p.Windows, "/", `\`)
			if strings.EqualFold(norm, w) || strings.HasPrefix(strings.ToLower(norm), strings.ToLower(w)+`\`) {
				return p.Linux + strings.ReplaceAll(norm[len(w):], `\`, "/"), true
			}
		}
		return s, false
	}
	if !strings.HasPrefix(s, "/") {
		return s, true
	}
	sort.SliceStable(pairs, func(i, j int) bool { return len(pairs[i].Linux) > len(pairs[j].Linux) })
	for _, p := range pairs {
		if s == p.Linux || strings.HasPrefix(s, p.Linux+"/") {
			return strings.ReplaceAll(p.Windows, "/", `\`) + strings.ReplaceAll(s[len(p.Linux):], "/", `\`), true
		}
	}
	return s, false
}

// Rewrite converts one absolute path; ok=false means "no rule for this path".
type Rewrite func(path string) (string, bool)

// For returns the map as a Rewrite for target.
func (m Map) For(target string) Rewrite {
	return func(s string) (string, bool) { return m.Path(s, target) }
}

// Relocate moves paths at or under from (a source project folder, either OS's style) to to
// (a folder on target); other paths go to next.
func Relocate(from, to, target string, next Rewrite) Rewrite {
	sep := "/"
	if target == "windows" {
		sep = `\`
	}
	to = strings.TrimRight(to, `\/`)
	return func(s string) (string, bool) {
		if rest, ok := under(s, from); ok {
			return to + strings.ReplaceAll(strings.ReplaceAll(rest, `\`, "/"), "/", sep), true
		}
		return next(s)
	}
}

func under(s, from string) (string, bool) {
	from = strings.TrimRight(from, `\/`)
	if from == "" {
		return "", false
	}
	if winAbs.MatchString(from) {
		n, f := strings.ReplaceAll(s, "/", `\`), strings.ReplaceAll(from, "/", `\`)
		if strings.EqualFold(n, f) || strings.HasPrefix(strings.ToLower(n), strings.ToLower(f)+`\`) {
			return n[len(f):], true
		}
		return "", false
	}
	if s == from || strings.HasPrefix(s, from+"/") {
		return s[len(from):], true
	}
	return "", false
}

// URI converts a file:// URI (both "g:" and "g%3A" Windows forms) for target.
func (m Map) URI(u, target string) (string, bool) { return URI(u, target, m.For(target)) }

// URI converts a file:// URI with rw. Windows output uses VS Code's canonical form:
// lowercase drive, encoded colon.
func URI(u, target string, rw Rewrite) (string, bool) {
	if !strings.HasPrefix(u, "file://") {
		return u, true
	}
	pu, err := url.Parse(u)
	if err != nil {
		return u, false
	}
	p := pu.Path
	if p == "" { // "file://" or "file://host": names no file
		return u, true
	}
	if len(p) > 2 && p[0] == '/' && p[2] == ':' {
		p = strings.ReplaceAll(p[1:], "/", `\`)
	}
	mapped, ok := rw(p)
	if !ok {
		return u, false
	}
	if target == "windows" && strings.HasPrefix(mapped, `\\`) { // network share: \\server\share\x
		return "file:" + (&url.URL{Path: strings.ReplaceAll(mapped, `\`, "/")}).EscapedPath(), true
	}
	if target == "windows" && !winAbs.MatchString(mapped+`\`) {
		return u, false
	}
	if target == "windows" {
		rest := (&url.URL{Path: strings.ReplaceAll(mapped[2:], `\`, "/")}).EscapedPath()
		return "file:///" + strings.ToLower(mapped[:1]) + "%3A" + rest, true
	}
	return "file://" + (&url.URL{Path: mapped}).EscapedPath(), true
}

// ProjectDir is Claude Code's ~/.claude/projects folder name for a cwd (verified on both
// "C:\" -> "C--" and "/home/david/x" -> "-home-david-x").
func ProjectDir(cwd string) string {
	return regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(cwd, "-")
}

func looksAbs(s string) bool {
	return winAbs.MatchString(s) || (len(s) >= 3 && strings.HasPrefix(s, "/") && strings.Count(s, "/") >= 2 && !strings.Contains(s[:3], " "))
}

func str(s, target string, rw Rewrite, unmapped *[]string) string {
	var out string
	ok := true
	switch {
	case strings.HasPrefix(s, "file://"):
		out, ok = URI(s, target, rw)
	case looksAbs(s):
		out, ok = rw(s)
	default:
		return s
	}
	if !ok {
		*unmapped = append(*unmapped, s)
		return s
	}
	return out
}

func tree(v any, target string, rw Rewrite, unmapped *[]string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = tree(x, target, rw, unmapped)
		}
	case []any:
		for i, x := range t {
			t[i] = tree(x, target, rw, unmapped)
		}
	case string:
		return str(t, target, rw, unmapped)
	}
	return v
}

// JSON rewrites every whole-string path or file URI in a JSON document.
func JSON(data []byte, target string, rw Rewrite) ([]byte, []string, error) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, nil, err
	}
	var unmapped []string
	out, err := json.MarshalIndent(tree(v, target, rw, &unmapped), "", "  ")
	return out, unmapped, err
}

// TranscriptKeys are the top-level JSONL keys holding paths (verified on Windows).
var TranscriptKeys = []string{"cwd", "relocatedCwd", "trackingPath"}

// Transcript rewrites only TranscriptKeys on each JSONL line; message bodies and lines
// without those keys stay byte-identical.
func Transcript(data []byte, target string, rw Rewrite) ([]byte, []string) {
	var unmapped []string
	lines := bytes.Split(data, []byte("\n"))
	for i, line := range lines {
		if !bytes.Contains(line, []byte(`"cwd"`)) && !bytes.Contains(line, []byte(`"relocatedCwd"`)) && !bytes.Contains(line, []byte(`"trackingPath"`)) {
			continue
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal(line, &obj) != nil {
			continue
		}
		changed := false
		for _, k := range TranscriptKeys {
			var s string
			if raw, ok := obj[k]; ok && json.Unmarshal(raw, &s) == nil {
				if n := str(s, target, rw, &unmapped); n != s {
					obj[k], _ = json.Marshal(n)
					changed = true
				}
			}
		}
		if changed {
			lines[i], _ = json.Marshal(obj)
		}
	}
	return bytes.Join(lines, []byte("\n")), unmapped
}

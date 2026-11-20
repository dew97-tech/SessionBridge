// Package redact strips secret-looking string values from JSON before it is archived, and
// puts the target machine's own values back on restore.
package redact

import (
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
)

// Marker replaces redacted values inside archives.
const Marker = "<chatvault:redacted>" // old project name; inside existing archives, do not change

// JSON returns a copy of data with string values under keys matching keyRe replaced by
// Marker, plus the JSON paths that were redacted.
func JSON(data []byte, keyRe *regexp.Regexp) ([]byte, []string, error) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, nil, err
	}
	var paths []string
	v = walk(v, "$", func(path, key string, val any) any {
		if key == "" || !keyRe.MatchString(key) {
			return val
		}
		if s, ok := val.(string); ok && s != "" {
			paths = append(paths, path)
			return Marker
		}
		// secret-named object/array: every string beneath it is treated as secret
		return walk(val, path, func(p, _ string, leaf any) any {
			if s, ok := leaf.(string); ok && s != "" {
				paths = append(paths, p)
				return Marker
			}
			return leaf
		})
	})
	sort.Strings(paths)
	out, err := marshal(v)
	return out, paths, err
}

// Restore replaces Marker values in archived with the value at the same path in current
// (the live file being overwritten). Markers with no live counterpart are removed, so a
// placeholder is never written where a real secret is expected.
func Restore(archived, current []byte) ([]byte, error) {
	var a any
	dec := json.NewDecoder(bytes.NewReader(archived))
	dec.UseNumber()
	if err := dec.Decode(&a); err != nil {
		return nil, err
	}
	live := map[string]any{}
	if len(bytes.TrimSpace(current)) > 0 {
		var c any
		dec := json.NewDecoder(bytes.NewReader(current))
		dec.UseNumber()
		if err := dec.Decode(&c); err == nil {
			walk(c, "$", func(path, _ string, val any) any { live[path] = val; return val })
		}
	}
	a = prune(walk(a, "$", func(path, _ string, val any) any {
		if s, ok := val.(string); ok && s == Marker {
			if lv, ok := live[path]; ok {
				return lv
			}
			return dropped{}
		}
		return val
	}))
	return marshal(a)
}

type dropped struct{}

func walk(v any, path string, fn func(path, key string, val any) any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			p := path + "." + k
			t[k] = fn(p, k, walk(val, p, fn))
		}
		return t
	case []any:
		for i, val := range t {
			p := path + "[" + itoa(i) + "]"
			t[i] = fn(p, "", walk(val, p, fn))
		}
		return t
	}
	return v
}

func prune(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, ok := val.(dropped); ok {
				delete(t, k)
			} else {
				t[k] = prune(val)
			}
		}
	case []any:
		out := t[:0]
		for _, val := range t {
			if _, ok := val.(dropped); !ok {
				out = append(out, prune(val))
			}
		}
		return out
	}
	return v
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return []byte(strings.TrimRight(buf.String(), "\n") + "\n"), nil
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

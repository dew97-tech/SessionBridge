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

// JSON returns a copy of data with secret strings (under keys matching keyRe, or recognizable
// as tokens, passwords or logins by their value) replaced by Marker, plus the JSON paths that were redacted.
func JSON(data []byte, keyRe *regexp.Regexp) ([]byte, []string, error) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, nil, err
	}
	var paths []string
	hide := func(path string, val any) any {
		if s, ok := val.(string); ok && s != "" && s != Marker {
			paths = append(paths, path)
			return Marker
		}
		return val
	}
	v = walk(v, "$", func(path, key string, val any) any {
		if key != "" && keyRe.MatchString(key) {
			if _, ok := val.(string); ok {
				return hide(path, val)
			}
			// secret-named object/array: every string beneath it is treated as secret
			return walk(val, path, func(p, _ string, leaf any) any { return hide(p, leaf) })
		}
		switch t := val.(type) {
		case string:
			parent := strings.ToLower(strings.TrimSuffix(path, "."+key))
			if secretValue(t, keyRe) || secretMember(parent, key, t) {
				return hide(path, val)
			}
		case []any:
			for i := 1; i < len(t); i++ {
				flag, _ := t[i-1].(string)
				arg, _ := t[i].(string)
				if strings.HasPrefix(flag, "-") && !strings.HasPrefix(arg, "-") && secretName(flag, keyRe) && plainText(arg) != "$" {
					t[i] = hide(path+"["+itoa(i)+"]", arg)
				}
			}
		}
		return val
	})
	sort.Strings(paths)
	out, err := marshal(v)
	return out, paths, err
}

var (
	envRef       = regexp.MustCompile(`\$\{\w+\}`)
	shortName    = regexp.MustCompile(`(?i)(^|[_-])(pat|key|auth|pwd|pass|dsn|creds?)$`)
	countName    = regexp.MustCompile(`(?i)tokens$`)
	plainHeader  = regexp.MustCompile(`(?i)^(accept(-.*)?|content-type|user-agent)$`)
	knownSecret  = regexp.MustCompile(`\b(sk-[\w-]{16,}|gh[opusr]_\w{20,}|github_pat_\w{20,}|glpat-[\w-]{16,}|xox[a-z]-[\w-]{10,}|(AKIA|ASIA)[A-Z0-9]{16}|AIza[\w-]{30,}|eyJ[\w-]{10,}\.[\w-]{10,}\.[\w-]*)`)
	authScheme   = regexp.MustCompile(`(?i)\b(bearer\s+[\w.~+/=-]{8,}|basic\s+[a-z0-9+/]{16,}={0,2})`)
	urlLogin     = regexp.MustCompile(`://[^/\s:@]*:[^/\s@$]+@`)
	urlQuery     = regexp.MustCompile(`[?&]([\w.-]+)=([^&\s"'$]+)`)
	assignment   = regexp.MustCompile(`(?:^|[\s"'(;])-{0,2}([\w.-]+)=["']?([^\s"'$*;)]+)`)
	headerText   = regexp.MustCompile(`(?:^|["'])([\w-]+):\s*([^\s"'$*]+)`)
	flagArgument = regexp.MustCompile(`(?:^|\s)(--?[\w-]+)\s+["']?([^\s"'$*-][^\s"']*)`)
)

func plainText(s string) string { return envRef.ReplaceAllString(s, "$$") }

func secretName(name string, keyRe *regexp.Regexp) bool {
	return !countName.MatchString(name) && (keyRe.MatchString(name) || shortName.MatchString(name))
}

func secretMember(parent, key, val string) bool {
	if key == "" || strings.HasPrefix(plainText(val), "$") {
		return false
	}
	return strings.HasSuffix(parent, ".env") && shortName.MatchString(key) ||
		strings.HasSuffix(parent, "headers") && !plainHeader.MatchString(key)
}

func secretValue(s string, keyRe *regexp.Regexp) bool {
	s = plainText(s)
	if knownSecret.MatchString(s) || authScheme.MatchString(s) || urlLogin.MatchString(s) {
		return true
	}
	for _, m := range urlQuery.FindAllStringSubmatch(s, -1) {
		if secretName(m[1], keyRe) || strings.EqualFold(m[1], "sig") {
			return true
		}
	}
	for _, re := range []*regexp.Regexp{assignment, flagArgument} {
		for _, m := range re.FindAllStringSubmatch(s, -1) {
			if secretName(m[1], keyRe) {
				return true
			}
		}
	}
	for _, m := range headerText.FindAllStringSubmatch(s, -1) {
		if keyRe.MatchString(m[1]) && !strings.HasPrefix(m[2], "//") {
			return true
		}
	}
	return false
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

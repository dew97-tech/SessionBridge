package redact

import (
	"regexp"
	"strings"
	"testing"
)

var re = regexp.MustCompile(`(?i)(token|api[_-]?key|secret|oauth)`)

func TestRedactAndRestore(t *testing.T) {
	src := `{"env":{"ANTHROPIC_API_KEY":"sk-ant-REAL","EDITOR":"nvim"},"model":"opus","n":1.50,"hasToken":true,"list":[{"token":"t1"}],"oauth":{"access":"NESTED-SECRET","exp":5}}`
	out, paths, err := JSON([]byte(src), re)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if strings.Contains(s, "sk-ant-REAL") || strings.Contains(s, `"t1"`) || strings.Contains(s, "NESTED-SECRET") {
		t.Fatalf("secret survived: %s", s)
	}
	if !strings.Contains(s, `"hasToken": true`) || !strings.Contains(s, `1.50`) || !strings.Contains(s, `"nvim"`) || !strings.Contains(s, `"exp": 5`) {
		t.Fatalf("non-secret data altered: %s", s)
	}
	if len(paths) != 3 || paths[0] != "$.env.ANTHROPIC_API_KEY" {
		t.Fatalf("paths: %v", paths)
	}

	// Target machine has its own key and no list token: key restored, list token dropped.
	live := `{"env":{"ANTHROPIC_API_KEY":"sk-ant-TARGET"},"list":[]}`
	back, err := Restore(out, []byte(live))
	if err != nil {
		t.Fatal(err)
	}
	b := string(back)
	if !strings.Contains(b, "sk-ant-TARGET") || strings.Contains(b, Marker) || strings.Contains(b, `"token"`) {
		t.Fatalf("restore: %s", b)
	}

	// Fresh machine: no placeholders written.
	fresh, _ := Restore(out, nil)
	if strings.Contains(string(fresh), Marker) || strings.Contains(string(fresh), "ANTHROPIC_API_KEY") {
		t.Fatalf("fresh restore: %s", fresh)
	}
}

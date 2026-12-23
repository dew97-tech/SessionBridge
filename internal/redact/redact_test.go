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

func TestRedactsSecretsByValue(t *testing.T) {
	src := `{"mcpServers":{"a":{
		"args":["--api-key","SECRETVAL1","--port","8080","--max-tokens","4096","Authorization: Bearer SECRETVAL2","--token=SECRETVAL3","--token","${MY_TOKEN}","-y","pkg@1.2.3"],
		"url":"https://x.example/mcp?token=SECRETVAL4&page=2",
		"headers":{"X-Custom":"SECRETVAL5","Content-Type":"application/json","X-Ref":"${REF}"},
		"env":{"DATABASE_URL":"postgres://u:SECRETVAL6@db/x","GITHUB_PAT":"SECRETVAL7","EDITOR":"nvim","LOCAL_DB":"postgres://localhost/x"}}},
		"hooks":[{"command":"curl -H 'X-Api-Key: SECRETVAL8' https://x"},{"command":"API_KEY=SECRETVAL9 run --fast"},{"command":"gofmt -w ."}],
		"permissions":{"allow":["Bash(git log:*)","Bash(gh auth token:*)","WebFetch(domain:github.com)","Read(~/.ssh/**)"]},
		"model":"claude-opus","note":"ghp_SECRETVALSECRETVALSECRETVAL"}`
	out, paths, err := JSON([]byte(src), re)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if strings.Contains(s, "SECRETVAL") {
		t.Fatalf("secret survived: %s", s)
	}
	for _, keep := range []string{"8080", "4096", "${MY_TOKEN}", "pkg@1.2.3", "application/json", "${REF}", "nvim", "postgres://localhost/x", "gofmt -w .", "Bash(git log:*)", "Bash(gh auth token:*)", "WebFetch(domain:github.com)", "Read(~/.ssh/**)", "claude-opus"} {
		if !strings.Contains(s, keep) {
			t.Errorf("harmless value %q was removed: %s", keep, s)
		}
	}
	if len(paths) != 10 {
		t.Errorf("paths: %v", paths)
	}
	back, err := Restore(out, []byte(src))
	if err != nil || strings.Count(string(back), "SECRETVAL") != strings.Count(src, "SECRETVAL") || strings.Contains(string(back), Marker) {
		t.Fatalf("same-machine restore lost values: %v %s", err, back)
	}
}

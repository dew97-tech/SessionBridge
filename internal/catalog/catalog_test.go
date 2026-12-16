package catalog

import "testing"

func TestTitlesSkipHarnessText(t *testing.T) {
	var ti transcriptInfo
	for _, l := range []string{
		`{"type":"user","cwd":"/p","message":{"content":"<local-command-caveat>The command below was run directly</local-command-caveat>"}}`,
		`{"type":"user","message":{"content":"<command-name>/effort</command-name>"}}`,
		`{"type":"user","message":{"content":"Fix the <div> layout"}}`,
	} {
		ti.consider([]byte(l))
	}
	if ti.firstUser != "Fix the <div> layout" {
		t.Fatalf("firstUser = %q", ti.firstUser)
	}
	if got := oneLine("<USER_REQUEST> We have a new CR </USER_REQUEST>"); got != "We have a new CR" {
		t.Fatalf("oneLine = %q", got)
	}
}

package catalog

import (
	"strings"
	"testing"
)

func TestReadMessagesKeepsOnlyWhatPeopleRead(t *testing.T) {
	got := ReadMessages(strings.NewReader(strings.Join([]string{
		`{"type":"user","message":{"content":"hello"}}`,
		`{"type":"user","isMeta":true,"message":{"content":"harness note"}}`,
		`{"type":"user","message":{"content":"<command-name>/clear</command-name>"}}`,
		`{"type":"assistant","isSidechain":true,"message":{"content":"subagent"}}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"hm"},{"type":"text","text":"one"},{"type":"tool_use","name":"Bash"},{"type":"text","text":"two"}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"output"}]}}`,
		`not json`,
		`{"type":"user","message":{"content":"` + strings.Repeat("é", maxMessageText+5) + `"}}`,
	}, "\n")))
	if len(got) != 3 || got[0].Text != "hello" || got[1].Text != "one\n\ntwo" || got[1].Role != "assistant" {
		t.Fatalf("got %+v", got)
	}
	if n := len([]rune(got[2].Text)); n != maxMessageText+1 {
		t.Fatalf("long message not cut: %d", n)
	}
}

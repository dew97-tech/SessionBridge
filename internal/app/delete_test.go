package app

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sessionbridge/internal/proc"
	"sessionbridge/internal/progress"
	"sessionbridge/internal/sqlitesnap"
)

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteSessionDoubleConfirmAndStorageCleanup(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	xdg := filepath.Join(root, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("CLAUDE_CONFIG_DIR", "")

	cc := filepath.Join(home, ".claude")
	ag := filepath.Join(home, ".gemini", "antigravity")

	// Create Claude Code session + subdir + linked Claude Desktop Code-tab JSON.
	ccJSONL := filepath.Join(cc, "projects", "-home-u-proj", "sess-1.jsonl")
	writeFile(t, ccJSONL, `{"type":"custom-title","customTitle":"Fix login"}`+"\n"+
		`{"type":"user","cwd":"/home/u/proj","message":{"content":"hello"}}`+"\n"+
		`{"type":"assistant","message":{"content":"hi there"}}`+"\n")
	writeFile(t, filepath.Join(cc, "projects", "-home-u-proj", "sess-1", "sub.txt"), "subfile")
	cdDir := filepath.Join(xdg, "Claude")
	cdTab := filepath.Join(cdDir, "claude-code-sessions", "org1", "usr1", "local_abc.json")
	writeFile(t, cdTab, `{"sessionId":"local_abc","cliSessionId":"sess-1","title":"Fix login","cwd":"/home/u/proj"}`)

	// Create Antigravity session (.db, -wal, brain, annotation, summary row).
	agDB := filepath.Join(ag, "conversations", "ag-1.db")
	_ = os.MkdirAll(filepath.Dir(agDB), 0o755)
	db, err := sql.Open("sqlite", sqlitesnap.URI(agDB, ""))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec("CREATE TABLE t(v); INSERT INTO t VALUES ('x')")
	db.Close()
	writeFile(t, agDB+"-wal", "walbytes")
	writeFile(t, filepath.Join(ag, "brain", "ag-1", "plan.md"), "plan")
	writeFile(t, filepath.Join(ag, "annotations", "ag-1.pbtxt"), "ann")

	sdb := filepath.Join(ag, "conversation_summaries.db")
	db, err = sql.Open("sqlite", sqlitesnap.URI(sdb, ""))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`CREATE TABLE conversation_summaries (conversation_id text PRIMARY KEY, title text, step_count integer, workspace_uris text, last_modified_time text, last_user_input_time text)`)
	_, _ = db.Exec(`INSERT INTO conversation_summaries VALUES ('ag-1','AG Task',5,'["file:///home/u/proj"]','2026-11-24 10:00:00+00:00','2026-11-24 10:00:00+00:00')`)
	_, _ = db.Exec(`INSERT INTO conversation_summaries VALUES ('ag-keep','Keep Me',2,'[]','2026-11-24 10:00:00+00:00','2026-11-24 10:00:00+00:00')`)
	db.Close()

	svc, err := New(filepath.Join(xdg, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc.procsLister = func() ([]proc.Process, error) {
		return []proc.Process{{PID: 999999, Name: "antigravity", Exe: "/opt/Antigravity/antigravity"}}, nil
	}
	if _, err := svc.DeleteSession(DeleteSessionRequest{Key: "antigravity:ag-1", ConfirmStep: 2, ConfirmText: "DELETE"}); err == nil || !strings.Contains(err.Error(), "close these apps") {
		t.Fatalf("expected running-app refusal, got %v", err)
	}
	svc.procsLister = func() ([]proc.Process, error) { return nil, nil }

	// Verify message count & primary path populated.
	sessions, err := svc.ScanSessions(nil)
	if err != nil || len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d (%v)", len(sessions), err)
	}
	for _, s := range sessions {
		if s.Key == "claude-code:sess-1" && (s.MessageCount != 2 || s.PrimaryPath != ccJSONL) {
			t.Fatalf("unexpected claude-code metadata: %+v", s)
		}
		if s.Key == "antigravity:ag-1" && (s.MessageCount != 5 || s.PrimaryPath != agDB) {
			t.Fatalf("unexpected antigravity metadata: %+v", s)
		}
	}

	// Step 1 or wrong confirm text must be rejected.
	if _, err := svc.DeleteSession(DeleteSessionRequest{Key: "claude-code:sess-1", ConfirmStep: 1, ConfirmText: "DELETE"}); err == nil {
		t.Fatal("expected ConfirmStep=1 to be rejected")
	}
	if _, err := svc.DeleteSession(DeleteSessionRequest{Key: "claude-code:sess-1", ConfirmStep: 2, ConfirmText: "delete"}); err == nil {
		t.Fatal("expected lowercase 'delete' to be rejected")
	}

	// Valid double-confirmed deletion of Claude Code session.
	res1, err := svc.DeleteSession(DeleteSessionRequest{Key: "claude-code:sess-1", ConfirmStep: 2, ConfirmText: "DELETE"})
	if err != nil {
		t.Fatal(err)
	}
	if res1.FilesRemoved < 2 {
		t.Fatalf("expected >=2 files removed, got %+v", res1)
	}
	for _, gone := range []string{ccJSONL, cdTab, filepath.Join(cc, "projects", "-home-u-proj", "sess-1")} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("expected %s to be deleted", gone)
		}
	}

	// Valid double-confirmed deletion of Antigravity session.
	res2, err := svc.DeleteSession(DeleteSessionRequest{Key: "antigravity:ag-1", ConfirmStep: 2, ConfirmText: "DELETE"})
	if err != nil {
		t.Fatal(err)
	}
	if res2.DBRowsRemoved != 1 {
		t.Fatalf("expected 1 DB row removed, got %+v", res2)
	}
	for _, gone := range []string{agDB, agDB + "-wal", filepath.Join(ag, "brain", "ag-1"), filepath.Join(ag, "annotations", "ag-1.pbtxt")} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("expected %s to be deleted", gone)
		}
	}
	rows, err := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id")
	if err != nil {
		t.Fatal(err)
	}
	if _, hasDeleted := rows["ag-1"]; hasDeleted {
		t.Fatal("ag-1 still in conversation_summaries")
	}
	if _, hasKeep := rows["ag-keep"]; !hasKeep {
		t.Fatal("unrelated row ag-keep was removed")
	}

	// History recorded both deletions.
	hist, err := svc.History(10)
	if err != nil || len(hist) != 2 || !strings.EqualFold(hist[0].Kind, "delete") {
		t.Fatalf("unexpected history: %+v %v", hist, err)
	}
}

func TestDeleteSessionsBatch(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	xdg := filepath.Join(root, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("CLAUDE_CONFIG_DIR", "")

	cc := filepath.Join(home, ".claude")
	ag := filepath.Join(home, ".gemini", "antigravity")

	cc1 := filepath.Join(cc, "projects", "-home-u-proj", "sess-a.jsonl")
	writeFile(t, cc1, `{"type":"user","cwd":"/home/u/proj","message":{"content":"one"}}`+"\n")
	cc2 := filepath.Join(cc, "projects", "-home-u-proj", "sess-b.jsonl")
	writeFile(t, cc2, `{"type":"user","cwd":"/home/u/proj","message":{"content":"two"}}`+"\n")

	agDB := filepath.Join(ag, "conversations", "ag-batch.db")
	_ = os.MkdirAll(filepath.Dir(agDB), 0o755)
	db, err := sql.Open("sqlite", sqlitesnap.URI(agDB, ""))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec("CREATE TABLE t(v); INSERT INTO t VALUES ('x')")
	db.Close()

	svc, err := New(filepath.Join(xdg, "sessionbridge", "config.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Atomic running-app check: if Antigravity is running, Claude Code sessions in the same batch must NOT be deleted either.
	svc.procsLister = func() ([]proc.Process, error) {
		return []proc.Process{{PID: 999999, Name: "antigravity", Exe: "/opt/Antigravity/antigravity"}}, nil
	}
	if _, err := svc.DeleteSessions(DeleteSessionsRequest{
		Keys:        []string{"claude-code:sess-a", "antigravity:ag-batch"},
		ConfirmStep: 2,
		ConfirmText: "DELETE",
	}); err == nil || !strings.Contains(err.Error(), "close these apps") {
		t.Fatalf("expected atomic busy-app refusal, got %v", err)
	}
	if _, err := os.Stat(cc1); err != nil {
		t.Fatalf("expected %s to remain untouched on atomic refusal: %v", cc1, err)
	}

	svc.procsLister = func() ([]proc.Process, error) { return nil, nil }

	// Step/text enforcement
	if _, err := svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{"claude-code:sess-a"}, ConfirmStep: 1, ConfirmText: "DELETE"}); err == nil {
		t.Fatal("expected ConfirmStep=1 rejection")
	}
	if _, err := svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{"claude-code:sess-a"}, ConfirmStep: 2, ConfirmText: "nope"}); err == nil {
		t.Fatal("expected bad ConfirmText rejection")
	}

	// Execute batch across claude-code + antigravity + one already-missing key.
	var events []progress.Event
	res, err := svc.DeleteSessions(DeleteSessionsRequest{
		Keys:        []string{"claude-code:sess-a", "antigravity:ag-batch", "claude-code:sess-a", "claude-code:missing"},
		ConfirmStep: 2,
		ConfirmText: "DELETE",
		Progress:    func(ev progress.Event) { events = append(events, ev) },
	})
	if err != nil {
		t.Fatal(err)
	}
	// One step per deleted session, then a final 2/2 so the GUI bar reaches 100%.
	if len(events) != 3 || events[0].Index != 0 || events[2].Index != 2 || events[2].Total != 2 {
		t.Fatalf("unexpected progress events: %+v", events)
	}
	if len(res.Deleted) != 2 || res.FilesRemoved < 2 {
		t.Fatalf("unexpected batch result: %+v", res)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "missing") {
		t.Fatalf("expected 1 warning for missing key, got %+v", res.Warnings)
	}
	for _, gone := range []string{cc1, agDB} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("expected %s deleted", gone)
		}
	}
	if _, err := os.Stat(cc2); err != nil {
		t.Errorf("unselected %s should remain: %v", cc2, err)
	}
}

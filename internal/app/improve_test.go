package app

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/sftptest"
	"sessionbridge/internal/sqlitesnap"
)

func TestDeleteCanBeUndoneAndSyncDoesNotBringItBack(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	dir := filepath.ToSlash(filepath.Join(root, "sync"))
	a, b := newTestMachine(t, host, port, dir), newTestMachine(t, host, port, dir)
	now := time.Now().Truncate(time.Second)
	a.write(6, "from A", now.Add(-time.Hour))
	a.sync()

	// A subagent folder belongs to the chat and must travel with it.
	sub := filepath.Join(filepath.Dir(a.chatPath()), "chat1", "subagents", "x.jsonl")
	writeFile(t, sub, "{}\n")
	svc := a.use()
	if _, err := svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{conflictKey}}); err == nil {
		t.Fatal("a permanent delete must still ask for the typed confirmation")
	}
	res, err := svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{conflictKey}, Keep: true})
	if err != nil || res.Journal == "" {
		t.Fatalf("%+v %v", res, err)
	}
	if fileThere(a.chatPath()) || fileThere(sub) {
		t.Fatal("chat still on disk")
	}
	if r := a.sync(); r.PulledSessions != 0 || fileThere(a.chatPath()) {
		t.Fatalf("sync brought the deleted chat back: %+v", r)
	}

	js, err := svc.ListJournals()
	if err != nil || len(js) != 1 || js[0].Kind != "delete" || js[0].Title == "" {
		t.Fatalf("%+v %v", js, err)
	}
	if _, err := svc.Rollback(js[0].Path, true, nil); err != nil {
		t.Fatal(err)
	}
	if a.lines() != 6 || !fileThere(sub) {
		t.Fatal("undo did not bring everything back")
	}
	if js, _ := svc.ListJournals(); len(js) != 0 {
		t.Fatalf("an undone delete is still offered: %+v", js)
	}

	// A copy that changed on the other computer after the delete is new, so it does come in.
	if _, err := a.use().DeleteSessions(DeleteSessionsRequest{Keys: []string{conflictKey}, Keep: true}); err != nil {
		t.Fatal(err)
	}
	b.sync()
	b.write(9, "from B", time.Now().Add(time.Minute))
	b.sync()
	if r := a.sync(); r.PulledSessions != 1 || a.lines() != 9 {
		t.Fatalf("a newer copy should come in: %+v", r)
	}
	// Undoing now must not replace it.
	js, _ = a.svc.ListJournals()
	var del string
	for _, j := range js {
		if j.Kind == "delete" {
			del = j.Path
		}
	}
	if r, err := a.svc.Rollback(del, true, nil); err != nil || len(r.Warnings) == 0 || a.lines() != 9 {
		t.Fatalf("undo replaced a newer chat: %+v %v, %d messages", r, err, a.lines())
	}
}

func TestUndoDeleteKeepsNewerIndexRows(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	m := newTestMachine(t, host, port, filepath.ToSlash(filepath.Join(root, "sync")))
	data := filepath.Join(m.home, ".gemini", "antigravity")
	id := "11111111-1111-1111-1111-111111111111"
	conv := filepath.Join(data, "conversations", id+".db")
	idx := filepath.Join(data, "conversation_summaries.db")
	makeSQLite(t, conv, `CREATE TABLE steps (idx INTEGER)`)
	makeSQLite(t, idx, `CREATE TABLE conversation_summaries (conversation_id TEXT PRIMARY KEY, title TEXT, preview TEXT, step_count INTEGER, workspace_uris TEXT, last_modified_time TEXT)`,
		`INSERT INTO conversation_summaries VALUES ('`+id+`','Old chat','',12,'[]','2026-12-01 10:00:00')`)
	if _, err := m.svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{"antigravity:" + id}, Keep: true}); err != nil {
		t.Fatal(err)
	}
	makeSQLite(t, idx, `INSERT INTO conversation_summaries VALUES ('later','Later chat','',3,'[]','2026-12-02 10:00:00')`)
	js, _ := m.svc.ListJournals()
	if len(js) != 1 {
		t.Fatalf("%+v", js)
	}
	if _, err := m.svc.Rollback(js[0].Path, true, nil); err != nil {
		t.Fatal(err)
	}
	rows, err := sqlitesnap.ReadRows(idx, "conversation_summaries", "conversation_id")
	if err != nil || len(rows) != 2 || rows[id]["title"].String() != "Old chat" || !fileThere(conv) {
		t.Fatalf("rows %v err %v", rows, err)
	}
}

func TestSyncOnlyChosenChats(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	m := newTestMachine(t, host, port, filepath.ToSlash(filepath.Join(root, "sync")))
	m.write(4, "", time.Now().Add(-time.Hour))
	other := filepath.Join(filepath.Dir(m.chatPath()), "chat2.jsonl")
	writeFile(t, other, `{"type":"user","cwd":"/w/app","message":{"content":"second chat"}}`+"\n")
	res, err := m.svc.RunSync(context.Background(), SyncRequest{Pull: true, Push: true, Only: []string{conflictKey}}, nil)
	if err != nil || res.PushedSessions != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	st, err := m.svc.SyncStatus(context.Background())
	if err != nil || len(st.LocalNewer) != 1 || st.LocalNewer[0].Key != "claude-code:chat2" {
		t.Fatalf("%+v %v", st, err)
	}
	if st.ClockAhead != 0 {
		t.Fatalf("clock warning on the same clock: %d", st.ClockAhead)
	}
}

func TestSearchChats(t *testing.T) {
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	m := newTestMachine(t, host, port, filepath.ToSlash(filepath.Join(root, "sync")))
	writeFile(t, m.chatPath(), `{"type":"user","cwd":"/w/app","message":{"content":"title"}}`+"\n"+
		`{"type":"assistant","message":{"content":"`+strings.Repeat("é ", 60)+`The Überweisung failed twice"}}`+"\n"+
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"hidden output"}]}}`+"\n")
	for q, want := range map[string]int{"ÜBERWEISUNG": 1, "failed twice": 1, "hidden output": 0, "  ": 0, "nothing": 0} {
		hits, err := m.svc.SearchChats(context.Background(), q)
		if err != nil || len(hits) != want {
			t.Errorf("%q: %+v %v", q, hits, err)
		}
		if want == 1 && len(hits) == 1 && !strings.Contains(hits[0].Snippet, "failed twice") {
			t.Errorf("snippet %q", hits[0].Snippet)
		}
	}
}

func fileThere(p string) bool { _, err := os.Stat(p); return err == nil }

func makeSQLite(t *testing.T, path string, stmts ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", sqlitesnap.URI(path, ""))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

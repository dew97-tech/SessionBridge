package app

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/config"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/sftptest"
)

var bg = context.Background()

func twoMachines(t *testing.T) (a, b *testMachine) {
	t.Helper()
	root := t.TempDir()
	host, port := sftptest.Start(t, root, "u", "pw")
	dir := filepath.ToSlash(filepath.Join(root, "sync"))
	return newTestMachine(t, host, port, dir), newTestMachine(t, host, port, dir)
}

func foreignOS() string {
	if runtime.GOOS == "windows" {
		return "linux"
	}
	return "windows"
}

// uploadForeign backs the chats up as if this machine ran the other operating system.
func (m *testMachine) uploadForeign(keys ...string) {
	m.t.Helper()
	sum, err := m.use().RunBackup(bg, BackupRequest{Sessions: keys}, nil)
	if err != nil {
		m.t.Fatal(err)
	}
	stage := m.t.TempDir()
	mf, err := archive.Extract(sum.ArchivePath, stage, func(archive.FileEntry) bool { return true })
	if err != nil {
		m.t.Fatal(err)
	}
	mf.OS = foreignOS()
	if err := archive.Write(sum.ArchivePath, stage, mf); err != nil {
		m.t.Fatal(err)
	}
	if _, err := m.svc.RemoteUpload(bg, sum.ArchivePath, nil); err != nil {
		m.t.Fatal(err)
	}
}

func (m *testMachine) ag(rel string) string {
	return filepath.Join(m.home, ".gemini", "antigravity", filepath.FromSlash(rel))
}

func execDB(t *testing.T, path string, stmts ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

const summariesSchema = `CREATE TABLE IF NOT EXISTS conversation_summaries (conversation_id TEXT PRIMARY KEY, title TEXT, step_count INTEGER, last_user_input_time DATETIME, last_modified_time DATETIME)`

// agChat adds or replaces an Antigravity conversation and its index row.
func (m *testMachine) agChat(id, title string, day int) {
	m.t.Helper()
	at := fmt.Sprintf("2026-12-%02d 10:00:00", day)
	execDB(m.t, m.ag("conversations/"+id+".db"), "CREATE TABLE IF NOT EXISTS s(x)", "INSERT INTO s VALUES('"+title+"')")
	execDB(m.t, m.ag("conversation_summaries.db"), summariesSchema,
		fmt.Sprintf("INSERT OR REPLACE INTO conversation_summaries VALUES('%s','%s',5,'%s','%s')", id, title, at, at))
}

func (m *testMachine) agTitles() map[string]string {
	m.t.Helper()
	db, err := sql.Open("sqlite", m.ag("conversation_summaries.db"))
	if err != nil {
		m.t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT conversation_id, title FROM conversation_summaries")
	if err != nil {
		m.t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			m.t.Fatal(err)
		}
		out[id] = title
	}
	return out
}

func damageDB(t *testing.T, path string) {
	t.Helper()
	bad := "SQLite format 3\x00" + strings.Repeat("garbage!", 1000)
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A chat that cannot be read must not count as backed up, nor push its last good copy off the server.
func TestUnreadableChatIsNotCountedAsBackedUp(t *testing.T) {
	a, _ := twoMachines(t)
	a.agChat("conv1", "good", 1)
	cfg := a.svc.Config()
	cfg.Remote.KeepLast = 1
	if err := a.svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	a.sync()

	a.agChat("conv1", "good", 2) // newer, then damaged
	damageDB(t, a.ag("conversations/conv1.db"))
	a.write(4, "", time.Now())
	res := a.sync()
	if !res.Pushed || res.PushedSessions != 1 || res.FailedSessions != 1 {
		t.Fatalf("want the healthy chat uploaded and the damaged one reported: %+v", res)
	}
	if !strings.Contains(strings.Join(res.Warnings, "\n"), "could not be read") {
		t.Fatalf("no warning: %v", res.Warnings)
	}
	good := false
	list, err := a.svc.RemoteList(bg)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range list {
		for _, se := range r.Manifest.Sessions {
			if se.Key == "antigravity:conv1" {
				good = good || se.HasChat()
				if !se.HasChat() {
					t.Fatalf("%s lists a chat it does not hold", r.Name)
				}
			}
		}
	}
	if !good {
		t.Fatal("retention deleted the last good copy")
	}
	st, err := a.svc.SyncStatus(bg)
	if err != nil {
		t.Fatal(err)
	}
	if st.InSync || st.BackedUpStatus["antigravity:conv1"] != "outdated" {
		t.Fatalf("damaged chat shown as backed up: %v", st.BackedUpStatus)
	}
	// With nothing else left to do, sync must say it failed.
	if _, err := a.svc.RunSync(bg, SyncRequest{Pull: true, Push: true}, nil); err == nil {
		t.Fatal("a sync that achieved nothing reported success")
	}
}

// A Claude Code chat can carry a Claude Desktop entry; a computer without Claude Desktop still gets the chat.
func TestSyncWithoutTheLinkedDesktopApp(t *testing.T) {
	for _, cross := range []bool{false, true} {
		t.Run(fmt.Sprintf("cross=%v", cross), func(t *testing.T) {
			if runtime.GOOS != "linux" {
				t.Skip("uses the Linux Claude Desktop folder")
			}
			a, b := twoMachines(t)
			a.write(4, "", time.Now().Add(-time.Hour))
			writeFile(t, filepath.Join(a.home, ".config/Claude/claude-code-sessions/o/u/local_1.json"),
				`{"sessionId":"local_1","cliSessionId":"chat1","title":"T","cwd":"/w/app"}`)
			if cross {
				a.uploadForeign(conflictKey)
			} else {
				a.sync()
			}
			writeFile(t, filepath.Join(b.home, ".claude/projects/-w-app/mine.jsonl"), `{"type":"user","cwd":"/w/app","message":{"content":"mine"}}`+"\n")
			list, err := b.use().RemoteList(bg)
			if err != nil {
				t.Fatal(err)
			}
			arch, err := b.svc.RemoteDownload(bg, list[0].Name, false, nil)
			if err != nil {
				t.Fatal(err)
			}
			rep, err := b.svc.PreflightRestore(RestoreRequest{Archive: arch, Sessions: []string{conflictKey}})
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range rep.Checks {
				if c.Status == "block" {
					t.Fatalf("the restore wizard refuses the chat: %+v", c)
				}
			}
			res := b.sync()
			if res.PulledSessions != 1 || !res.Pushed || res.FailedSessions != 0 {
				t.Fatalf("%+v", res)
			}
			if b.lines() != 4 {
				t.Fatal("the chat did not arrive")
			}
			if !strings.Contains(strings.Join(res.Warnings, "\n"), "without their") {
				t.Fatalf("the missing entry was not mentioned: %v", res.Warnings)
			}
			if _, err := os.Stat(filepath.Join(b.home, ".config/Claude")); err == nil {
				t.Fatal("created a folder for an app that is not installed")
			}
		})
	}
}

// One damaged server backup must not stop the other chats in either direction.
func TestSyncContinuesPastADamagedBackup(t *testing.T) {
	a, b := twoMachines(t)
	a.write(4, "", time.Now().Add(-time.Hour))
	a.sync()
	writeFile(t, filepath.Join(a.home, ".claude/projects/-w-app/chat2.jsonl"), `{"type":"user","cwd":"/w/app","message":{"content":"two"}}`+"\n")
	second := a.sync()
	f, err := os.OpenFile(filepath.FromSlash(second.PushedArchive), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte("damaged!"), 40); err != nil {
		t.Fatal(err)
	}
	f.Close()
	writeFile(t, filepath.Join(b.home, ".claude/projects/-w-app/mine.jsonl"), `{"type":"user","cwd":"/w/app","message":{"content":"mine"}}`+"\n")
	res := b.sync()
	if res.PulledSessions != 1 || !res.Pushed || res.FailedSessions != 1 {
		t.Fatalf("%+v", res)
	}
}

func TestUndoTwiceKeepsTheChat(t *testing.T) {
	_, b := diverge(t)
	if err := b.use().ResolveConflict(bg, conflictKey, "server", nil); err != nil {
		t.Fatal(err)
	}
	js, err := b.svc.ListJournals()
	if err != nil || len(js) == 0 {
		t.Fatal("no undo record", err)
	}
	newest := js[0].Path
	if _, err := b.svc.Rollback(newest, true, nil); err != nil {
		t.Fatal(err)
	}
	if b.lines() != 12 {
		t.Fatalf("undo brought back %d lines, want 12", b.lines())
	}
	if _, err := b.svc.Rollback(newest, true, nil); err == nil || !strings.Contains(err.Error(), "already undone") {
		t.Fatalf("second undo: %v", err)
	}
	// Even with the record back under its old name, the original must stay in place.
	if err := os.Rename(newest+".undone", newest); err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.Rollback(newest, true, nil); err != nil {
		t.Fatal(err)
	}
	if b.lines() != 12 {
		t.Fatal("undoing again removed the original chat")
	}
}

// protoIndex builds a summaries file with one map entry per id.
func protoIndex(entries ...[2]string) []byte {
	field := func(b []byte, tag byte, v []byte) []byte {
		b = append(b, tag)
		b = binary.AppendUvarint(b, uint64(len(v)))
		return append(b, v...)
	}
	var out []byte
	for _, e := range entries {
		entry := field(field(nil, 0x0a, []byte(e[0])), 0x12, []byte(e[1]))
		out = field(out, 0x0a, entry)
	}
	return out
}

func TestUndoKeepsIndexEntriesOfOtherChats(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy=%v", legacy), func(t *testing.T) {
			a, b := twoMachines(t)
			a.agChat("changed", "from A", 5)
			a.agChat("added", "added by restore", 5)
			b.agChat("changed", "original", 1)
			a.sync()
			if res, err := b.use().RunSync(bg, SyncRequest{Pull: true}, nil); err != nil || res.PulledSessions != 2 {
				t.Fatalf("%+v %v", res, err)
			}
			if got := b.agTitles(); got["changed"] != "from A" || got["added"] == "" {
				t.Fatalf("restore did not update the index: %v", got)
			}
			b.agChat("later", "written after the restore", 9)
			js, _ := b.svc.ListJournals()
			if legacy { // records written before the changed chats were listed in them
				raw, err := os.ReadFile(js[0].Path)
				if err != nil {
					t.Fatal(err)
				}
				var j map[string]any
				if err := json.Unmarshal(raw, &j); err != nil {
					t.Fatal(err)
				}
				for _, s := range j["db_snapshots"].([]any) {
					delete(s.(map[string]any), "keys")
				}
				raw, _ = json.Marshal(j)
				if err := os.WriteFile(js[0].Path, raw, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := b.svc.Rollback(js[0].Path, true, nil); err != nil {
				t.Fatal(err)
			}
			got := b.agTitles()
			if len(got) != 2 || got["changed"] != "original" || got["later"] != "written after the restore" {
				t.Fatalf("index after undo: %v", got)
			}
		})
	}
}

func TestProtobufPutBack(t *testing.T) {
	before := protoIndex([2]string{"changed", "original"}, [2]string{"dropped", "x"})
	live := protoIndex([2]string{"changed", "restored"}, [2]string{"added", "y"}, [2]string{"later", "z"})
	got, ok := pathmap.ProtobufPutBack(live, before, []string{"changed", "added", "dropped"})
	want := protoIndex([2]string{"changed", "original"}, [2]string{"later", "z"}, [2]string{"dropped", "x"})
	if !ok || string(got) != string(want) {
		t.Fatalf("ok=%v got %q want %q", ok, got, want)
	}
	if _, ok := pathmap.ProtobufPutBack([]byte{0xff}, before, nil); ok {
		t.Fatal("accepted a damaged file")
	}
}

func TestUndoKeepsBothFilesOfTheSameName(t *testing.T) {
	a, b := twoMachines(t)
	for day, m := range map[int]*testMachine{5: a, 1: b} {
		for _, id := range []string{"c1", "c2"} {
			m.agChat(id, id, day)
			f := m.ag("brain/" + id + "/task.md")
			writeFile(t, f, fmt.Sprintf("task of %s day %d", id, day))
			at := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(f, at, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	a.sync()
	if _, err := b.use().RunSync(bg, SyncRequest{Pull: true}, nil); err != nil {
		t.Fatal(err)
	}
	res, err := b.svc.Rollback("", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(res.UndoneDir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), "task.md") {
			raw, _ := os.ReadFile(filepath.Join(res.UndoneDir, e.Name()))
			got = append(got, string(raw))
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"task of c1 day 5", "task of c2 day 5"}) {
		t.Fatalf("set aside: %q", got)
	}
}

func TestOtherProcessKeepsDeletedRecord(t *testing.T) {
	a, _ := twoMachines(t)
	a.write(6, "x", time.Now().Add(-time.Hour))
	writeFile(t, filepath.Join(a.home, ".claude/projects/-w-app/other.jsonl"), `{"type":"user","cwd":"/w/app","message":{"content":"other"}}`+"\n")
	a.sync()
	other, err := New(a.svc.cfgPath) // e.g. auto-sync waiting at its popup
	if err != nil {
		t.Fatal(err)
	}
	other.procsLister = a.svc.procsLister
	if _, err := a.svc.DeleteSessions(DeleteSessionsRequest{Keys: []string{conflictKey}, Keep: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := other.RunBackup(bg, BackupRequest{Sessions: []string{"claude-code:other"}}, nil); err != nil {
		t.Fatal(err)
	}
	st, err := config.LoadState(config.StatePath(a.svc.cfgPath))
	if err != nil || st.Deleted[conflictKey].IsZero() || len(st.VerifiedArchives) < 2 {
		t.Fatalf("records lost: %+v %v", st, err)
	}
	res, err := other.RunSync(bg, SyncRequest{Pull: true, Push: true}, nil)
	if err != nil || res.PulledSessions != 0 {
		t.Fatalf("deleted chat came back: %+v %v", res, err)
	}
}

func TestStateUpdatesDoNotOverwriteEachOther(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := config.UpdateState(path, config.State{}, func(st *config.State) {
				st.VerifiedArchives[fmt.Sprint(i)] = time.Now()
			}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	st, err := config.LoadState(path)
	if err != nil || len(st.VerifiedArchives) != 40 {
		t.Fatalf("%d of 40 records kept, %v", len(st.VerifiedArchives), err)
	}
}

func TestTwoRestoresInTheSameSecond(t *testing.T) {
	t.Run("antigravity", func(t *testing.T) {
		a, b := twoMachines(t)
		a.agChat("c1", "One", 1)
		a.sync()
		a.agChat("c2", "Two", 2)
		a.sync()
		b.agChat("own", "Own", 1)
		checkBothUndoable(t, b)
	})
	t.Run("claude-code", func(t *testing.T) {
		a, b := twoMachines(t)
		a.write(4, "", time.Now().Add(-time.Hour))
		a.sync()
		writeFile(t, filepath.Join(a.home, ".claude/projects/-w-app/chat2.jsonl"), `{"type":"user","cwd":"/w/app","message":{"content":"two"}}`+"\n")
		a.sync()
		checkBothUndoable(t, b)
	})
}

func checkBothUndoable(t *testing.T, b *testMachine) {
	t.Helper()
	time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(time.Second))) // both land in one second
	res, err := b.use().RunSync(bg, SyncRequest{Pull: true}, nil)
	if err != nil || res.PulledSessions != 2 {
		t.Fatalf("%+v %v", res, err)
	}
	if js, _ := b.svc.ListJournals(); len(js) != 2 {
		t.Fatalf("%d undo records for 2 restores", len(js))
	}
}

func TestProjectMemorySettlesAcrossSystems(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the mapped folder is a Linux one")
	}
	a, b := twoMachines(t)
	dir := filepath.Join(a.home, ".claude/projects/C--w-app")
	writeFile(t, filepath.Join(dir, "chat1.jsonl"), `{"type":"user","cwd":"C:\\w\\app","message":{"content":"hi"}}`+"\n")
	writeFile(t, filepath.Join(dir, "memory/MEMORY.md"), "note")
	a.uploadForeign(conflictKey, "claude-code:memory:C--w-app")
	cfg := b.svc.Config()
	cfg.PathMap = pathmap.Map{{Windows: `C:\w`, Linux: "/w"}}
	if err := b.svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if res := b.sync(); res.PulledSessions != 2 {
		t.Fatalf("%+v", res)
	}
	mem := filepath.Join(b.home, ".claude/projects/-w-app/memory/MEMORY.md")
	if got, _ := os.ReadFile(mem); string(got) != "note" {
		t.Fatalf("memory not restored: %q", got)
	}
	if res := b.sync(); res.PulledSessions != 0 || res.Pushed {
		t.Fatalf("second sync had work left: %+v", res)
	}
	if st, err := b.svc.SyncStatus(bg); err != nil || !st.InSync {
		t.Fatalf("not in sync: %+v %v", st, err)
	}
	// A newer note from the other system still arrives.
	writeFile(t, filepath.Join(dir, "memory/MEMORY.md"), "newer note")
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(dir, "memory/MEMORY.md"), later, later); err != nil {
		t.Fatal(err)
	}
	a.uploadForeign("claude-code:memory:C--w-app")
	if res := b.sync(); res.PulledSessions != 1 {
		t.Fatalf("%+v", res)
	}
	if got, _ := os.ReadFile(mem); string(got) != "newer note" {
		t.Fatalf("got %q", got)
	}
}

// A silent server is not a wrong password.
func TestSilentServerMessage(t *testing.T) {
	a, _ := twoMachines(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	c := a.svc.Config()
	c.Remote.Port = ln.Addr().(*net.TCPAddr).Port
	if err := a.svc.SaveConfig(c); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(bg, 200*time.Millisecond)
	defer cancel()
	_, err = a.use().RemoteTest(ctx)
	if got := FriendlyError(err).Summary; got != "Your server did not answer in time." {
		t.Fatalf("got %q for %v", got, err)
	}
}

func TestLocalKeyOfProjectMemory(t *testing.T) {
	pm := pathmap.Map{{Windows: `c:\w`, Linux: "/w"}}
	mem := func(dir, project string) archive.SessionEntry {
		return archive.SessionEntry{Key: "claude-code:memory:" + dir, Profile: "claude-code", Format: "memory", ProjectPath: project}
	}
	locals := []catalog.Session{{Key: "claude-code:memory:C--w-app"}}
	for _, tc := range []struct {
		se         archive.SessionEntry
		from, here string
		want       string
	}{
		{mem("C--w-app", `C:\w\app`), "windows", "linux", "claude-code:memory:-w-app"},
		{mem("-w-app", "/w/app"), "linux", "windows", "claude-code:memory:C--w-app"}, // folder case differs from the mapping
		{mem("-w-app", "/w/app"), "linux", "linux", "claude-code:memory:-w-app"},
		{mem("-x-app", "/x/app"), "linux", "windows", "claude-code:memory:-x-app"}, // no matching folder
		{archive.SessionEntry{Key: "claude-code:id", Profile: "claude-code", Format: "jsonl", ProjectPath: "/w/app"}, "linux", "windows", "claude-code:id"},
	} {
		if got := localKey(tc.se, tc.from, tc.here, pm, locals); got != tc.want {
			t.Errorf("%s from %s on %s: got %s, want %s", tc.se.Key, tc.from, tc.here, got, tc.want)
		}
	}
}

func TestPathMapEditsAndRemovalsSpread(t *testing.T) {
	a, b := twoMachines(t)
	set := func(m *testMachine, pm pathmap.Map) {
		t.Helper()
		c := m.svc.Config()
		c.PathMap = pm
		if err := m.svc.SaveConfig(c); err != nil {
			t.Fatal(err)
		}
	}
	syncMap := func(m *testMachine) string {
		t.Helper()
		res, err := m.use().SyncPathMap(bg)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range res.Pairs {
			out = append(out, p.Windows+"="+p.Linux)
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	want := func(m *testMachine, w string) {
		t.Helper()
		if got := syncMap(m); got != w {
			t.Fatalf("got %q, want %q", got, w)
		}
	}
	old := pathmap.Pair{Windows: `C:\old`, Linux: "/typo"}
	other := pathmap.Pair{Windows: `D:\x`, Linux: "/x"}
	set(a, pathmap.Map{old, other})
	want(a, `C:\old=/typo D:\x=/x`)
	want(b, `C:\old=/typo D:\x=/x`)

	set(a, pathmap.Map{{Windows: `C:\old`, Linux: "/fixed"}, other})
	want(a, `C:\old=/fixed D:\x=/x`)
	want(b, `C:\old=/fixed D:\x=/x`)

	set(a, pathmap.Map{{Windows: `C:\old`, Linux: "/fixed"}})
	want(a, `C:\old=/fixed`)
	want(b, `C:\old=/fixed`)

	// Different edits on both: the last one to sync wins, and both end up the same.
	set(a, pathmap.Map{{Windows: `C:\old`, Linux: "/a"}})
	set(b, pathmap.Map{{Windows: `C:\old`, Linux: "/b"}})
	want(a, `C:\old=/a`)
	want(b, `C:\old=/b`)
	want(a, `C:\old=/b`)

	set(a, nil)
	want(a, "")
	want(b, "")
}

// Without a record of an earlier sync, or with another server, nothing may be removed.
func TestPathMapFirstSyncOnlyAdds(t *testing.T) {
	a, _ := twoMachines(t)
	c := a.svc.Config()
	c.PathMap = pathmap.Map{{Windows: `C:\a`, Linux: "/a"}}
	c.PathMapBase = &config.PathMapBase{Server: "elsewhere:22/x", Local: c.PathMap, Remote: c.PathMap}
	if err := a.svc.SaveConfig(c); err != nil {
		t.Fatal(err)
	}
	rc, err := a.use().remoteClient()
	if err != nil {
		t.Fatal(err)
	}
	if err := rc.WritePathMap(bg, pathmap.Map{{Windows: `D:\b`, Linux: "/b"}}); err != nil {
		t.Fatal(err)
	}
	res, err := a.svc.SyncPathMap(bg)
	if err != nil || len(res.Pairs) != 2 {
		t.Fatalf("%+v %v", res, err)
	}
	if rem, _, _ := rc.ReadPathMap(bg); len(rem) != 2 {
		t.Fatalf("server has %v", rem)
	}
}

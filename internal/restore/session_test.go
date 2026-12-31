package restore

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/archive"
	"sessionbridge/internal/backup"
	"sessionbridge/internal/catalog"
	"sessionbridge/internal/pathmap"
	"sessionbridge/internal/sqlitesnap"
)

const summarySchema = `CREATE TABLE conversation_summaries (conversation_id text, title text NOT NULL DEFAULT "",
 preview text NOT NULL DEFAULT "", step_count integer NOT NULL DEFAULT 0, last_modified_time datetime NOT NULL,
 workspace_uris text NOT NULL, last_user_input_time datetime NOT NULL, raw_summary blob, PRIMARY KEY (conversation_id))`

func execDB(t *testing.T, p string, qs ...string) {
	t.Helper()
	db, err := sql.Open("sqlite", sqlitesnap.URI(p, ""))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range qs {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

func setupSessions(t *testing.T) env {
	e := setup(t) // a.db, b.pb, brain/a, claude-code s1 (see restore_test.go)
	sdb := filepath.Join(e.ag, "conversation_summaries.db")
	os.Remove(sdb)
	execDB(t, sdb, "PRAGMA journal_mode=WAL", summarySchema,
		`INSERT INTO conversation_summaries VALUES ('a','Alpha conversation','',12,'2026-11-15 10:00:00.123+00:00','["file:///g%3A/Office%20Work/JB%20Site"]','2026-11-15 10:00:00.123+00:00',x'0a0b')`,
		`INSERT INTO conversation_summaries VALUES ('b','Beta','',3,'2026-11-01 10:00:00+00:00','[]','2026-11-01 10:00:00+00:00',NULL)`)
	write(t, filepath.Join(e.ag, "annotations", "a.pbtxt"), "note")
	write(t, filepath.Join(e.cc, "projects", "C--", "s1.jsonl"), `{"type":"custom-title","customTitle":"First task","sessionId":"s1"}`+"\n"+`{"type":"user","cwd":"C:\\work\\proj","message":{"content":"hi"}}`+"\n")
	write(t, filepath.Join(e.cc, "projects", "C--", "s2.jsonl"), `{"type":"user","cwd":"C:\\work\\proj","message":{"content":"second one"}}`+"\n")
	return e
}

func TestCatalogBackupRestoreSelectedSessions(t *testing.T) {
	e := setupSessions(t)

	ss, err := catalog.Scan(catalog.Options{})
	if err != nil {
		t.Fatal(err)
	}
	titles := map[string]string{}
	for _, s := range ss {
		titles[s.Key] = s.Title + " | " + s.Project
	}
	for key, want := range map[string]string{
		"antigravity:a": "Alpha conversation | JB Site", "antigravity:b": "Beta | (no workspace)",
		"claude-code:s1": "First task | proj", "claude-code:s2": "second one | proj",
	} {
		if titles[key] != want {
			t.Errorf("%s = %q, want %q (all: %v)", key, titles[key], want, titles)
		}
	}

	arch, m, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a", "claude-code:s1"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range m.Files {
		paths = append(paths, f.Path)
	}
	sort.Strings(paths)
	want := []string{"antigravity/data/annotations/a.pbtxt", "antigravity/data/brain/a/x.md", "antigravity/data/conversations/a.db", "claude-code/home/projects/C--/s1.jsonl"}
	if !m.Partial || len(m.Sessions) != 2 || strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("partial archive wrong: partial=%v sessions=%d files=%v", m.Partial, len(m.Sessions), paths)
	}

	// Damage/diverge the live state.
	os.Remove(filepath.Join(e.ag, "conversations", "a.db"))
	os.RemoveAll(filepath.Join(e.ag, "brain", "a"))
	sdb := filepath.Join(e.ag, "conversation_summaries.db")
	execDB(t, sdb, "DELETE FROM conversation_summaries WHERE conversation_id='a'")
	s1 := filepath.Join(e.cc, "projects", "C--", "s1.jsonl")
	write(t, s1, "{\"type\":\"user\",\"message\":{\"content\":\"overwritten\"}}\n")
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(s1, old, old) // live older than archive -> replaced
	ann := filepath.Join(e.ag, "annotations", "a.pbtxt")
	write(t, ann, "edited after backup")
	newer := time.Now().Add(time.Hour)
	os.Chtimes(ann, newer, newer) // live newer than archive -> kept
	write(t, filepath.Join(e.cc, "projects", "C--", "s3.jsonl"), "{}\n")

	res, err := Run(Options{Archive: arch, Yes: true, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	if v := dbVal(t, filepath.Join(e.ag, "conversations", "a.db")); v != "original" {
		t.Errorf("a.db = %q", v)
	}
	if read(t, filepath.Join(e.ag, "brain", "a", "x.md")) != "artifact" {
		t.Error("brain/a not restored")
	}
	if !strings.Contains(read(t, s1), "First task") {
		t.Error("older live s1 not replaced")
	}
	if read(t, ann) != "edited after backup" {
		t.Error("newer live annotation was overwritten")
	}
	kept := 0
	for _, rp := range res.Plan {
		kept += len(rp.Kept)
	}
	if kept != 1 {
		t.Errorf("plan kept %d files, want 1", kept)
	}
	for _, p := range []string{filepath.Join(e.cc, "projects", "C--", "s2.jsonl"), filepath.Join(e.cc, "projects", "C--", "s3.jsonl"), filepath.Join(e.ag, "conversations", "b.pb")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("unselected session disturbed: %s", p)
		}
	}
	rows, err := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id")
	if err != nil {
		t.Fatal(err)
	}
	a, ok := rows["a"]
	if !ok || a["title"].V != "Alpha conversation" || a["last_modified_time"].V != "2026-11-15 10:00:00.123+00:00" || a["step_count"].V != "12" || a["raw_summary"].V != "Cgs=" {
		t.Errorf("index row not restored exactly: %+v", a)
	}
	if _, ok := rows["b"]; !ok {
		t.Error("other index row lost")
	}
	if len(res.Quarantine) == 0 {
		t.Error("no quarantine recorded")
	}

	// Full backups carry a session index too.
	_, full, err := backup.Run(backup.Options{Profiles: []string{"antigravity", "claude-code"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Sessions) < 5 { // a, b, s1, s2, s3
		t.Errorf("full archive session index has %d entries", len(full.Sessions))
	}
}

func pbStr(num uint64, s string) []byte {
	return pbBytes(num, []byte(s))
}

func pbBytes(num uint64, payload []byte) []byte {
	var hdr [2 * binary.MaxVarintLen64]byte
	n := binary.PutUvarint(hdr[:], (num<<3)|2)
	n += binary.PutUvarint(hdr[n:], uint64(len(payload)))
	return append(hdr[:n], payload...)
}

func TestAntigravityRelocateRewritesProtobufMetadata(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Linux paths for same-OS Antigravity relocation")
	}
	e := setup(t)
	oldPath := "/home/david/Documents/office_works/seo"
	newPath := "/home/david/Documents/office"
	oldURI := "file://" + oldPath
	newURI := "file://" + newPath

	ws := pbStr(1, oldURI)
	trajMeta := bytes.Join([][]byte{pbBytes(1, ws), pbStr(6, "a"), pbStr(7, oldURI), pbStr(18, "source-proj-id-9999")}, nil)
	rawSummary := bytes.Join([][]byte{pbStr(1, "SEO Task"), pbBytes(9, ws), pbBytes(17, trajMeta)}, nil)

	targetWS := pbStr(1, newURI)
	targetMeta := bytes.Join([][]byte{pbBytes(1, targetWS), pbStr(6, "existing"), pbStr(7, newURI), pbStr(18, "target-proj-id-1111")}, nil)
	targetSummary := bytes.Join([][]byte{pbStr(1, "Existing Office Task"), pbBytes(9, targetWS), pbBytes(17, targetMeta)}, nil)

	adb := filepath.Join(e.ag, "conversations", "a.db")
	execDB(t, adb, "CREATE TABLE trajectory_metadata_blob (id TEXT PRIMARY KEY, data BLOB)")
	db, err := sql.Open("sqlite", sqlitesnap.URI(adb, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO trajectory_metadata_blob VALUES ('main', ?)", trajMeta); err != nil {
		t.Fatal(err)
	}
	db.Close()

	sdb := filepath.Join(e.ag, "conversation_summaries.db")
	os.Remove(sdb)
	execDB(t, sdb, summarySchema)
	db, err = sql.Open("sqlite", sqlitesnap.URI(sdb, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO conversation_summaries VALUES ('a','SEO Task','',6,'2026-11-24 10:00:00+00:00',?,'2026-11-24 10:00:00+00:00',?)`, `["`+oldURI+`"]`, rawSummary); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO conversation_summaries VALUES ('existing','Existing Office Task','',6,'2026-11-24 09:00:00+00:00',?,'2026-11-24 09:00:00+00:00',?)`, `["`+newURI+`"]`, targetSummary); err != nil {
		t.Fatal(err)
	}
	db.Close()

	cachePath := filepath.Join(e.ag, "agyhub_summaries_proto.pb")
	cacheData := bytes.Join([][]byte{
		pbBytes(1, bytes.Join([][]byte{pbStr(1, "a"), pbBytes(2, rawSummary)}, nil)),
		pbBytes(1, bytes.Join([][]byte{pbStr(1, "other"), pbBytes(2, rawSummary)}, nil)),
	}, nil)
	write(t, cachePath, string(cacheData))

	arch, _, err := backup.Run(backup.Options{Sessions: []string{"antigravity:a"}, Dest: e.dest, Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(adb)
	execDB(t, sdb, "DELETE FROM conversation_summaries WHERE conversation_id='a'")

	if _, err := Run(Options{
		Archive:    arch,
		Sessions:   []string{"antigravity:a"},
		Targets:    map[string]string{"antigravity:a": newPath},
		Yes:        true,
		SafetyDest: filepath.Join(e.dest, "pre"),
		Procs:      noProcs,
		Versions:   noVersions,
	}); err != nil {
		t.Fatal(err)
	}

	rows, err := sqlitesnap.ReadRows(sdb, "conversation_summaries", "conversation_id")
	if err != nil {
		t.Fatal(err)
	}
	if got := rows["a"]["workspace_uris"].V; got != `["`+newURI+`"]` {
		t.Errorf("workspace_uris = %s, want [%q]", got, newURI)
	}
	db, err = sql.Open("sqlite", sqlitesnap.URI(sdb, "mode=ro"))
	if err != nil {
		t.Fatal(err)
	}
	var gotRaw []byte
	if err := db.QueryRow("SELECT raw_summary FROM conversation_summaries WHERE conversation_id='a'").Scan(&gotRaw); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if bytes.Contains(gotRaw, []byte(oldURI)) || bytes.Count(gotRaw, []byte(newURI)) != 3 {
		t.Errorf("raw_summary URIs not rewritten: old=%v newCount=%d", bytes.Contains(gotRaw, []byte(oldURI)), bytes.Count(gotRaw, []byte(newURI)))
	}
	if gotPID := pathmap.ProtobufGetString(gotRaw, []uint64{17, 18}); gotPID != "target-proj-id-1111" {
		t.Errorf("raw_summary projectId = %q, want target-proj-id-1111", gotPID)
	}

	db, err = sql.Open("sqlite", sqlitesnap.URI(adb, "mode=ro"))
	if err != nil {
		t.Fatal(err)
	}
	var gotTraj []byte
	if err := db.QueryRow("SELECT data FROM trajectory_metadata_blob WHERE id='main'").Scan(&gotTraj); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if bytes.Contains(gotTraj, []byte(oldURI)) || bytes.Count(gotTraj, []byte(newURI)) != 2 {
		t.Errorf("trajectory_metadata_blob URIs not rewritten: old=%v newCount=%d", bytes.Contains(gotTraj, []byte(oldURI)), bytes.Count(gotTraj, []byte(newURI)))
	}
	if gotPID := pathmap.ProtobufGetString(gotTraj, []uint64{18}); gotPID != "target-proj-id-1111" {
		t.Errorf("trajectory_metadata_blob projectId = %q, want target-proj-id-1111", gotPID)
	}

	gotCache, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	exactNew := bytes.Count(gotCache, []byte(newURI)) - bytes.Count(gotCache, []byte(oldURI))
	if exactNew != 3 || bytes.Count(gotCache, []byte(oldURI)) != 3 {
		t.Errorf("agyhub_summaries_proto.pb want 3 new (for a) and 3 old (for other), got new=%d old=%d", exactNew, bytes.Count(gotCache, []byte(oldURI)))
	}
	if bytes.Count(gotCache, []byte("target-proj-id-1111")) != 1 || bytes.Count(gotCache, []byte("source-proj-id-9999")) != 1 {
		t.Errorf("agyhub_summaries_proto.pb projectId not updated selectively")
	}

	// Undo puts back the restored chat's entry and leaves one written since then alone.
	later := pbBytes(1, bytes.Join([][]byte{pbStr(1, "later"), pbBytes(2, rawSummary)}, nil))
	write(t, cachePath, string(gotCache)+string(later))
	js, err := ListJournals(filepath.Join(e.dest, "pre"))
	if err != nil || len(js) != 1 {
		t.Fatalf("%d journals, %v", len(js), err)
	}
	if _, err := Rollback(js[0].Path, true, noProcs, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(cachePath); !bytes.Equal(got, append(slices.Clone(cacheData), later...)) {
		t.Error("undo did not put the .pb index back entry by entry")
	}
}

func TestSessionRestoreRefusesNonChatFiles(t *testing.T) {
	e := setupSessions(t)
	for _, evil := range []string{"claude-code/home/settings.json", "claude-code/home/hooks/x.sh", "claude-code/home/projects/x.sh", "claude-desktop/data/claude_desktop_config.json", "antigravity/data/mcp_config.json"} {
		stage := t.TempDir()
		write(t, filepath.Join(stage, filepath.FromSlash(evil)), "{}")
		sz, h, _ := archive.HashFile(filepath.Join(stage, filepath.FromSlash(evil)))
		m := &archive.Manifest{Format: archive.Format, OS: runtime.GOOS, Partial: true,
			Profiles: []archive.ProfileEntry{{Name: strings.SplitN(evil, "/", 2)[0]}},
			Sessions: []archive.SessionEntry{{Key: "claude-code:x", Profile: "claude-code", ID: "x", Title: "Nice chat", Files: []string{evil}}},
			Files:    []archive.FileEntry{{Path: evil, Size: sz, SHA256: h, Kind: archive.KindFile}}}
		arch := filepath.Join(t.TempDir(), "evil"+archive.Ext)
		if err := archive.Write(arch, stage, m); err != nil {
			t.Fatal(err)
		}
		_, err := Run(Options{Archive: arch, Yes: true, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions})
		if err == nil || !strings.Contains(err.Error(), "not a chat file") {
			t.Errorf("%s: err = %v", evil, err)
		}
	}
}

func TestFullRestoreKeepsReplacedEnvFile(t *testing.T) {
	e := setupSessions(t)
	rel := "claude-code/home/skills/a/.env"
	stage := t.TempDir()
	write(t, filepath.Join(stage, filepath.FromSlash(rel)), "A=old")
	sz, h, _ := archive.HashFile(filepath.Join(stage, filepath.FromSlash(rel)))
	m := &archive.Manifest{Format: archive.Format, OS: runtime.GOOS,
		Profiles: []archive.ProfileEntry{{Name: "claude-code", Roots: []archive.RootEntry{{ID: "home", Path: e.cc}}}},
		Files:    []archive.FileEntry{{Path: rel, Size: sz, SHA256: h, Kind: archive.KindFile}}}
	arch := filepath.Join(t.TempDir(), "old"+archive.Ext)
	if err := archive.Write(arch, stage, m); err != nil {
		t.Fatal(err)
	}
	live := filepath.Join(e.cc, "skills", "a", ".env")
	write(t, live, "A=live")
	res, err := Run(Options{Archive: arch, Yes: true, SafetyDest: filepath.Join(e.dest, "pre"), Procs: noProcs, Versions: noVersions})
	if err != nil {
		t.Fatal(err)
	}
	if read(t, live) != "A=old" {
		t.Error("older archive no longer restores its .env")
	}
	found := false
	for _, q := range res.Quarantine {
		if b, err := os.ReadFile(filepath.Join(q, "skills", "a", ".env")); err == nil && string(b) == "A=live" {
			found = true
		}
	}
	if !found {
		t.Errorf("replaced .env was not kept: %v", res.Quarantine)
	}
}

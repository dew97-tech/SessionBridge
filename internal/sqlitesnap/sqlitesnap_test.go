package sqlitesnap

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func count(t *testing.T, path, q string) int {
	t.Helper()
	db, err := sql.Open("sqlite", URI(path, "mode=ro"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The writer keeps its connection open with autocheckpoint off, so committed rows exist
// only in the -wal file: a naive copy of the .db would lose them.
func TestSnapshotIncludesUncheckpointedWAL(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "with space.db")
	w, err := sql.Open("sqlite", URI(src, ""))
	if err != nil {
		t.Fatal(err)
	}
	w.SetMaxOpenConns(1)
	defer w.Close()
	mustExec(t, w, "PRAGMA journal_mode=WAL")
	mustExec(t, w, "PRAGMA wal_autocheckpoint=0")
	mustExec(t, w, "PRAGMA user_version=7")
	mustExec(t, w, "CREATE TABLE t(x)")
	mustExec(t, w, "CREATE VIRTUAL TABLE f USING fts5(body)")
	for i := 0; i < 200; i++ {
		mustExec(t, w, "INSERT INTO t VALUES (?)", i)
	}
	if st, err := os.Stat(src + "-wal"); err != nil || st.Size() == 0 {
		t.Fatalf("expected non-empty WAL: %v", err)
	}
	for _, live := range []bool{false, true} {
		dst := filepath.Join(dir, map[bool]string{false: "closed.db", true: "live.db"}[live])
		info, err := Snapshot(src, dst, live)
		if err != nil {
			t.Fatalf("live=%v: %v", live, err)
		}
		if n := count(t, dst, "SELECT count(*) FROM t"); n != 200 {
			t.Errorf("live=%v: rows=%d want 200", live, n)
		}
		if info.UserVersion != 7 || !IsSQLite(dst) {
			t.Errorf("live=%v: info=%+v", live, info)
		}
		for _, s := range Sidecars {
			if _, err := os.Stat(dst + s); err == nil {
				t.Errorf("live=%v: snapshot left sidecar %s", live, s)
			}
		}
	}
}

// A bad row must leave the table untouched (all or nothing).
func TestUpsertRowsIsAtomic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.db")
	db, _ := sql.Open("sqlite", URI(p, ""))
	mustExec(t, db, "CREATE TABLE s (id TEXT PRIMARY KEY, n INTEGER NOT NULL)")
	db.Close()
	good := Row{"id": {T: "s", V: "a"}, "n": {T: "i", V: "1"}}
	bad := Row{"id": {T: "s", V: "b"}, "n": {T: "n"}} // NULL into NOT NULL
	if err := UpsertRows(p, "s", []Row{good, bad}); err == nil {
		t.Fatal("want error for NOT NULL violation")
	}
	if n := count(t, p, "SELECT count(*) FROM s"); n != 0 {
		t.Fatalf("partial write: %d rows", n)
	}
	if err := UpsertRows(p, "s", []Row{good}); err != nil || count(t, p, "SELECT count(*) FROM s") != 1 {
		t.Fatalf("good upsert: %v", err)
	}
}

func TestRedactAndCarryOver(t *testing.T) {
	dir := t.TempDir()
	snap, live := filepath.Join(dir, "snap.vscdb"), filepath.Join(dir, "live.vscdb")
	for _, p := range []string{snap, live} {
		db, _ := sql.Open("sqlite", URI(p, ""))
		mustExec(t, db, "CREATE TABLE ItemTable (key TEXT UNIQUE ON CONFLICT REPLACE, value BLOB)")
		mustExec(t, db, "INSERT INTO ItemTable VALUES ('ui.theme','dark')")
		db.Close()
	}
	db, _ := sql.Open("sqlite", URI(snap, ""))
	mustExec(t, db, "INSERT INTO ItemTable VALUES ('antigravityUnifiedStateSync.oauthToken','SUPERSECRET-OLD')")
	db.Close()
	db, _ = sql.Open("sqlite", URI(live, ""))
	mustExec(t, db, "INSERT INTO ItemTable VALUES ('antigravityUnifiedStateSync.oauthToken','LIVE-TOKEN')")
	db.Close()

	keys, err := Redact(snap, "ItemTable", "key", `(?i)oauth|token`)
	if err != nil || len(keys) != 1 {
		t.Fatalf("redact: %v %v", keys, err)
	}
	raw, _ := os.ReadFile(snap)
	if bytes.Contains(raw, []byte("SUPERSECRET-OLD")) {
		t.Fatal("secret bytes survived in file after redact")
	}
	if n, err := CarryOver(live, snap, "ItemTable", "key", `(?i)oauth|token`); err != nil || n != 1 {
		t.Fatalf("carry: %d %v", n, err)
	}
	if count(t, snap, "SELECT count(*) FROM ItemTable WHERE value='LIVE-TOKEN'") != 1 || count(t, snap, "SELECT count(*) FROM ItemTable") != 2 {
		t.Fatal("carry-over did not restore live token")
	}
}

func TestRewriteBlobs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "conv.db")
	db, err := sql.Open("sqlite", URI(p, ""))
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "CREATE TABLE trajectory_metadata_blob (id TEXT PRIMARY KEY, data BLOB)")
	mustExec(t, db, "INSERT INTO trajectory_metadata_blob VALUES ('main', ?)", []byte("old-blob"))
	db.Close()

	if err := RewriteBlobs(p, "no_such_table", "data", func(b []byte) ([]byte, bool) { return b, true }); err != nil {
		t.Fatalf("missing table: %v", err)
	}
	if err := RewriteBlobs(p, "trajectory_metadata_blob", "data", func(b []byte) ([]byte, bool) {
		if string(b) == "old-blob" {
			return []byte("new-blob"), true
		}
		return b, false
	}); err != nil {
		t.Fatalf("RewriteBlobs: %v", err)
	}
	if count(t, p, "SELECT count(*) FROM trajectory_metadata_blob WHERE id='main' AND data=CAST('new-blob' AS BLOB)") != 1 {
		t.Fatal("blob was not updated")
	}
}

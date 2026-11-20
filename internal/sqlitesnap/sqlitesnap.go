// Package sqlitesnap makes consistent single-file copies of SQLite databases (WAL-aware)
// without modifying the source, and redacts secret rows from those copies.
package sqlitesnap

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	_ "modernc.org/sqlite" // pure-Go driver "sqlite"; includes FTS5
)

var magic = []byte("SQLite format 3\x00")

// Sidecars are the files SQLite keeps next to a database.
var Sidecars = []string{"-wal", "-shm", "-journal"}

// IsSQLite checks the file header.
func IsSQLite(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := make([]byte, len(magic))
	_, err = io.ReadFull(f, h)
	return err == nil && bytes.Equal(h, magic)
}

// Info describes a snapshot.
type Info struct {
	UserVersion int    `json:"user_version"`
	SchemaFP    string `json:"schema_fp"` // same algorithm as phase0/cv0.py
}

// URI builds a SQLite file: URI, escaping characters that are special in URIs.
func URI(path string, params string) string {
	p := filepath.ToSlash(path)
	r := strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23", " ", "%20")
	u := "file:" + r.Replace(p)
	if !strings.HasPrefix(p, "/") {
		u = "file:///" + r.Replace(p) // Windows drive paths
	}
	if params != "" {
		u += "?" + params
	}
	return u
}

// Snapshot writes a consistent copy of src to dst (which must not exist).
//
// live=false (app closed): src and its sidecars are copied to a temp dir and the copy is
// recovered there, so the original files are never opened by us.
// live=true (app running): read-only connection on the live file; SQLite's locking gives
// a consistent read transaction while VACUUM INTO writes the copy.
func Snapshot(src, dst string, live bool) (Info, error) {
	from := src
	params := "mode=ro&_pragma=busy_timeout(10000)"
	if !live {
		tmp, err := os.MkdirTemp("", "sessionbridge-sqlite-")
		if err != nil {
			return Info{}, err
		}
		defer os.RemoveAll(tmp)
		from = filepath.Join(tmp, filepath.Base(src))
		for _, suf := range append([]string{""}, Sidecars...) {
			if err := copyIfExists(src+suf, from+suf); err != nil {
				return Info{}, err
			}
		}
		params = "_pragma=busy_timeout(10000)"
	}
	db, err := sql.Open("sqlite", URI(from, params))
	if err != nil {
		return Info{}, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("VACUUM INTO ?", dst)
	db.Close()
	if err != nil {
		return Info{}, fmt.Errorf("snapshot %s: %w", src, err)
	}
	return Inspect(dst)
}

// Inspect returns user_version and schema fingerprint of a database file.
func Inspect(path string) (Info, error) {
	db, err := sql.Open("sqlite", URI(path, "mode=ro"))
	if err != nil {
		return Info{}, err
	}
	defer db.Close()
	var info Info
	if err := db.QueryRow("PRAGMA user_version").Scan(&info.UserVersion); err != nil {
		return Info{}, err
	}
	rows, err := db.Query("SELECT sql FROM sqlite_master WHERE sql IS NOT NULL")
	if err != nil {
		return Info{}, err
	}
	defer rows.Close()
	var sqls []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return Info{}, err
		}
		sqls = append(sqls, s)
	}
	sort.Strings(sqls)
	h := sha256.Sum256([]byte(strings.Join(sqls, "\n")))
	info.SchemaFP = fmt.Sprintf("uv%d:%s", info.UserVersion, hex.EncodeToString(h[:])[:16])
	return info, rows.Err()
}

// Redact deletes rows of table whose keyCol matches keyRegex, then VACUUMs so the deleted
// values do not survive in free pages. Returns the removed keys.
func Redact(path, table, keyCol, keyRegex string) ([]string, error) {
	re, err := regexp.Compile(keyRegex)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", URI(path, ""))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	keys, err := matchingKeys(db, "main", table, keyCol, re)
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		if _, err := db.Exec(fmt.Sprintf(`DELETE FROM "%s" WHERE "%s" = ?`, table, keyCol), k); err != nil {
			return nil, err
		}
	}
	if len(keys) > 0 {
		if _, err := db.Exec("VACUUM"); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// CarryOver copies rows matching keyRegex from the database at fromPath (e.g. the live
// target's tokens) into the database at intoPath, replacing same-key rows.
func CarryOver(fromPath, intoPath, table, keyCol, keyRegex string) (int, error) {
	re, err := regexp.Compile(keyRegex)
	if err != nil {
		return 0, err
	}
	db, err := sql.Open("sqlite", URI(intoPath, ""))
	if err != nil {
		return 0, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("ATTACH DATABASE ? AS cur", URI(fromPath, "mode=ro")); err != nil {
		return 0, err
	}
	keys, err := matchingKeys(db, "cur", table, keyCol, re)
	if err != nil {
		return 0, err
	}
	for _, k := range keys {
		q := fmt.Sprintf(`INSERT OR REPLACE INTO main."%s" SELECT * FROM cur."%s" WHERE "%s" = ?`, table, table, keyCol)
		if _, err := db.Exec(q, k); err != nil {
			return 0, err
		}
	}
	return len(keys), nil
}

func matchingKeys(db *sql.DB, schema, table, keyCol string, re *regexp.Regexp) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf(`SELECT "%s" FROM %s."%s"`, keyCol, schema, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		if re.MatchString(k) {
			keys = append(keys, k)
		}
	}
	return keys, rows.Err()
}

func copyIfExists(src, dst string) error {
	in, err := os.Open(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

package sqlitesnap

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// Value is a JSON-safe SQLite value that round-trips exactly (no float64 loss for ints,
// no driver time parsing for datetime text).
type Value struct {
	T string `json:"t"` // i=int, f=float, s=text, b=blob(base64), n=null
	V string `json:"v,omitempty"`
}

// Row is one table row keyed by column name.
type Row map[string]Value

func encode(v any) Value {
	switch x := v.(type) {
	case nil:
		return Value{T: "n"}
	case int64:
		return Value{T: "i", V: strconv.FormatInt(x, 10)}
	case float64:
		return Value{T: "f", V: strconv.FormatFloat(x, 'g', -1, 64)}
	case bool:
		if x {
			return Value{T: "i", V: "1"}
		}
		return Value{T: "i", V: "0"}
	case []byte:
		return Value{T: "b", V: base64.StdEncoding.EncodeToString(x)}
	case string:
		return Value{T: "s", V: x}
	}
	return Value{T: "s", V: fmt.Sprint(v)}
}

func (v Value) decode() (any, error) {
	switch v.T {
	case "n":
		return nil, nil
	case "i":
		return strconv.ParseInt(v.V, 10, 64)
	case "f":
		return strconv.ParseFloat(v.V, 64)
	case "b":
		return base64.StdEncoding.DecodeString(v.V)
	case "s":
		return v.V, nil
	}
	return nil, fmt.Errorf("bad value type %q", v.T)
}

// String returns a display form (text and numbers only).
func (v Value) String() string {
	if v.T == "b" || v.T == "n" {
		return ""
	}
	return v.V
}

func columns(db *sql.DB, schema, table string) ([]string, []string, error) {
	rows, err := db.Query(fmt.Sprintf(`PRAGMA %s.table_info("%s")`, schema, table))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var names, types []string
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, nil, err
		}
		names, types = append(names, name), append(types, strings.ToLower(typ))
	}
	return names, types, rows.Err()
}

// ReadRows returns every row of table from a database file, keyed by keyCol's text value.
// Date/time columns are read as their stored text so they round-trip unchanged.
func ReadRows(path, table, keyCol string) (map[string]Row, error) {
	db, err := sql.Open("sqlite", URI(path, "mode=ro"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	names, types, err := columns(db, "main", table)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no table %s", table)
	}
	exprs := make([]string, len(names))
	for i, n := range names {
		if strings.Contains(types[i], "date") || strings.Contains(types[i], "time") {
			exprs[i] = fmt.Sprintf(`CAST("%s" AS TEXT)`, n)
		} else {
			exprs[i] = fmt.Sprintf(`"%s"`, n)
		}
	}
	rows, err := db.Query(fmt.Sprintf(`SELECT %s FROM "%s"`, strings.Join(exprs, ","), table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Row{}
	for rows.Next() {
		vals := make([]any, len(names))
		ptrs := make([]any, len(names))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		r := Row{}
		for i, n := range names {
			r[n] = encode(vals[i])
		}
		out[r[keyCol].V] = r
	}
	return out, rows.Err()
}

// UpsertRows writes rows into table (INSERT OR REPLACE) in one transaction: all or none.
// Only columns the target table has are written.
func UpsertRows(path, table string, rows []Row) error {
	db, err := sql.Open("sqlite", URI(path, "_pragma=busy_timeout(10000)"))
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	names, _, err := columns(db, "main", table)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after Commit
	for _, r := range rows {
		var cols, marks []string
		var args []any
		for _, n := range names {
			v, ok := r[n]
			if !ok {
				continue
			}
			a, err := v.decode()
			if err != nil {
				return err
			}
			cols, marks, args = append(cols, `"`+n+`"`), append(marks, "?"), append(args, a)
		}
		if len(cols) == 0 {
			return fmt.Errorf("no matching columns for %s", table)
		}
		if _, err := tx.Exec(fmt.Sprintf(`INSERT OR REPLACE INTO "%s" (%s) VALUES (%s)`, table, strings.Join(cols, ","), strings.Join(marks, ",")), args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func RewriteBlobs(path, table, col string, fn func([]byte) ([]byte, bool)) error {
	if !IsSQLite(path) {
		return nil
	}
	db, err := sql.Open("sqlite", URI(path, "_pragma=busy_timeout(10000)"))
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var found string
	err = db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&found)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}

	rows, err := db.Query(fmt.Sprintf(`SELECT rowid, "%s" FROM "%s"`, col, table))
	if err != nil {
		return err
	}
	type edit struct {
		rowid int64
		data  []byte
	}
	var edits []edit
	for rows.Next() {
		var rowid int64
		var data []byte
		if err := rows.Scan(&rowid, &data); err != nil {
			rows.Close()
			return err
		}
		if len(data) == 0 {
			continue
		}
		if out, changed := fn(data); changed {
			edits = append(edits, edit{rowid, out})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(edits) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt := fmt.Sprintf(`UPDATE "%s" SET "%s" = ? WHERE rowid = ?`, table, col)
	for _, e := range edits {
		if _, err := tx.Exec(stmt, e.data, e.rowid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteRow deletes rows from table where keyCol = keyVal in one transaction.
// Returns (0, nil) if the database file or table does not exist.
func DeleteRow(path, table, keyCol, keyVal string) (int64, error) {
	if !IsSQLite(path) {
		return 0, nil
	}
	db, err := sql.Open("sqlite", URI(path, "_pragma=busy_timeout(10000)"))
	if err != nil {
		return 0, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var found string
	err = db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&found)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(fmt.Sprintf(`DELETE FROM "%s" WHERE "%s" = ?`, table, keyCol), keyVal)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}

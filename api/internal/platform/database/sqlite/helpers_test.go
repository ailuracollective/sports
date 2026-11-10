package sqlite

import (
	"context"
	"database/sql"
	"io"
	"path/filepath"
	"testing"

	// Blank import registers the SQLite driver for sql.Open("sqlite", dsn).
	_ "modernc.org/sqlite"
)

func TestIsBusy(t *testing.T) {
	if IsBusy(io.EOF) {
		t.Fatal("IsBusy(io.EOF) = true")
	}
	if IsBusy(nil) {
		t.Fatal("IsBusy(nil) = true")
	}

	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "busy.db")+"?_pragma=journal_mode(DELETE)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(2)
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	if _, err := db.Exec("CREATE TABLE t (id TEXT PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	held, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Close() }()
	if _, err := held.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	if _, err := held.ExecContext(ctx, "INSERT INTO t (id) VALUES ('held')"); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = held.ExecContext(ctx, "ROLLBACK") }()

	blocked, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocked.Close() }()
	_, err = blocked.ExecContext(ctx, "INSERT INTO t (id) VALUES ('blocked')")
	if !IsBusy(err) {
		t.Fatalf("blocked insert = %v, want IsBusy", err)
	}
}

func TestIsConstraintViolation(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec("CREATE TABLE t (id TEXT PRIMARY KEY, name TEXT UNIQUE NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO t (id, name) VALUES ('1', 'a')"); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("INSERT INTO t (id, name) VALUES ('1', 'b')")
	if !IsConstraintViolation(err) {
		t.Fatalf("primary key violation = %v, want a constraint violation", err)
	}

	_, err = db.Exec("INSERT INTO t (id, name) VALUES ('2', 'a')")
	if !IsConstraintViolation(err) {
		t.Fatalf("unique violation = %v, want a constraint violation", err)
	}

	_, err = db.Exec("INSERT INTO t (id) VALUES ('3')")
	if IsConstraintViolation(err) {
		t.Fatalf("not-null violation = %v, want it excluded", err)
	}
}

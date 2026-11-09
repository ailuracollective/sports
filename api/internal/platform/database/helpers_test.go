package database

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUniqueIDs(t *testing.T) {
	got := UniqueIDs([]string{"a", "", "b", "a", "c", "b"})
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UniqueIDs = %v, want %v", got, want)
	}
}

func TestNullableString(t *testing.T) {
	if got := NullableString(""); got != nil {
		t.Fatalf("NullableString(\"\") = %v, want nil", got)
	}
	if got := NullableString("team"); got != "team" {
		t.Fatalf("NullableString(team) = %v, want team", got)
	}
}

func TestLikeContains(t *testing.T) {
	cases := map[string]string{
		"Lions": "%lions%",
		"50%":   `%50\%%`,
		"a_b":   `%a\_b%`,
		`a\b`:   `%a\\b%`,
	}
	for value, want := range cases {
		if got := LikeContains(value); got != want {
			t.Errorf("LikeContains(%q) = %q, want %q", value, got, want)
		}
	}
}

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
	// A write lock held by one connection makes the other fail the instant
	// the busy timeout (zero by default) expires.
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
func TestIsNotFound(t *testing.T) {
	if !IsNotFound(sql.ErrNoRows) {
		t.Fatal("IsNotFound(sql.ErrNoRows) = false")
	}
	if !IsNotFound(fmt.Errorf("wrapped: %w", sql.ErrNoRows)) {
		t.Fatal("IsNotFound(wrapped) = false")
	}
	if IsNotFound(io.EOF) {
		t.Fatal("IsNotFound(io.EOF) = true")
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

func TestOrderBy(t *testing.T) {
	columns := map[string]string{"name": "LOWER(name)", "createdAt": "created_at"}

	if got := OrderBy([]Sort(nil), columns, "id ASC"); got != "id ASC" {
		t.Fatalf("OrderBy(nil) = %q, want the fallback", got)
	}
	if got := OrderBy([]Sort{{Field: "name"}}, columns, "id ASC"); got != "LOWER(name) ASC" {
		t.Fatalf("OrderBy(name) = %q", got)
	}
	if got := OrderBy([]Sort{{Field: "createdAt", Desc: true}, {Field: "name"}}, columns, "id ASC"); got != "created_at DESC, LOWER(name) ASC" {
		t.Fatalf("OrderBy(multi) = %q", got)
	}
	if got := OrderBy([]Sort{{Field: "unknown"}}, columns, "id ASC"); got != "id ASC" {
		t.Fatalf("OrderBy(unknown) = %q, want the fallback", got)
	}
}

type testSort struct {
	field string
	desc  bool
}

func (s testSort) SortField() string    { return s.field }
func (s testSort) SortDescending() bool { return s.desc }

func TestOrderByAcceptsAnySorter(t *testing.T) {
	columns := map[string]string{"name": "LOWER(name)"}
	if got := OrderBy([]testSort{{field: "name", desc: true}}, columns, "id ASC"); got != "LOWER(name) DESC" {
		t.Fatalf("OrderBy(testSort) = %q", got)
	}
}

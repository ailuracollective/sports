package database

import (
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

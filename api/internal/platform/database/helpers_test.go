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

	cases := []struct {
		name string
		got  []string
		want []string
	}{
		{"fallback", OrderBy([]Sort(nil), columns, "id ASC"), []string{"id ASC"}},
		{"one field", OrderBy([]Sort{{Field: "name"}}, columns, "id ASC"), []string{"LOWER(name) ASC"}},
		{
			"multi field",
			OrderBy([]Sort{{Field: "createdAt", Desc: true}, {Field: "name"}}, columns, "id ASC", "id ASC"),
			[]string{"created_at DESC", "LOWER(name) ASC", "id ASC"},
		},
		{"unknown field", OrderBy([]Sort{{Field: "unknown"}}, columns, "id ASC"), []string{"id ASC"}},
		{
			"multi expression fallback",
			OrderBy([]Sort(nil), columns, "created_at ASC, LOWER(name) ASC", "id ASC"),
			[]string{"created_at ASC", "LOWER(name) ASC", "id ASC"},
		},
	}
	for _, test := range cases {
		if !reflect.DeepEqual(test.got, test.want) {
			t.Errorf("OrderBy(%s) = %v, want %v", test.name, test.got, test.want)
		}
	}
}

package database

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
)

// LikeEscape is the SQL ESCAPE clause required by LikeContains patterns:
//
//	WHERE LOWER(name) LIKE ? ESCAPE '\'
const LikeEscape = ` ESCAPE '\'`

// IsNotFound reports whether err means that a query matched no rows.
func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// UniqueIDs returns the non-empty ids in their original order, without
// duplicates. It is meant for IN (...) queries and membership updates.
func UniqueIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// NullableString returns nil for an empty string, so SQL stores NULL.
func NullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// LikeContains builds a case-insensitive "contains" pattern for
// LOWER(column) LIKE ?, escaping the LIKE wildcards so the filter matches
// literally. Pair it with LikeEscape.
func LikeContains(value string) string {
	value = strings.ToLower(value)
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "%", `\%`)
	value = strings.ReplaceAll(value, "_", `\_`)
	return "%" + value + "%"
}

// Sort is the ready-made sort criterion for OrderBy.
type Sort struct {
	Field string
	Desc  bool
}

// SortField implements Sorter.
func (s Sort) SortField() string { return s.Field }

// SortDescending implements Sorter.
func (s Sort) SortDescending() bool { return s.Desc }

// Sorter is the shape OrderBy consumes. Feature query types satisfy it
// structurally, so they do not need to import this package.
type Sorter interface {
	SortField() string
	SortDescending() bool
}

// OrderBy renders one ORDER BY expression for bun's OrderExpr method. It must
// be OrderExpr, not Order: bun's Order splits at the first space and quotes the
// first token as an identifier, so an expression such as LOWER(name) becomes a
// quoted column and the database rejects it. Each map value is a SQL expression
// (it must be safe to interpolate); unknown fields are ignored and fallback is
// used when no sort matches. fallback may hold several comma-separated
// expressions. Any trailing tieBreakers are appended to every result, including
// the fallback, so equal sort values cannot reorder page boundaries; pass the
// entity's unique key (for example "perm.id ASC") to make pagination
// deterministic.
func OrderBy[S Sorter](sorts []S, columns map[string]string, fallback string, tieBreakers ...string) string {
	parts := make([]string, 0, len(sorts))
	for _, sort := range sorts {
		column, ok := columns[sort.SortField()]
		if !ok {
			continue
		}
		if sort.SortDescending() {
			column += " DESC"
		} else {
			column += " ASC"
		}
		parts = append(parts, column)
	}
	if len(parts) == 0 {
		for _, expression := range strings.Split(fallback, ",") {
			if expression = strings.TrimSpace(expression); expression != "" {
				parts = append(parts, expression)
			}
		}
	}
	for _, breaker := range tieBreakers {
		if breaker == "" || slices.Contains(parts, breaker) {
			continue
		}
		parts = append(parts, breaker)
	}
	return strings.Join(parts, ", ")
}

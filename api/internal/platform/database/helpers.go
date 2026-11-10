package database

import (
	"database/sql"
	"errors"
	"strings"

	"modernc.org/sqlite"
)

// SQLite extended result codes for the constraint violations we map to 409.
const (
	sqliteConstraintPrimaryKey = 1555 // SQLITE_CONSTRAINT_PRIMARYKEY
	sqliteConstraintUnique     = 2067 // SQLITE_CONSTRAINT_UNIQUE
)

// LikeEscape is the SQL ESCAPE clause required by LikeContains patterns:
//
//	WHERE LOWER(name) LIKE ? ESCAPE '\'
const LikeEscape = ` ESCAPE '\'`

// IsNotFound reports whether err means that a query matched no rows.
func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// SQLite result codes for a contended writer.
const (
	sqliteBusy         = 5   // SQLITE_BUSY
	sqliteBusySnapshot = 517 // SQLITE_BUSY_SNAPSHOT
)

// IsBusy reports whether err is a SQLite busy error, which means another
// transaction holds the write lock or the snapshot. Deferred transactions in
// WAL cannot always wait it out, so callers map it to a conflict instead of
// failing the request with an internal error.
func IsBusy(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	return sqliteErr.Code() == sqliteBusy || sqliteErr.Code() == sqliteBusySnapshot
}

// IsConstraintViolation reports whether err is a SQLite primary key or unique
// constraint violation, which adapters usually map to a 409 conflict.
func IsConstraintViolation(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	switch sqliteErr.Code() {
	case sqliteConstraintPrimaryKey, sqliteConstraintUnique:
		return true
	}
	return false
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

// OrderBy renders an ORDER BY expression. columns maps API field names to SQL
// expressions (they must be safe to interpolate); unknown fields are ignored
// and fallback is used when no sort matches. Any trailing tieBreakers are
// appended to every result, including the fallback, so equal sort values cannot
// reorder page boundaries; pass the entity's unique key (for example
// "perm.id ASC") to make pagination deterministic.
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
	tb := strings.Join(tieBreakers, ", ")
	if len(parts) == 0 {
		if tb == "" || strings.Contains(fallback, tb) {
			return fallback
		}
		if fallback == "" {
			return tb
		}
		return fallback + ", " + tb
	}
	result := strings.Join(parts, ", ")
	if tb != "" && !strings.Contains(result, tb) {
		result += ", " + tb
	}
	return result
}

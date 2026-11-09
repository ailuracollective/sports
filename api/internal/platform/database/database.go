// Package database opens the database used by the API.
package database

import (
	"database/sql"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	// Blank import registers the SQLite driver for sql.Open("sqlite", dsn).
	_ "modernc.org/sqlite"
)

// Open returns a Bun DB backed by SQLite. The driver is pure Go (no CGO) and
// the connection is lazy: the file is opened on the first query. Open once per
// process (the returned DB is the pool); never per request.
func Open(dsn string, maxOpenConns int) (*bun.DB, error) {
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqldb.SetMaxOpenConns(maxOpenConns)
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

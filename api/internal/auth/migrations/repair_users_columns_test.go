package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

// newLegacyUsersTable creates the account table as the old schema had it,
// without the columns the current models require.
func newLegacyUsersTable(t *testing.T, columns string) *bun.DB {
	t.Helper()

	dsn := "file:" + uuid.NewString() + "?mode=memory&cache=shared"
	db, err := sqlite.Open(dsn, 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.ExecContext(context.Background(), `
CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL,
    name          TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL`+columns+`
)`); err != nil {
		t.Fatalf("create users table: %v", err)
	}
	return db
}

func TestRepairUsersColumnsAddsMissingColumns(t *testing.T) {
	db := newLegacyUsersTable(t, "")
	ctx := context.Background()

	if _, err := db.ExecContext(ctx, `
INSERT INTO users (id, email, name, password_hash, created_at, updated_at)
VALUES ('legacy', 'old@example.com', 'Old', 'hash', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatalf("insert legacy account: %v", err)
	}

	if err := repairUsersColumns(ctx, db); err != nil {
		t.Fatalf("repairUsersColumns() error = %v", err)
	}

	var role string
	var version int
	if err := db.QueryRowContext(ctx,
		`SELECT role, token_version FROM users WHERE id = 'legacy'`).Scan(&role, &version); err != nil {
		t.Fatalf("select repaired columns: %v", err)
	}
	if role != "user" {
		t.Errorf("role = %q, want %q", role, "user")
	}
	if version != 0 {
		t.Errorf("token_version = %d, want 0", version)
	}

	// Running the repair again must not fail or duplicate work.
	if err := repairUsersColumns(ctx, db); err != nil {
		t.Fatalf("second repairUsersColumns() error = %v", err)
	}
}

func TestRepairUsersColumnsKeepsExistingValues(t *testing.T) {
	db := newLegacyUsersTable(t, ",\n    token_version INTEGER NOT NULL DEFAULT 0")
	ctx := context.Background()

	if _, err := db.ExecContext(ctx, `
INSERT INTO users (id, email, name, password_hash, created_at, updated_at, token_version)
VALUES ('legacy', 'old@example.com', 'Old', 'hash', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 7)`); err != nil {
		t.Fatalf("insert legacy account: %v", err)
	}

	if err := repairUsersColumns(ctx, db); err != nil {
		t.Fatalf("repairUsersColumns() error = %v", err)
	}

	var role string
	var version int
	if err := db.QueryRowContext(ctx,
		`SELECT role, token_version FROM users WHERE id = 'legacy'`).Scan(&role, &version); err != nil {
		t.Fatalf("select repaired columns: %v", err)
	}
	if version != 7 {
		t.Errorf("token_version = %d, want the existing 7", version)
	}
	if role != "user" {
		t.Errorf("role = %q, want %q", role, "user")
	}
}

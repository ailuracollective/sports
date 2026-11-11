package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerAddAthleteDocument(m *migrate.Migrations) {
	m.MustRegister(addAthleteDocument, dropAthleteDocument)
}

// addAthleteDocument adds the identity document and foreigner flag to athletes
// created before those attributes existed. Existing rows keep an empty document
// and are treated as national; the API requires a document on every new write.
func addAthleteDocument(ctx context.Context, db *bun.DB) error {
	for _, column := range []struct {
		name       string
		definition string
	}{
		{name: "document_number", definition: `ALTER TABLE athletes ADD COLUMN document_number TEXT NOT NULL DEFAULT ''`},
		{name: "foreigner", definition: `ALTER TABLE athletes ADD COLUMN foreigner INTEGER NOT NULL DEFAULT 0`},
	} {
		exists, err := athleteColumnExists(ctx, db, "athletes", column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.ExecContext(ctx, column.definition); err != nil {
			return fmt.Errorf("add athletes.%s: %w", column.name, err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`CREATE UNIQUE INDEX IF NOT EXISTS athletes_document_number_key ON athletes (document_number) WHERE document_number <> ''`); err != nil {
		return fmt.Errorf("index athletes.document_number: %w", err)
	}
	return nil
}

func dropAthleteDocument(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `DROP INDEX IF EXISTS athletes_document_number_key`); err != nil {
		return err
	}
	for _, name := range []string{"foreigner", "document_number"} {
		exists, err := athleteColumnExists(ctx, db, "athletes", name)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := db.ExecContext(ctx, `ALTER TABLE athletes DROP COLUMN `+name); err != nil {
			return fmt.Errorf("drop athletes.%s: %w", name, err)
		}
	}
	return nil
}

// athleteColumnExists reports whether a table already has the column.
func athleteColumnExists(ctx context.Context, db *bun.DB, table, name string) (bool, error) {
	var count int
	if err := db.NewSelect().
		ColumnExpr("count(*)").
		TableExpr("pragma_table_info(?)", table).
		Where("name = ?", name).
		Scan(ctx, &count); err != nil {
		return false, fmt.Errorf("inspect %s columns: %w", table, err)
	}
	return count > 0, nil
}

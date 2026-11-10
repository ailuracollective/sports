package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

// TestRulesetColumnsStayStructureFree guards the ruleset schema boundary:
// team size, periods, sets and scoring are capability parameters, not columns,
// so no sport structure can leak into the storage by accident.
func TestRulesetColumnsStayStructureFree(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	forbidden := map[string]bool{
		"team_size": true, "participants": true,
		"periods": true, "sets": true, "scoring": true,
	}
	for _, table := range []string{
		"rulesets", "ruleset_versions",
		"ruleset_version_capabilities", "ruleset_version_transitions",
	} {
		for _, name := range columnsOf(ctx, t, db, table) {
			if forbidden[name] {
				t.Fatalf("%s has capability-structure column %q", table, name)
			}
		}
	}
}

func columnsOf(ctx context.Context, t *testing.T, db *bun.DB, table string) []string {
	t.Helper()

	rows, err := db.QueryContext(ctx, `SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		t.Fatalf("read %s columns: %v", table, err)
	}
	defer func() { _ = rows.Close() }()

	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan %s column: %v", table, err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s columns: %v", table, err)
	}
	return columns
}

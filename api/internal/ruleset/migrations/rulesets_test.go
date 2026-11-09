package migrations

import (
	"context"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// TestRulesetColumnsStayStructureFree pins the ruleset schema. Team size,
// periods, sets and scoring are capability parameters, not columns, so no
// sport structure can leak into the storage by accident; a deliberate schema
// change updates this test and the decision document together.
func TestRulesetColumnsStayStructureFree(t *testing.T) {
	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := database.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	for table, want := range map[string][]string{
		"rulesets": {
			"code", "created_at", "description", "id", "modality_id", "name", "updated_at",
		},
		"ruleset_versions": {
			"created_at", "created_by", "id", "published_at", "published_by",
			"revision", "ruleset_id", "state", "updated_at", "version",
		},
		"ruleset_version_capabilities": {
			"capability_code", "capability_version", "parameters", "ruleset_version_id",
		},
	} {
		columns := columnsOf(t, ctx, db, table)
		sort.Strings(columns)
		if len(columns) != len(want) {
			t.Fatalf("%s columns = %v, want %v", table, columns, want)
		}
		for i := range want {
			if columns[i] != want[i] {
				t.Fatalf("%s columns = %v, want %v", table, columns, want)
			}
		}
	}
}

func columnsOf(t *testing.T, ctx context.Context, db *bun.DB, table string) []string {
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

package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

// TestModalityColumnsStayCategoryFree guards the modality schema boundary:
// age, gender, team size and scoring are configuration, not columns, so a
// category cannot leak into the catalog by accident.
func TestModalityColumnsStayCategoryFree(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	rows, err := db.QueryContext(ctx, `SELECT name FROM pragma_table_info('modalities')`)
	if err != nil {
		t.Fatalf("read modality columns: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan modality column: %v", err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read modality columns: %v", err)
	}
	forbidden := map[string]bool{
		"age": true, "age_group": true,
		"gender": true, "sex": true,
		"team_size": true,
		"scoring":   true,
	}
	for _, name := range columns {
		if forbidden[name] {
			t.Fatalf("modalities has category/structure column %q", name)
		}
	}
}

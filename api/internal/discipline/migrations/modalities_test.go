package migrations

import (
	"context"
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// TestModalityColumnsStayCategoryFree pins the modality schema. Age, gender,
// team size and scoring are configuration, not columns, so a category cannot
// leak into the catalog by accident; a deliberate schema change updates this
// test and the decision document together.
func TestModalityColumnsStayCategoryFree(t *testing.T) {
	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := database.Migrate(ctx, db, Migrations()); err != nil {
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
	sort.Strings(columns)

	want := []string{
		"active", "code", "created_at", "description", "discipline_id",
		"id", "name", "source", "updated_at",
	}
	if len(columns) != len(want) {
		t.Fatalf("columns = %v, want %v", columns, want)
	}
	for i := range want {
		if columns[i] != want[i] {
			t.Fatalf("columns = %v, want %v", columns, want)
		}
	}
}

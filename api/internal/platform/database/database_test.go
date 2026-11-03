package database

import (
	"context"
	"path/filepath"
	"testing"
)

type item struct {
	ID   int64  `bun:",pk,autoincrement"`
	Name string `bun:",notnull"`
}

func TestOpen(t *testing.T) {
	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=busy_timeout(5000)"

	db, err := Open(dsn, 3)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if got := db.DB.Stats().MaxOpenConnections; got != 3 {
		t.Fatalf("MaxOpenConnections = %d, want 3", got)
	}

	ctx := context.Background()
	if _, err := db.NewCreateTable().Model((*item)(nil)).Exec(ctx); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.NewInsert().Model(&item{Name: "ball"}).Exec(ctx); err != nil {
		t.Fatalf("insert: %v", err)
	}

	var got item
	if err := db.NewSelect().Model(&got).Where("name = ?", "ball").Scan(ctx); err != nil {
		t.Fatalf("select: %v", err)
	}
	if got.Name != "ball" {
		t.Fatalf("name = %q, want %q", got.Name, "ball")
	}
}

package seed

import (
	"context"
	"testing"

	"github.com/google/uuid"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

func TestSeedN(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := Populate(context.Background(), db, 1); err != nil {
		t.Fatalf("SeedN: %v", err)
	}

	var users, neighborhoods, institutions, teams, athletes int
	if err := db.NewSelect().Table("users").ColumnExpr("COUNT(*)").Scan(context.Background(), &users); err != nil || users < 1 {
		t.Fatalf("users=%d err=%v", users, err)
	}
	if err := db.NewSelect().Table("neighborhoods").ColumnExpr("COUNT(*)").Scan(context.Background(), &neighborhoods); err != nil || neighborhoods < 1 {
		t.Fatalf("neighborhoods=%d err=%v", neighborhoods, err)
	}
	if err := db.NewSelect().Table("institutions").ColumnExpr("COUNT(*)").Scan(context.Background(), &institutions); err != nil || institutions < 1 {
		t.Fatalf("institutions=%d err=%v", institutions, err)
	}
	if err := db.NewSelect().Table("teams").ColumnExpr("COUNT(*)").Scan(context.Background(), &teams); err != nil || teams < 1 {
		t.Fatalf("teams=%d err=%v", teams, err)
	}
	if err := db.NewSelect().Table("athletes").ColumnExpr("COUNT(*)").Scan(context.Background(), &athletes); err != nil || athletes < 1 {
		t.Fatalf("athletes=%d err=%v", athletes, err)
	}
}

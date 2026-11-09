package migrations

import "testing"

func TestMigrationsAreOrdered(t *testing.T) {
	migrations := Migrations().Sorted()

	want := []string{
		"20260101000000",
		"20260102000000",
		"20260103000000",
		"20260104000000",
		"20260105000000",
		"20260106000000",
		"20260107000000",
		"20260113000000",
	}
	if len(migrations) != len(want) {
		t.Fatalf("migrations = %d, want %d", len(migrations), len(want))
	}
	for i, migration := range migrations {
		if migration.Name != want[i] {
			t.Errorf("migration %d name = %q, want %q", i, migration.Name, want[i])
		}
	}
}

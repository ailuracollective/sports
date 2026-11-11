package discipline

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	rulemigrations "github.com/ailuracollective/sports/api/internal/ruleset/migrations"
)

func openBootstrapDB(t *testing.T) (*bun.DB, context.Context) {
	t.Helper()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	merged := migrate.NewMigrations()
	for _, set := range []*migrate.Migrations{migrations.Migrations(), rulemigrations.Migrations()} {
		for _, m := range set.Sorted() {
			merged.Add(m)
		}
	}
	if err := sqlite.ValidateMigrations(merged); err != nil {
		t.Fatalf("validate migrations: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, merged); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	return db, ctx
}

func builtinCatalog(t *testing.T) capability.Catalog {
	t.Helper()
	registry := capability.NewRegistry()
	if err := registry.Register(builtin.Definitions()...); err != nil {
		t.Fatalf("register capabilities: %v", err)
	}
	if err := registry.Freeze(); err != nil {
		t.Fatalf("freeze capabilities: %v", err)
	}
	return registry
}

func TestBootstrapSeedsFreshDatabase(t *testing.T) {
	db, ctx := openBootstrapDB(t)

	if err := Bootstrap(ctx, db, builtinCatalog(t)); err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}

	var disciplines, modalities, rulesets, versions, caps int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM disciplines`).Scan(&disciplines); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM modalities`).Scan(&modalities); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM rulesets`).Scan(&rulesets); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ruleset_versions`).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ruleset_version_capabilities`).Scan(&caps); err != nil {
		t.Fatal(err)
	}
	if disciplines != 2 || modalities != 2 || rulesets != 3 || versions != 3 || caps != 13 {
		t.Fatalf("counts = disciplines %d modalities %d rulesets %d versions %d caps %d, want 2 2 3 3 13",
			disciplines, modalities, rulesets, versions, caps)
	}

	var state string
	if err := db.QueryRowContext(ctx, `SELECT rv.state FROM ruleset_versions rv JOIN rulesets r ON r.id = rv.ruleset_id JOIN modalities m ON m.id = r.modality_id WHERE m.code = 'football-11' AND r.code = 'default'`).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "draft" {
		t.Errorf("football state = %q, want draft", state)
	}
	var params string
	if err := db.QueryRowContext(ctx, `SELECT parameters FROM ruleset_version_capabilities WHERE capability_code = 'participants.sides' AND ruleset_version_id = 'version-football-11'`).Scan(&params); err != nil {
		t.Fatal(err)
	}
	if params != `{"per_side":11}` {
		t.Errorf("football per_side params = %s, want {\"per_side\":11}", params)
	}
}

func TestBootstrapSeedsFIFARuleset(t *testing.T) {
	db, ctx := openBootstrapDB(t)

	if err := Bootstrap(ctx, db, builtinCatalog(t)); err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}

	var name, state string
	if err := db.QueryRowContext(ctx, `SELECT r.name, rv.state FROM rulesets r JOIN ruleset_versions rv ON rv.ruleset_id = r.id WHERE r.code = 'fifa-2026'`).Scan(&name, &state); err != nil {
		t.Fatalf("lookup fifa-2026: %v", err)
	}
	if name != "Reglas de Juego 2026/27" {
		t.Errorf("fifa-2026 name = %q", name)
	}
	if state != "draft" {
		t.Errorf("fifa-2026 state = %q, want draft", state)
	}

	var caps int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM ruleset_version_capabilities WHERE ruleset_version_id = 'version-football-11-fifa-2026'`).Scan(&caps); err != nil {
		t.Fatal(err)
	}
	if caps != 7 {
		t.Errorf("fifa-2026 capabilities = %d, want 7", caps)
	}

	want := map[string]string{
		"match.substitutions":     `{"friendly_max_used":8,"friendly_max_used_with_agreement":11,"max_used":5,"opportunities":3}`,
		"match.substitution_exit": `{"seconds":10}`,
		"restart.countdown":       `{"seconds":5}`,
		"officiating.var":         `{"corner_kick":false,"mistaken_identity":true,"second_yellow":true}`,
	}
	for code, expected := range want {
		var stored string
		if err := db.QueryRowContext(ctx, `SELECT parameters FROM ruleset_version_capabilities WHERE capability_code = ? AND ruleset_version_id = 'version-football-11-fifa-2026'`, code).Scan(&stored); err != nil {
			t.Fatalf("%s: %v", code, err)
		}
		if stored != expected {
			t.Errorf("%s params = %s, want %s", code, stored, expected)
		}
	}
}

func TestBootstrapIsIdempotentAndPreservesEdits(t *testing.T) {
	db, ctx := openBootstrapDB(t)
	catalog := builtinCatalog(t)

	if err := Bootstrap(ctx, db, catalog); err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	// Simulate an administrator edit and a retirement.
	if _, err := db.ExecContext(ctx, `UPDATE disciplines SET name = 'Renamed Football' WHERE code = 'football'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE disciplines SET active = 0 WHERE code = 'basketball'`); err != nil {
		t.Fatal(err)
	}

	if err := Bootstrap(ctx, db, catalog); err != nil {
		t.Fatalf("second Bootstrap() error = %v", err)
	}

	var name string
	if err := db.QueryRowContext(ctx, `SELECT name FROM disciplines WHERE code = 'football'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Renamed Football" {
		t.Errorf("football name = %q, want %q (edits survive re-bootstrap)", name, "Renamed Football")
	}
	var active int
	if err := db.QueryRowContext(ctx, `SELECT active FROM disciplines WHERE code = 'basketball'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Errorf("basketball active = %d, want 0 (retirement survives)", active)
	}
	var rulesets int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM rulesets`).Scan(&rulesets); err != nil {
		t.Fatal(err)
	}
	if rulesets != 3 {
		t.Errorf("rulesets = %d, want 3 (no duplicate templates)", rulesets)
	}
}

func TestBootstrapWithoutCatalogSkipsTemplates(t *testing.T) {
	db, ctx := openBootstrapDB(t)

	if err := Bootstrap(ctx, db); err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	var disciplines, rulesets int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM disciplines`).Scan(&disciplines); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM rulesets`).Scan(&rulesets); err != nil {
		t.Fatal(err)
	}
	if disciplines != 2 {
		t.Errorf("disciplines = %d, want 2", disciplines)
	}
	if rulesets != 0 {
		t.Errorf("rulesets = %d, want 0 without a catalog", rulesets)
	}
}

func TestBootstrapRejectsIncompleteCatalog(t *testing.T) {
	db, ctx := openBootstrapDB(t)

	registry := capability.NewRegistry()
	if err := registry.Register(capability.Definition{
		Code: "participants.sides", Version: 1, Name: "Participant sides",
		Parameters: []capability.Parameter{{Name: "per_side", Type: capability.ParameterTypeInteger, Required: true}},
	}); err != nil {
		t.Fatalf("register partial catalog: %v", err)
	}
	if err := registry.Freeze(); err != nil {
		t.Fatalf("freeze partial catalog: %v", err)
	}

	if err := Bootstrap(ctx, db, registry); err == nil {
		t.Fatal("Bootstrap() error = nil, want rejection of an incomplete catalog")
	}
	var rulesets int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM rulesets`).Scan(&rulesets); err != nil {
		t.Fatal(err)
	}
	if rulesets != 0 {
		t.Errorf("rulesets = %d, want 0 (no partial template on invalid capabilities)", rulesets)
	}
}

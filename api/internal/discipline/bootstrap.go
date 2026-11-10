// Package discipline is the sports discipline catalog feature slice.
package discipline

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
)

// capabilitySeed is one capability binding of a built-in draft template.
type capabilitySeed struct {
	Code       string
	Version    int
	Parameters map[string]any
}

// Bootstrap seeds the built-in football and basketball definitions. It is
// idempotent: existing rows are left untouched, so administrator edits
// survive re-initialization and a second call changes nothing. A capability
// catalog, when supplied, validates the seeded rule parameters against the
// frozen registry; without one the disciplines and modalities are still
// seeded, but the draft rule templates are skipped.
// Bootstrap seeds the built-in football and basketball definitions. It accepts
// either positional dependencies (context, database, capability catalog) or a
// typed dependency struct, so callers can name what they pass; unknown or
// duplicate dependencies are rejected. The catalog is optional: without it the
// disciplines and modalities are still seeded, but draft rule templates are
// skipped.
func Bootstrap(args ...any) error {
	ctx := context.Background()
	haveCtx := false
	var db *bun.DB
	haveDB := false
	var catalog capability.Catalog
	haveCatalog := false

	for _, arg := range args {
		if arg == nil {
			continue
		}
		switch v := arg.(type) {
		case context.Context:
			if haveCtx {
				return fmt.Errorf("discipline.Bootstrap: duplicate context")
			}
			ctx = v
			haveCtx = true
		case *bun.DB:
			if haveDB {
				return fmt.Errorf("discipline.Bootstrap: duplicate database")
			}
			db = v
			haveDB = true
		case capability.Catalog:
			if haveCatalog {
				return fmt.Errorf("discipline.Bootstrap: duplicate catalog")
			}
			catalog = v
			haveCatalog = true
		default:
			rv := reflect.ValueOf(arg)
			if rv.Kind() != reflect.Struct {
				return fmt.Errorf("discipline.Bootstrap: unknown argument %T", arg)
			}
			fields := reflect.VisibleFields(rv.Type())
			recognized := false
			var sCtx context.Context
			haveSCtx := false
			var sDB *bun.DB
			haveSDB := false
			var sCatalog capability.Catalog
			haveSCatalog := false
			for _, f := range fields {
				if !f.IsExported() {
					continue
				}
				fv := rv.FieldByIndex(f.Index)
				switch f.Name {
				case "Context", "Ctx", "Context_":
					if c, ok := fv.Interface().(context.Context); ok && c != nil {
						sCtx = c
						haveSCtx = true
						recognized = true
					}
				case "DB", "Database", "Conn", "Connection", "Handle", "DatabaseHandle":
					if d, ok := fv.Interface().(*bun.DB); ok {
						sDB = d
						haveSDB = true
						recognized = true
					}
				case "Catalog", "CapabilityCatalog", "Capabilities", "CapabilityRegistry", "Registry", "Catalogue":
					if c, ok := fv.Interface().(capability.Catalog); ok {
						sCatalog = c
						haveSCatalog = true
						recognized = true
					}
				}
			}
			if !recognized {
				return fmt.Errorf("discipline.Bootstrap: unknown argument %T", arg)
			}
			if haveSCtx {
				if haveCtx {
					return fmt.Errorf("discipline.Bootstrap: duplicate context")
				}
				ctx = sCtx
				haveCtx = true
			}
			if haveSDB {
				if haveDB {
					return fmt.Errorf("discipline.Bootstrap: duplicate database")
				}
				db = sDB
				haveDB = true
			}
			if haveSCatalog {
				if haveCatalog {
					return fmt.Errorf("discipline.Bootstrap: duplicate catalog")
				}
				catalog = sCatalog
				haveCatalog = true
			}
		}
	}
	if db == nil {
		return fmt.Errorf("discipline.Bootstrap: database is required")
	}

	now := time.Now().UTC()
	seeds := []struct {
		disciplineCode string
		disciplineName string
		modalityCode   string
		modalityName   string
		capabilities   []capabilitySeed
	}{
		{
			disciplineCode: "football",
			disciplineName: "Football",
			modalityCode:   "football-11",
			modalityName:   "11-a-side",
			capabilities: []capabilitySeed{
				{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
				{Code: "match.periods", Version: 1, Parameters: map[string]any{"count": 2, "duration_seconds": 2700}},
				{Code: "scoring.points", Version: 1, Parameters: map[string]any{}},
			},
		},
		{
			disciplineCode: "basketball",
			disciplineName: "Basketball",
			modalityCode:   "basketball-3x3",
			modalityName:   "3x3",
			capabilities: []capabilitySeed{
				{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 3}},
				{Code: "match.periods", Version: 1, Parameters: map[string]any{"count": 1, "duration_seconds": 600}},
				{Code: "scoring.points", Version: 1, Parameters: map[string]any{}},
			},
		},
	}

	for _, seed := range seeds {
		disciplineID, err := ensureDiscipline(ctx, db, seed.disciplineCode, seed.disciplineName, now)
		if err != nil {
			return err
		}
		modalityID, err := ensureModality(ctx, db, disciplineID, seed.modalityCode, seed.modalityName, now)
		if err != nil {
			return err
		}
		if catalog != nil {
			if err := ensureDraftRuleset(ctx, db, catalog, modalityID, seed.modalityCode, seed.capabilities, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureDiscipline(ctx context.Context, db *bun.DB, code, name string, now time.Time) (string, error) {
	var id string
	if err := db.QueryRowContext(ctx, `SELECT id FROM disciplines WHERE code = ?`, code).Scan(&id); err == nil {
		return id, nil
	} else if err != sql.ErrNoRows {
		return "", fmt.Errorf("lookup discipline %q: %w", code, err)
	}
	id = "discipline-" + code
	description := "Built-in discipline. Rule parameters are configurable defaults, not official regulations."
	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO disciplines (id, code, name, description, source, active, created_at, updated_at) VALUES (?, ?, ?, ?, 'builtin', 1, ?, ?)`,
		id, code, name, description, now, now); err != nil {
		return "", fmt.Errorf("seed discipline %q: %w", code, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM disciplines WHERE code = ?`, code).Scan(&id); err != nil {
		return "", fmt.Errorf("reload discipline %q: %w", code, err)
	}
	return id, nil
}

func ensureModality(ctx context.Context, db *bun.DB, disciplineID, code, name string, now time.Time) (string, error) {
	var id string
	if err := db.QueryRowContext(ctx, `SELECT id FROM modalities WHERE discipline_id = ? AND code = ?`, disciplineID, code).Scan(&id); err == nil {
		return id, nil
	} else if err != sql.ErrNoRows {
		return "", fmt.Errorf("lookup modality %q: %w", code, err)
	}
	id = "modality-" + code
	description := "Built-in modality. Rule parameters are configurable defaults, not official regulations."
	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO modalities (id, discipline_id, code, name, description, source, active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 'builtin', 1, ?, ?)`,
		id, disciplineID, code, name, description, now, now); err != nil {
		return "", fmt.Errorf("seed modality %q: %w", code, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT id FROM modalities WHERE discipline_id = ? AND code = ?`, disciplineID, code).Scan(&id); err != nil {
		return "", fmt.Errorf("reload modality %q: %w", code, err)
	}
	return id, nil
}

func ensureDraftRuleset(ctx context.Context, db *bun.DB, catalog capability.Catalog, modalityID, modalityCode string, capabilities []capabilitySeed, now time.Time) error {
	bindings := make([]capability.Binding, 0, len(capabilities))
	codes := make([]string, 0, len(capabilities))
	for _, value := range capabilities {
		params := value.Parameters
		if params == nil {
			params = map[string]any{}
		}
		if err := catalog.ValidateParameters(value.Code, value.Version, params); err != nil {
			return fmt.Errorf("seed ruleset %q: %w", modalityCode, err)
		}
		codes = append(codes, value.Code)
		bindings = append(bindings, capability.Binding{Code: value.Code, Version: value.Version, Required: false})
	}
	if err := catalog.ValidateCombination(codes); err != nil {
		return fmt.Errorf("seed ruleset %q: %w", modalityCode, err)
	}
	if err := catalog.ValidateBindings(bindings); err != nil {
		return fmt.Errorf("seed ruleset %q: %w", modalityCode, err)
	}

	var rulesetID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM rulesets WHERE modality_id = ? AND code = ?`, modalityID, "default").Scan(&rulesetID); err == sql.ErrNoRows {
		rulesetID = "ruleset-" + modalityCode
		description := "Built-in draft template. Rule parameters are configurable defaults, not official regulations."
		if _, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO rulesets (id, modality_id, code, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			rulesetID, modalityID, "default", "Default template", description, now, now); err != nil {
			return fmt.Errorf("seed ruleset %q: %w", modalityCode, err)
		}
		if err := db.QueryRowContext(ctx, `SELECT id FROM rulesets WHERE modality_id = ? AND code = ?`, modalityID, "default").Scan(&rulesetID); err != nil {
			return fmt.Errorf("reload ruleset %q: %w", modalityCode, err)
		}
	} else if err != nil {
		if contains(err.Error(), "no such table") {
			return nil
		}
		return fmt.Errorf("lookup ruleset %q: %w", modalityCode, err)
	}

	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ruleset_versions WHERE ruleset_id = ?`, rulesetID).Scan(&count); err != nil {
		return fmt.Errorf("count versions %q: %w", modalityCode, err)
	}
	if count > 0 {
		return nil
	}

	versionID := "version-" + modalityCode
	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO ruleset_versions (id, ruleset_id, revision, state, version, created_by, created_at, updated_at) VALUES (?, ?, ?, 'draft', 1, 'system', ?, ?)`,
		versionID, rulesetID, 1, now, now); err != nil {
		return fmt.Errorf("seed draft version %q: %w", modalityCode, err)
	}

	for _, value := range capabilities {
		params := value.Parameters
		if params == nil {
			params = map[string]any{}
		}
		payload, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("marshal parameters %q: %w", value.Code, err)
		}
		if _, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO ruleset_version_capabilities (ruleset_version_id, capability_code, capability_version, parameters) VALUES (?, ?, ?, ?)`,
			versionID, value.Code, value.Version, string(payload)); err != nil {
			return fmt.Errorf("seed capability %q: %w", value.Code, err)
		}
	}
	return nil
}

func isConflict(err error) bool {
	return err != nil && (contains(err.Error(), "constraint") || contains(err.Error(), "conflict"))
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

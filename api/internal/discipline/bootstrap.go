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

// rulesetSeed is one built-in draft template owned by a modality.
type rulesetSeed struct {
	Code         string
	Name         string
	Description  string
	Capabilities []capabilitySeed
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
		rulesets       []rulesetSeed
	}{
		{
			disciplineCode: "football",
			disciplineName: "Fútbol",
			modalityCode:   "football-11",
			modalityName:   "Fútbol 11",
			rulesets: []rulesetSeed{
				{
					Code:        "default",
					Name:        "Plantilla predeterminada",
					Description: "Plantilla de borrador integrada. Los parámetros de reglas son valores predeterminados configurables, no reglamentos oficiales.",
					Capabilities: []capabilitySeed{
						{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
						{Code: "match.periods", Version: 1, Parameters: map[string]any{"count": 2, "duration_seconds": 2700}},
						{Code: "scoring.points", Version: 1, Parameters: map[string]any{}},
					},
				},
				{
					Code:        "fifa-2026",
					Name:        "Reglas de Juego 2026/27",
					Description: "Configuración derivada de las Reglas de Juego 2026/27 (IFAB/FIFA): 5 cambios (8 y hasta 11 en amistosos 'A'), 10 s de salida, 5 s en saques y VAR opcional.",
					Capabilities: []capabilitySeed{
						{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 11}},
						{Code: "match.periods", Version: 1, Parameters: map[string]any{"count": 2, "duration_seconds": 2700}},
						{Code: "scoring.points", Version: 1, Parameters: map[string]any{}},
						{
							Code:    "match.substitutions",
							Version: 1,
							Parameters: map[string]any{
								"max_used":                         5,
								"friendly_max_used":                8,
								"friendly_max_used_with_agreement": 11,
								"opportunities":                    3,
							},
						},
						{Code: "match.substitution_exit", Version: 1, Parameters: map[string]any{"seconds": 10}},
						{Code: "restart.countdown", Version: 1, Parameters: map[string]any{"seconds": 5}},
						{
							Code:    "officiating.var",
							Version: 1,
							Parameters: map[string]any{
								"second_yellow":     true,
								"mistaken_identity": true,
								"corner_kick":       false,
							},
						},
					},
				},
			},
		},
		{
			disciplineCode: "basketball",
			disciplineName: "Baloncesto",
			modalityCode:   "basketball-3x3",
			modalityName:   "3x3",
			rulesets: []rulesetSeed{
				{
					Code:        "default",
					Name:        "Plantilla predeterminada",
					Description: "Plantilla de borrador integrada. Los parámetros de reglas son valores predeterminados configurables, no reglamentos oficiales.",
					Capabilities: []capabilitySeed{
						{Code: "participants.sides", Version: 1, Parameters: map[string]any{"per_side": 3}},
						{Code: "match.periods", Version: 1, Parameters: map[string]any{"count": 1, "duration_seconds": 600}},
						{Code: "scoring.points", Version: 1, Parameters: map[string]any{}},
					},
				},
			},
		},
	}

	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, seed := range seeds {
			disciplineID, err := ensureDiscipline(ctx, tx, seed.disciplineCode, seed.disciplineName, now)
			if err != nil {
				return err
			}
			modalityID, err := ensureModality(ctx, tx, disciplineID, seed.modalityCode, seed.modalityName, now)
			if err != nil {
				return err
			}
			if catalog == nil {
				continue
			}
			for _, ruleset := range seed.rulesets {
				if err := ensureDraftRuleset(ctx, tx, catalog, modalityID, seed.modalityCode, ruleset, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return err
}

func ensureDiscipline(ctx context.Context, db bun.IDB, code, name string, now time.Time) (string, error) {
	var id string
	if err := db.QueryRowContext(ctx, `SELECT id FROM disciplines WHERE code = ?`, code).Scan(&id); err == nil {
		return id, nil
	} else if err != sql.ErrNoRows {
		return "", fmt.Errorf("lookup discipline %q: %w", code, err)
	}
	id = "discipline-" + code
	description := "Disciplina integrada. Los parámetros de reglas son valores predeterminados configurables, no reglamentos oficiales."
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

func ensureModality(ctx context.Context, db bun.IDB, disciplineID, code, name string, now time.Time) (string, error) {
	var id string
	if err := db.QueryRowContext(ctx, `SELECT id FROM modalities WHERE discipline_id = ? AND code = ?`, disciplineID, code).Scan(&id); err == nil {
		return id, nil
	} else if err != sql.ErrNoRows {
		return "", fmt.Errorf("lookup modality %q: %w", code, err)
	}
	id = "modality-" + code
	description := "Modalidad integrada. Los parámetros de reglas son valores predeterminados configurables, no reglamentos oficiales."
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

func ensureDraftRuleset(ctx context.Context, db bun.IDB, catalog capability.Catalog, modalityID, modalityCode string, seed rulesetSeed, now time.Time) error {
	bindings := make([]capability.Binding, 0, len(seed.Capabilities))
	for _, value := range seed.Capabilities {
		params := value.Parameters
		if params == nil {
			params = map[string]any{}
		}
		if err := catalog.ValidateParameters(value.Code, value.Version, params); err != nil {
			return fmt.Errorf("seed ruleset %q: %w", modalityCode+"/"+seed.Code, err)
		}
		bindings = append(bindings, capability.Binding{Code: value.Code, Version: value.Version, Required: false})
	}
	if err := catalog.ValidateBindings(bindings); err != nil {
		return fmt.Errorf("seed ruleset %q: %w", modalityCode+"/"+seed.Code, err)
	}

	// The default template keeps the original ids, so pre-existing databases
	// keep their rows untouched.
	suffix := ""
	if seed.Code != "default" {
		suffix = "-" + seed.Code
	}
	rulesetID := "ruleset-" + modalityCode + suffix
	versionID := "version-" + modalityCode + suffix

	var existing string
	if err := db.QueryRowContext(ctx, `SELECT id FROM rulesets WHERE modality_id = ? AND code = ?`, modalityID, seed.Code).Scan(&existing); err == sql.ErrNoRows {
		if _, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO rulesets (id, modality_id, code, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			rulesetID, modalityID, seed.Code, seed.Name, seed.Description, now, now); err != nil {
			return fmt.Errorf("seed ruleset %q: %w", modalityCode+"/"+seed.Code, err)
		}
		if err := db.QueryRowContext(ctx, `SELECT id FROM rulesets WHERE modality_id = ? AND code = ?`, modalityID, seed.Code).Scan(&rulesetID); err != nil {
			return fmt.Errorf("reload ruleset %q: %w", modalityCode+"/"+seed.Code, err)
		}
	} else if err != nil {
		return fmt.Errorf("lookup ruleset %q: %w", modalityCode+"/"+seed.Code, err)
	}

	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ruleset_versions WHERE ruleset_id = ?`, rulesetID).Scan(&count); err != nil {
		return fmt.Errorf("count versions %q: %w", modalityCode+"/"+seed.Code, err)
	}
	if count > 0 {
		return nil
	}

	if _, err := db.ExecContext(ctx,
		`INSERT OR IGNORE INTO ruleset_versions (id, ruleset_id, revision, state, version, created_by, created_at, updated_at) VALUES (?, ?, ?, 'draft', 1, 'system', ?, ?)`,
		versionID, rulesetID, 1, now, now); err != nil {
		return fmt.Errorf("seed draft version %q: %w", modalityCode+"/"+seed.Code, err)
	}

	for _, value := range seed.Capabilities {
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

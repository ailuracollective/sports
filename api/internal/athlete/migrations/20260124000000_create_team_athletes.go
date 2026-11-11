package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerTeamAthletes(m *migrate.Migrations) {
	m.MustRegister(createTeamAthletes, dropTeamAthletes)
}

// createTeamAthletes adds the current team roster. Membership is a join row
// with no end date; a transfer or removal needs a new column or table shape.
//
// shortcut: roster membership is add-only and has no effective period. Add
// started_at/ended_at when #129 introduces transfers and historical rosters.
func createTeamAthletes(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS team_athletes (
    team_id    TEXT NOT NULL REFERENCES teams(id),
    athlete_id TEXT NOT NULL REFERENCES athletes(id),
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (team_id, athlete_id)
)`,
		`CREATE INDEX IF NOT EXISTS team_athletes_athlete_id_idx ON team_athletes (athlete_id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create team roster: %w", err)
		}
	}
	return nil
}

func dropTeamAthletes(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS team_athletes`); err != nil {
		return err
	}
	return nil
}

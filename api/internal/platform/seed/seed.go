// Package seed populates a Sports database with random but valid data for
// development and tests. It applies the migrations first, so callers only
// need a database handle.
package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
	"golang.org/x/crypto/bcrypt"

	athleteadapter "github.com/ailuracollective/sports/api/internal/athlete/adapter"
	athletedomain "github.com/ailuracollective/sports/api/internal/athlete/domain"
	athletemigrations "github.com/ailuracollective/sports/api/internal/athlete/migrations"
	authadapter "github.com/ailuracollective/sports/api/internal/auth/adapter"
	authdomain "github.com/ailuracollective/sports/api/internal/auth/domain"
	authmigrations "github.com/ailuracollective/sports/api/internal/auth/migrations"
	competitionmigrations "github.com/ailuracollective/sports/api/internal/competition/migrations"
	"github.com/ailuracollective/sports/api/internal/discipline"
	organizationadapter "github.com/ailuracollective/sports/api/internal/organization/adapter"
	organizationdomain "github.com/ailuracollective/sports/api/internal/organization/domain"
	organizationmigrations "github.com/ailuracollective/sports/api/internal/organization/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	outboxmigrations "github.com/ailuracollective/sports/api/internal/platform/mail/outbox/migrations"
	"github.com/ailuracollective/sports/api/internal/ruleset"
)

// clearedTables are the data tables emptied by Reset. Users, their sessions and
// the migration tracking (plus the system catalogs seeded by migrations) are
// preserved so the application keeps working.
var clearedTables = []string{
	"mail_outbox",
	"team_athletes",
	"athlete_affiliations",
	"athletes",
	"players",
	"teams",
	"teams_legacy",
	"institutions",
	"neighborhoods",
	"competitions",
	"championships",
	"seasons",
}

// Reset removes all test data from db while preserving users, their sessions
// (refresh/revoked/password-reset tokens) and the migration tracking. System
// catalogs (disciplines, modalities, rulesets, permissions, roles) are kept.
func Reset(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return fmt.Errorf("disable foreign keys: %w", err)
	}
	for _, table := range clearedTables {
		if _, err := db.ExecContext(ctx, `DELETE FROM `+table); err != nil {
			if !isMissingTable(err) {
				_, _ = db.ExecContext(ctx, `PRAGMA foreign_keys = ON`)
				return fmt.Errorf("reset %s: %w", table, err)
			}
		}
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM sqlite_sequence WHERE name IN (`+placeholders(len(clearedTables))+`)`, tableArgs(clearedTables)...); err != nil && !isMissingTable(err) {
		return fmt.Errorf("reset sqlite_sequence: %w", err)
	}
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		return fmt.Errorf("enable foreign keys: %w", err)
	}
	return nil
}

func isMissingTable(err error) bool {
	return err != nil && contains(err.Error(), "no such table")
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

func placeholders(n int) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += ", "
		}
		out += "?"
	}
	return out
}

func tableArgs(tables []string) []any {
	out := make([]any, 0, len(tables))
	for _, t := range tables {
		out = append(out, t)
	}
	return out
}

// Seed applies the migrations and fills the database with random data.
func Seed(ctx context.Context, db *bun.DB) error { return Populate(ctx, db, 5) }

// Populate applies the migrations and seeds n neighborhoods with related data.
func Populate(ctx context.Context, db *bun.DB, n int) error {
	if n < 1 {
		n = 1
	}
	if err := Reset(ctx, db); err != nil {
		return err
	}
	if err := prepare(ctx, db); err != nil {
		return err
	}
	return seed(ctx, db, n)
}

// PopulateTeams seeds the requested number of teams, each with minPlayers to
// maxPlayers athletes affiliated to the team's institution and added to its
// roster.
func PopulateTeams(ctx context.Context, db *bun.DB, teams, minPlayers, maxPlayers int) error {
	if teams < 1 {
		teams = 1
	}
	if minPlayers < 1 {
		minPlayers = 1
	}
	if maxPlayers < minPlayers {
		maxPlayers = minPlayers
	}
	if err := Reset(ctx, db); err != nil {
		return err
	}
	if err := prepare(ctx, db); err != nil {
		return err
	}
	return seedTeams(ctx, db, teams, minPlayers, maxPlayers)
}

// Migrate applies every slice migration to db.
func Migrate(ctx context.Context, db *bun.DB) error {
	merged := migrate.NewMigrations()
	for _, set := range []*migrate.Migrations{
		authmigrations.Migrations(),
		discipline.Migrations(),
		organizationmigrations.Migrations(),
		athletemigrations.Migrations(),
		ruleset.Migrations(),
		competitionmigrations.Migrations(),
		outboxmigrations.Migrations(),
	} {
		for _, m := range set.Sorted() {
			merged.Add(m)
		}
	}
	if err := sqlite.ValidateMigrations(merged); err != nil {
		return err
	}
	return sqlite.Migrate(ctx, db, merged)
}

func prepare(ctx context.Context, db *bun.DB) error {
	if err := Migrate(ctx, db); err != nil {
		return err
	}
	registry := capability.NewRegistry()
	if err := registry.Register(builtin.Definitions()...); err != nil {
		return fmt.Errorf("register capabilities: %w", err)
	}
	if err := registry.Freeze(); err != nil {
		return fmt.Errorf("freeze capabilities: %w", err)
	}
	if err := discipline.Bootstrap(ctx, db, registry); err != nil {
		return fmt.Errorf("bootstrap disciplines: %w", err)
	}
	return nil
}

type repos struct {
	neighborhoods *organizationadapter.NeighborhoodRepository
	institutions  *organizationadapter.InstitutionRepository
	teams         *organizationadapter.TeamRepository
	athletes      *athleteadapter.AthleteRepository
	affiliations  *athleteadapter.AffiliationRepository
	roster        *athleteadapter.TeamRosterRepository
	users         *authadapter.UserRepository
}

func newRepos(db *bun.DB) repos {
	return repos{
		neighborhoods: organizationadapter.NewNeighborhoodRepository(db),
		institutions:  organizationadapter.NewInstitutionRepository(db),
		teams:         organizationadapter.NewTeamRepository(db),
		athletes:      athleteadapter.NewAthleteRepository(db),
		affiliations:  athleteadapter.NewAffiliationRepository(db),
		roster:        athleteadapter.NewTeamRosterRepository(db),
		users:         authadapter.NewUserRepository(db),
	}
}

func seed(ctx context.Context, db *bun.DB, n int) error {
	now := time.Now().UTC()
	r := newRepos(db)

	institutions := make([]string, 0)
	teams := make([]string, 0)
	for i := 0; i < n; i++ {
		nbhID := "seed-nbh-" + uuid.NewString()
		if err := r.neighborhoods.Create(ctx, organizationdomain.Neighborhood{
			ID: nbhID, Name: fmt.Sprintf("Barrio %d - %s", i+1, gofakeit.City()), Description: gofakeit.Sentence(6), CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return fmt.Errorf("seed neighborhood: %w", err)
		}
		// 3 to 8 institutions per neighborhood.
		instCount := gofakeit.Number(3, 8)
		for j := 0; j < instCount; j++ {
			insID := "seed-ins-" + uuid.NewString()
			if err := r.institutions.Create(ctx, organizationdomain.Institution{
				ID: insID, NeighborhoodID: nbhID, Name: fmt.Sprintf("%s %d", gofakeit.Company(), j+1),
				Description: gofakeit.Sentence(4), Active: true, CreatedAt: now, UpdatedAt: now,
			}); err != nil {
				return fmt.Errorf("seed institution: %w", err)
			}
			institutions = append(institutions, insID)

			// 2 to 3 teams per institution.
			teamCount := gofakeit.Number(2, 3)
			for k := 0; k < teamCount; k++ {
				teamID := "seed-team-" + uuid.NewString()
				if err := r.teams.Create(ctx, organizationdomain.Team{
					ID: teamID, InstitutionID: insID, Name: fmt.Sprintf("Equipo %d", k+1),
					Description: gofakeit.Sentence(3), Active: true, CreatedAt: now, UpdatedAt: now,
				}); err != nil {
					return fmt.Errorf("seed team: %w", err)
				}
				teams = append(teams, teamID)

				// Seed a realistic roster: 15 to 22 athletes.
				players := gofakeit.Number(15, 22)
				ids := make([]string, 0, players)
				for p := 0; p < players; p++ {
					athleteID := "seed-athlete-" + uuid.NewString()
					if err := createAthlete(ctx, r, athleteID, len(teams)*100+p, now); err != nil {
						return err
					}
					if err := r.affiliations.Assign(ctx, athletedomain.Affiliation{
						ID: "seed-aff-" + uuid.NewString(), AthleteID: athleteID, InstitutionID: insID, StartDate: "2026-01-01", CreatedAt: now, UpdatedAt: now,
					}); err != nil {
						return fmt.Errorf("seed affiliation: %w", err)
					}
					ids = append(ids, athleteID)
				}
				if err := r.roster.Add(ctx, teamID, ids, now); err != nil {
					return fmt.Errorf("seed roster: %w", err)
				}
			}
		}
	}

	if err := seedUsers(ctx, r, 5, now); err != nil {
		return err
	}

	return nil
}

func seedTeams(ctx context.Context, db *bun.DB, teamCount, minPlayers, maxPlayers int) error {
	now := time.Now().UTC()
	r := newRepos(db)

	if err := seedUsers(ctx, r, 5, now); err != nil {
		return err
	}

	docSeq := 0
	for i := 0; i < teamCount; i++ {
		nbhID := "seed-nbh-" + uuid.NewString()
		if err := r.neighborhoods.Create(ctx, organizationdomain.Neighborhood{
			ID: nbhID, Name: fmt.Sprintf("%s %d", gofakeit.City(), i+1), Description: gofakeit.Sentence(6), CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return fmt.Errorf("seed neighborhood: %w", err)
		}
		insID := "seed-ins-" + uuid.NewString()
		if err := r.institutions.Create(ctx, organizationdomain.Institution{
			ID: insID, NeighborhoodID: nbhID, Name: fmt.Sprintf("%s %s", gofakeit.Company(), insID[:8]),
			Description: gofakeit.Sentence(4), Active: true, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return fmt.Errorf("seed institution: %w", err)
		}
		teamID := "seed-team-" + uuid.NewString()
		if err := r.teams.Create(ctx, organizationdomain.Team{
			ID: teamID, InstitutionID: insID, Name: fmt.Sprintf("Equipo %s %d", gofakeit.Word(), i+1),
			Description: gofakeit.Sentence(3), Active: true, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return fmt.Errorf("seed team: %w", err)
		}

		players := gofakeit.Number(minPlayers, maxPlayers)
		ids := make([]string, 0, players)
		for p := 0; p < players; p++ {
			athleteID := "seed-athlete-" + uuid.NewString()
			if err := createAthlete(ctx, r, athleteID, docSeq, now); err != nil {
				return err
			}
			docSeq++
			if err := r.affiliations.Assign(ctx, athletedomain.Affiliation{
				ID: "seed-aff-" + uuid.NewString(), AthleteID: athleteID, InstitutionID: insID, StartDate: "2026-01-01", CreatedAt: now, UpdatedAt: now,
			}); err != nil {
				return fmt.Errorf("seed affiliation: %w", err)
			}
			ids = append(ids, athleteID)
		}
		if err := r.roster.Add(ctx, teamID, ids, now); err != nil {
			return fmt.Errorf("seed roster: %w", err)
		}
	}
	return nil
}

func seedUsers(ctx context.Context, r repos, n int, now time.Time) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	for i := 0; i < n; i++ {
		if err := r.users.Create(ctx, authdomain.User{
			ID: uuid.NewString(), Email: fmt.Sprintf("seed+%d-%s@example.com", i+1, uuid.NewString()[:8]),
			Name: gofakeit.Name(), PasswordHash: string(hash), TokenVersion: 1, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return fmt.Errorf("seed user: %w", err)
		}
	}
	return nil
}

func createAthlete(ctx context.Context, r repos, athleteID string, docSeq int, now time.Time) error {
	birth := gofakeit.DateRange(time.Date(2005, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2015, 12, 31, 0, 0, 0, 0, time.UTC)).Format(athletedomain.DateLayout)
	return wrapAthleteErr(r.athletes.Create(ctx, athletedomain.Athlete{
		ID: athleteID, FirstName: gofakeit.FirstName(), LastName: gofakeit.LastName(), DocumentNumber: fmt.Sprintf("%010d", 1000000000+docSeq),
		Foreigner: gofakeit.Bool(), BirthDate: birth, CreatedAt: now, UpdatedAt: now,
	}))
}

func wrapAthleteErr(err error) error {
	if err != nil {
		return fmt.Errorf("seed athlete: %w", err)
	}
	return nil
}

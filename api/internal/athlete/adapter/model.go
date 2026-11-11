package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// athleteModel is the Bun representation of an athlete row.
type athleteModel struct {
	bun.BaseModel `bun:"table:athletes,alias:ath"`

	ID             string    `bun:",pk,type:text"`
	Name           string    `bun:",notnull,type:text"`
	DocumentNumber string    `bun:",notnull,type:text"`
	Foreigner      bool      `bun:",notnull"`
	BirthDate      string    `bun:",notnull,type:text"`
	CreatedAt      time.Time `bun:",notnull"`
	UpdatedAt      time.Time `bun:",notnull"`
}

// affiliationModel is the Bun representation of one institutional period. An
// open period has no end date.
type affiliationModel struct {
	bun.BaseModel `bun:"table:athlete_affiliations,alias:aff"`

	ID            string    `bun:",pk,type:text"`
	AthleteID     string    `bun:",notnull,type:text"`
	InstitutionID string    `bun:",notnull,type:text"`
	StartDate     string    `bun:",notnull,type:text"`
	EndDate       *string   `bun:",nullzero,type:text"`
	CreatedAt     time.Time `bun:",notnull"`
	UpdatedAt     time.Time `bun:",notnull"`
}

// institutionModel reads only the lifecycle flag of an institution.
type institutionModel struct {
	bun.BaseModel `bun:"table:institutions,alias:ins"`

	ID     string `bun:",pk,type:text"`
	Active bool   `bun:",notnull"`
}

// teamModel reads the owning institution and lifecycle flag of a team.
type teamModel struct {
	bun.BaseModel `bun:"table:teams,alias:tea"`

	ID            string `bun:",pk,type:text"`
	InstitutionID string `bun:",notnull,type:text"`
	Active        bool   `bun:",notnull"`
}

// teamAthleteModel is one athlete in a team's current roster.
type teamAthleteModel struct {
	bun.BaseModel `bun:"table:team_athletes,alias:tea"`

	TeamID    string    `bun:",pk,type:text"`
	AthleteID string    `bun:",pk,type:text"`
	CreatedAt time.Time `bun:",notnull"`
}

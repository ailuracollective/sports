package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// athleteModel is the Bun representation of an athlete row.
type athleteModel struct {
	bun.BaseModel `bun:"table:athletes,alias:ath"`

	ID             string     `bun:",pk,type:text"`
	FirstName      string     `bun:",notnull,type:text"`
	LastName       string     `bun:",notnull,type:text"`
	DocumentNumber string     `bun:",notnull,type:text"`
	Foreigner      bool       `bun:",notnull"`
	BirthDate      string     `bun:",notnull,type:text"`
	PhotoUpdatedAt *time.Time `bun:",nullzero"`
	CreatedAt      time.Time  `bun:",notnull"`
	UpdatedAt      time.Time  `bun:",notnull"`
}

// athleteSummaryModel reads an athlete with the names of the current
// institution and team. Both are empty when the athlete has none.
type athleteSummaryModel struct {
	bun.BaseModel `bun:"table:athletes,alias:ath"`

	ID              string     `bun:",pk,type:text"`
	FirstName       string     `bun:",notnull,type:text"`
	LastName        string     `bun:",notnull,type:text"`
	DocumentNumber  string     `bun:",notnull,type:text"`
	Foreigner       bool       `bun:",notnull"`
	BirthDate       string     `bun:",notnull,type:text"`
	PhotoUpdatedAt  *time.Time `bun:",nullzero"`
	CreatedAt       time.Time  `bun:",notnull"`
	UpdatedAt       time.Time  `bun:",notnull"`
	InstitutionID   string     `bun:",scanonly"`
	InstitutionName string     `bun:",scanonly"`
	TeamID          string     `bun:",scanonly"`
	TeamName        string     `bun:",scanonly"`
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

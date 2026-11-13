package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// neighborhoodModel is the Bun representation of a neighborhood row.
type neighborhoodModel struct {
	bun.BaseModel `bun:"table:neighborhoods,alias:nbh"`

	ID          string    `bun:",pk,type:text"`
	Name        string    `bun:",notnull,type:text"`
	Description string    `bun:",notnull,type:text"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

// institutionModel is the Bun representation of an institution row. The
// neighborhood is required.
type institutionModel struct {
	bun.BaseModel `bun:"table:institutions,alias:ins"`

	ID             string    `bun:",pk,type:text"`
	NeighborhoodID string    `bun:",notnull,type:text"`
	Name           string    `bun:",notnull,type:text"`
	Description    string    `bun:",notnull,type:text"`
	Active         bool      `bun:",notnull"`
	CreatedAt      time.Time `bun:",notnull"`
	UpdatedAt      time.Time `bun:",notnull"`
}

// teamModel is the Bun representation of a team row. The owning institution is
// required; location comes from that institution's neighborhood.
type teamModel struct {
	bun.BaseModel `bun:"table:teams,alias:tea"`

	ID             string     `bun:",pk,type:text"`
	InstitutionID  string     `bun:",notnull,type:text"`
	Name           string     `bun:",notnull,type:text"`
	Description    string     `bun:",notnull,type:text"`
	Active         bool       `bun:",notnull"`
	CrestUpdatedAt *time.Time `bun:",nullzero"`
	CreatedAt      time.Time  `bun:",notnull"`
	UpdatedAt      time.Time  `bun:",notnull"`
}

// teamSummaryModel reads a team with its institution name and roster size.
type teamSummaryModel struct {
	bun.BaseModel `bun:"table:teams,alias:tea"`

	ID              string     `bun:",pk,type:text"`
	InstitutionID   string     `bun:",notnull,type:text"`
	Name            string     `bun:",notnull,type:text"`
	Description     string     `bun:",notnull,type:text"`
	Active          bool       `bun:",notnull"`
	CrestUpdatedAt  *time.Time `bun:",nullzero"`
	CreatedAt       time.Time  `bun:",notnull"`
	UpdatedAt       time.Time  `bun:",notnull"`
	InstitutionName string     `bun:",scanonly"`
	AthletesCount   int        `bun:",scanonly"`
}

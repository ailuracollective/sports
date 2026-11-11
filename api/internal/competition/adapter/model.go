// Package adapter implements the competition HTTP and persistence adapters.
package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

type seasonModel struct {
	bun.BaseModel `bun:"table:seasons,alias:sea"`

	ID               string    `bun:",pk,type:text"`
	Name             string    `bun:",notnull,type:text"`
	AgeReferenceDate string    `bun:",notnull,type:text"`
	StartDate        string    `bun:",notnull,type:text"`
	EndDate          string    `bun:",notnull,type:text"`
	CreatedAt        time.Time `bun:",notnull"`
	UpdatedAt        time.Time `bun:",notnull"`
}

type championshipModel struct {
	bun.BaseModel `bun:"table:championships,alias:cha"`

	ID        string    `bun:",pk,type:text"`
	SeasonID  string    `bun:",notnull,type:text"`
	Name      string    `bun:",notnull,type:text"`
	CreatedAt time.Time `bun:",notnull"`
	UpdatedAt time.Time `bun:",notnull"`
}

type competitionModel struct {
	bun.BaseModel `bun:"table:competitions,alias:com"`

	ID               string    `bun:",pk,type:text"`
	ChampionshipID   string    `bun:",notnull,type:text"`
	ModalityID       string    `bun:",notnull,type:text"`
	RulesetVersionID string    `bun:",notnull,type:text"`
	Name             string    `bun:",notnull,type:text"`
	Policy           string    `bun:",notnull,type:text"`
	CreatedAt        time.Time `bun:",notnull"`
	UpdatedAt        time.Time `bun:",notnull"`
}

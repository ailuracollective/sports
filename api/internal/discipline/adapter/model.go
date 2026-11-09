package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// disciplineModel is the Bun representation of a catalog row.
type disciplineModel struct {
	bun.BaseModel `bun:"table:disciplines,alias:dis"`

	ID          string    `bun:",pk,type:text"`
	Code        string    `bun:",notnull,type:text"`
	Name        string    `bun:",notnull,type:text"`
	Description string    `bun:",notnull,type:text"`
	Source      string    `bun:",notnull,type:text"`
	Active      bool      `bun:",notnull"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

// modalityModel is the Bun representation of a modality row.
type modalityModel struct {
	bun.BaseModel `bun:"table:modalities,alias:mod"`

	ID           string    `bun:",pk,type:text"`
	DisciplineID string    `bun:",notnull,type:text"`
	Code         string    `bun:",notnull,type:text"`
	Name         string    `bun:",notnull,type:text"`
	Description  string    `bun:",notnull,type:text"`
	Source       string    `bun:",notnull,type:text"`
	Active       bool      `bun:",notnull"`
	CreatedAt    time.Time `bun:",notnull"`
	UpdatedAt    time.Time `bun:",notnull"`
}

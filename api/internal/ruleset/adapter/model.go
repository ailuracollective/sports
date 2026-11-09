package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// rulesetModel is the Bun representation of a ruleset row.
type rulesetModel struct {
	bun.BaseModel `bun:"table:rulesets,alias:rs"`

	ID          string    `bun:",pk,type:text"`
	ModalityID  string    `bun:",notnull,type:text"`
	Code        string    `bun:",notnull,type:text"`
	Name        string    `bun:",notnull,type:text"`
	Description string    `bun:",notnull,type:text"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

// versionModel is the Bun representation of a ruleset revision row.
type versionModel struct {
	bun.BaseModel `bun:"table:ruleset_versions,alias:rv"`

	ID          string     `bun:",pk,type:text"`
	RulesetID   string     `bun:",notnull,type:text"`
	Revision    int        `bun:",notnull"`
	State       string     `bun:",notnull"`
	Version     int        `bun:",notnull"`
	CreatedBy   string     `bun:",notnull"`
	PublishedBy string     `bun:",notnull"`
	PublishedAt *time.Time `bun:",nullzero"`
	CreatedAt   time.Time  `bun:",notnull"`
	UpdatedAt   time.Time  `bun:",notnull"`
}

// transitionModel is one audit entry of a revision lifecycle move. Rows
// are append-only: the current state always lives on the revision row.
type transitionModel struct {
	bun.BaseModel `bun:"table:ruleset_version_transitions,alias:rvt"`

	ID        int64     `bun:",pk,autoincrement"`
	VersionID string    `bun:"ruleset_version_id,notnull"`
	FromState string    `bun:"from_state,notnull"`
	ToState   string    `bun:"to_state,notnull"`
	Event     string    `bun:",notnull"`
	Actor     string    `bun:",notnull"`
	CreatedAt time.Time `bun:"created_at,notnull"`
}

// capabilityModel is one typed parameter snapshot inside a revision. The
// capability version is stored per row, so a schema bump cannot reinterpret
// previously published values.
type capabilityModel struct {
	bun.BaseModel `bun:"table:ruleset_version_capabilities,alias:rvc"`

	RulesetVersionID string `bun:",pk,type:text"`
	CapabilityCode   string `bun:",pk,type:text"`
	Version          int    `bun:"capability_version,notnull"`
	Parameters       string `bun:",notnull"`
}

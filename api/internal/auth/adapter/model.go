package adapter

import (
	"time"

	"github.com/uptrace/bun"
)

// userModel is the Bun representation of an account row. The password hash
// column is never exposed by a resource.
type userModel struct {
	bun.BaseModel `bun:"table:users,alias:usr"`

	ID           string    `bun:",pk,type:text"`
	Email        string    `bun:",notnull,type:text"`
	Name         string    `bun:",notnull,type:text"`
	PasswordHash string    `bun:",notnull,type:text"`
	Role         string    `bun:",notnull,type:text"`
	TokenVersion int       `bun:",notnull,default:0"`
	CreatedAt    time.Time `bun:",notnull"`
	UpdatedAt    time.Time `bun:",notnull"`
}

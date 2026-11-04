package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// GetUser loads the account behind an authenticated subject.
type GetUser struct {
	users UserRepository
}

// NewGetUser wires the current-account use case.
func NewGetUser(users UserRepository) *GetUser {
	return &GetUser{users: users}
}

// Execute returns the account with the given id, or apperr.ErrNotFound.
func (g *GetUser) Execute(ctx context.Context, id string) (domain.User, error) {
	if id == "" {
		return domain.User{}, apperr.ErrNotFound
	}
	return g.users.ByID(ctx, id)
}

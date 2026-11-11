package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// ListUsers loads every account for the admin listing.
type ListUsers struct {
	users UserRepository
}

// NewListUsers wires the account-listing use case.
func NewListUsers(users UserRepository) *ListUsers {
	return &ListUsers{users: users}
}

// Execute returns one page of accounts in the requested order. Password
// hashes are part of the entity but never part of the HTTP resource.
func (l *ListUsers) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.User, int, error) {
	return l.users.List(ctx, page, sorts, filters)
}

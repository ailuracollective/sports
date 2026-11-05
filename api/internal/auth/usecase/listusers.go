package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// ListUsers loads every account for the admin listing.
type ListUsers struct {
	users UserRepository
}

// NewListUsers wires the account-listing use case.
func NewListUsers(users UserRepository) *ListUsers {
	return &ListUsers{users: users}
}

// Execute returns every account ordered by creation time. Password hashes are
// part of the entity but never part of the HTTP resource.
func (l *ListUsers) Execute(ctx context.Context) ([]domain.User, error) {
	return l.users.List(ctx)
}

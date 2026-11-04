package adapter

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// UserRepository stores accounts in the Bun database.
type UserRepository struct {
	db *bun.DB
}

// NewUserRepository returns the account repository.
func NewUserRepository(db *bun.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new account. A duplicate email becomes apperr.ErrConflict.
func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	model := toUserModel(user)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("create user: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// ByEmail returns the account with the given normalized email.
func (r *UserRepository) ByEmail(ctx context.Context, email string) (domain.User, error) {
	var model userModel
	if err := r.db.NewSelect().Model(&model).Where("usr.email = ?", email).Scan(ctx); err != nil {
		return domain.User{}, userLookupError("email", err)
	}
	return toUserDomain(model), nil
}

// ByID returns the account with the given id.
func (r *UserRepository) ByID(ctx context.Context, id string) (domain.User, error) {
	var model userModel
	if err := r.db.NewSelect().Model(&model).Where("usr.id = ?", id).Scan(ctx); err != nil {
		return domain.User{}, userLookupError("id", err)
	}
	return toUserDomain(model), nil
}

// userLookupError maps a missing row to apperr.ErrNotFound and keeps every
// other failure wrapped for the generic 500 path.
func userLookupError(field string, err error) error {
	if database.IsNotFound(err) {
		return fmt.Errorf("find user by %s: %w", field, apperr.ErrNotFound)
	}
	return fmt.Errorf("find user by %s: %w", field, err)
}

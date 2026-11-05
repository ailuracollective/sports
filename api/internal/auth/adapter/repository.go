package adapter

import (
	"context"
	"fmt"
	"time"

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

// List returns every account, oldest first and by email within the same
// timestamp so the order is stable.
func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	var models []userModel
	if err := r.db.NewSelect().
		Model(&models).
		Order("usr.created_at ASC", "usr.email ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	users := make([]domain.User, 0, len(models))
	for _, model := range models {
		users = append(users, toUserDomain(model))
	}
	return users, nil
}

// Role returns the current role of an account.
func (r *UserRepository) Role(ctx context.Context, userID string) (domain.Role, error) {
	var role string
	if err := r.db.NewSelect().
		Model((*userModel)(nil)).
		Column("usr.role").
		Where("usr.id = ?", userID).
		Scan(ctx, &role); err != nil {
		if database.IsNotFound(err) {
			return "", fmt.Errorf("find role: %w", apperr.ErrNotFound)
		}
		return "", fmt.Errorf("find role: %w", err)
	}
	return domain.Role(role), nil
}

// SetRoleByEmail changes the role of the account with the given normalized
// email. A missing account becomes apperr.ErrNotFound.
func (r *UserRepository) SetRoleByEmail(ctx context.Context, email string, role domain.Role) error {
	result, err := r.db.NewUpdate().
		Model((*userModel)(nil)).
		Set("role = ?", string(role)).
		Where("usr.email = ?", email).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("set role: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("set role: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("set role: %w", apperr.ErrNotFound)
	}
	return nil
}

// RoleResolver adapts the account repository to the shared web layer, which
// speaks plain strings so it does not depend on the auth domain.
type RoleResolver struct {
	users *UserRepository
}

// NewRoleResolver returns the adapter used by web.Authorize.
func NewRoleResolver(users *UserRepository) *RoleResolver {
	return &RoleResolver{users: users}
}

// Role returns the current role of an account as a string.
func (r *RoleResolver) Role(ctx context.Context, userID string) (string, error) {
	role, err := r.users.Role(ctx, userID)
	return string(role), err
}

// UpdatePassword stores a new password hash and bumps the account's token
// version, which invalidates access tokens issued with the previous version.
func (r *UserRepository) UpdatePassword(ctx context.Context, userID, passwordHash string, changedAt time.Time) error {
	result, err := r.db.NewUpdate().
		Model((*userModel)(nil)).
		Set("password_hash = ?", passwordHash).
		Set("token_version = token_version + 1").
		Set("updated_at = ?", changedAt.UTC()).
		Where("usr.id = ?", userID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("update password: %w", apperr.ErrNotFound)
	}
	return nil
}

// TokenVersion returns the account's current token version.
func (r *UserRepository) TokenVersion(ctx context.Context, userID string) (int, error) {
	var version int
	if err := r.db.NewSelect().
		Model((*userModel)(nil)).
		Column("usr.token_version").
		Where("usr.id = ?", userID).
		Scan(ctx, &version); err != nil {
		if database.IsNotFound(err) {
			return 0, fmt.Errorf("find token version: %w", apperr.ErrNotFound)
		}
		return 0, fmt.Errorf("find token version: %w", err)
	}
	return version, nil
}

// userLookupError maps a missing row to apperr.ErrNotFound and keeps every
// other failure wrapped for the generic 500 path.
func userLookupError(field string, err error) error {
	if database.IsNotFound(err) {
		return fmt.Errorf("find user by %s: %w", field, apperr.ErrNotFound)
	}
	return fmt.Errorf("find user by %s: %w", field, err)
}

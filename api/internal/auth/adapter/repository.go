package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// userSortColumns maps the public sort fields of an account list to their SQL
// expressions.
var userSortColumns = map[string]string{
	"name":       "LOWER(usr.name)",
	"email":      "LOWER(usr.email)",
	"created_at": "usr.created_at",
}

// userFilterColumns maps the public filter fields of an account list to their
// SQL expressions.
var userFilterColumns = map[string]string{
	"name":  "LOWER(usr.name)",
	"email": "LOWER(usr.email)",
}

// applyFilters narrows a select with one case-insensitive contains condition
// per known filter. ParseList rejects unknown fields, so they are ignored here.
func applyFilters(q *bun.SelectQuery, filters []query.Filter, columns map[string]string) *bun.SelectQuery {
	for _, filter := range filters {
		if column, ok := columns[filter.Field]; ok {
			q = q.Where(column+` LIKE ?`+database.LikeEscape, database.LikeContains(filter.Value))
		}
	}
	return q
}

// UserRepository stores accounts in the Bun database.
type UserRepository struct {
	db bun.IDB
}

// NewUserRepository returns the account repository.
func NewUserRepository(db *bun.DB) *UserRepository {
	return &UserRepository{db: db}
}

// WithTx returns a repository that writes through the given transaction.
func (r *UserRepository) WithTx(tx bun.Tx) *UserRepository {
	return &UserRepository{db: tx}
}

// Create inserts a new account. A duplicate email becomes apperr.ErrConflict.
func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	model := toUserModel(user)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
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

// List returns one page of accounts in the requested order. The count is the
// number of accounts before paging.
func (r *UserRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.User, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*userModel)(nil)), filters, userFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	var models []userModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, userFilterColumns).
		OrderExpr(database.OrderBy(sorts, userSortColumns, "usr.created_at ASC, usr.email ASC", "usr.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}

	users := make([]domain.User, 0, len(models))
	for _, model := range models {
		users = append(users, toUserDomain(model))
	}
	return users, int(total), nil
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

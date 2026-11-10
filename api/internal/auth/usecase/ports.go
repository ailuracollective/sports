package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// listAll collects every row of a paginated port by walking its pages of
// 100, the largest page size the HTTP layer allows. Use cases that must
// validate or mutate a whole collection use it; the list endpoints take a
// single page instead.
func listAll[T any](ctx context.Context, list func(context.Context, query.Page, []query.Sort) ([]T, int, error)) ([]T, error) {
	var all []T
	for number := 1; ; number++ {
		items, _, err := list(ctx, query.Page{Number: number, Size: 100}, nil)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(items) < 100 {
			return all, nil
		}
	}
}

// UserRepository stores accounts. Implementations return apperr.ErrNotFound
// when a lookup matches no account and apperr.ErrConflict when a write reuses
// an email.
type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	ByEmail(ctx context.Context, email string) (domain.User, error)
	ByID(ctx context.Context, id string) (domain.User, error)
	// List returns one page of accounts in sort order. The count is the
	// number of matching rows before paging.
	List(ctx context.Context, page query.Page, sorts []query.Sort) ([]domain.User, int, error)
	// UpdatePassword stores a new password hash and bumps the token version.
	UpdatePassword(ctx context.Context, userID, passwordHash string, changedAt time.Time) error
	// TokenVersion returns the version access tokens must carry to be valid.
	TokenVersion(ctx context.Context, userID string) (int, error)
}

// PasswordHasher hashes passwords and verifies them. Verify returns nil only
// when password matches hash.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) error
}

// Token is an issued access token.
type Token struct {
	ID        string
	Value     string
	ExpiresAt time.Time
	ExpiresIn time.Duration
}

// TokenIssuer issues access tokens for an authenticated account and session.
type TokenIssuer interface {
	Issue(user domain.User, sessionID string) (Token, error)
}

// Session is a refreshable login session.
type Session struct {
	ID               string
	UserID           string
	RefreshToken     string
	RefreshExpiresAt time.Time
	RefreshExpiresIn time.Duration
}

// PasswordChangeRepository stores a new password hash and revokes every login
// session of the account in one transaction. A failure leaves the password and
// the sessions untouched.
type PasswordChangeRepository interface {
	Change(ctx context.Context, userID, passwordHash string, changedAt time.Time) error
}

// SessionRepository creates, rotates and revokes refreshable sessions.
type SessionRepository interface {
	Start(ctx context.Context, userID string) (Session, error)
	Rotate(ctx context.Context, refreshToken string) (Session, error)
	Revoke(ctx context.Context, sessionID string) error
	// RevokeAllForUser invalidates every live session of an account.
	RevokeAllForUser(ctx context.Context, userID string) error
}

// TokenPair is an access token plus the session that can renew it.
type TokenPair struct {
	Access  Token
	Session Session
}

// RevocationRepository records revoked access tokens until they expire and
// reports whether a token id has been revoked.
type RevocationRepository interface {
	Revoke(ctx context.Context, tokenID, userID string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, tokenID string) (bool, error)
}

// PasswordResetRepository stores single-use password reset tokens. Create
// invalidates the account's outstanding tokens and Consume returns
// apperr.ErrNotFound for a missing, expired or already used token.
type PasswordResetRepository interface {
	Create(ctx context.Context, userID, token string, expiresAt time.Time) error
	Consume(ctx context.Context, token string) (string, error)
}

// PasswordResetNotifier delivers a password reset token to an account.
type PasswordResetNotifier interface {
	SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error
}

// PermissionRepository stores the permission catalog.
type PermissionRepository interface {
	Create(ctx context.Context, permission domain.Permission) error
	Update(ctx context.Context, permission domain.Permission) error
	Delete(ctx context.Context, id string) error
	ByID(ctx context.Context, id string) (domain.Permission, error)
	ByName(ctx context.Context, name string) (domain.Permission, error)
	// List returns one page of permissions in sort order.
	List(ctx context.Context, page query.Page, sorts []query.Sort) ([]domain.Permission, int, error)
}

// RoleRepository stores roles and the permissions each role grants.
type RoleRepository interface {
	Create(ctx context.Context, role domain.Role) error
	Update(ctx context.Context, role domain.Role) error
	Delete(ctx context.Context, id string) error
	ByID(ctx context.Context, id string) (domain.Role, error)
	ByName(ctx context.Context, name string) (domain.Role, error)
	// List returns one page of roles in sort order.
	List(ctx context.Context, page query.Page, sorts []query.Sort) ([]domain.Role, int, error)
	// Permissions returns one page of the permissions granted by the role.
	Permissions(ctx context.Context, roleID string, page query.Page, sorts []query.Sort) ([]domain.Permission, int, error)
	// SetPermissions replaces every permission of the role.
	SetPermissions(ctx context.Context, roleID string, permissionIDs []string) error
}

// UserAccessRepository assigns roles and direct permissions to accounts.
type UserAccessRepository interface {
	// Roles returns one page of the roles assigned to the account.
	Roles(ctx context.Context, userID string, page query.Page, sorts []query.Sort) ([]domain.Role, int, error)
	// SetRoles replaces every role of the account.
	SetRoles(ctx context.Context, userID string, roleIDs []string) error
	// AddRole grants one role and keeps the existing ones.
	AddRole(ctx context.Context, userID, roleID string) error
	// EffectivePermissions returns one page of the direct permissions plus
	// the permissions of every assigned role.
	EffectivePermissions(ctx context.Context, userID string, page query.Page, sorts []query.Sort) ([]domain.Permission, int, error)
	// SetDirectPermissions replaces the permissions granted directly to the
	// account, leaving role-derived permissions untouched.
	SetDirectPermissions(ctx context.Context, userID string, permissionIDs []string) error
	// HasPermission reports whether the account holds the permission directly
	// or through a role. It returns apperr.ErrNotFound when the account does not
	// exist.
	HasPermission(ctx context.Context, userID, permission string) (bool, error)
}

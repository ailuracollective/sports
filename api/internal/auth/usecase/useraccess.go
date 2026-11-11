package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// UserAccess manages the roles and direct permissions of an account.
type UserAccess struct {
	users       UserRepository
	roles       RoleRepository
	permissions PermissionRepository
	access      UserAccessRepository
}

// NewUserAccess wires the account authorization use cases.
func NewUserAccess(users UserRepository, roles RoleRepository, permissions PermissionRepository, access UserAccessRepository) *UserAccess {
	return &UserAccess{users: users, roles: roles, permissions: permissions, access: access}
}

// Roles returns one page of the roles assigned to the account.
func (u *UserAccess) Roles(ctx context.Context, userID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Role, int, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, 0, err
	}
	return u.access.Roles(ctx, userID, page, sorts, filters)
}

// SetRoles replaces every role of the account and returns the new set.
func (u *UserAccess) SetRoles(ctx context.Context, userID string, roleIDs []string) ([]domain.Role, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	known, _, err := u.roles.List(ctx, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	if unknown := unknownIDs(roleIDs, known, func(role domain.Role) string { return role.ID }); len(unknown) > 0 {
		return nil, &UnknownReferencesError{Kind: "role", IDs: unknown}
	}
	if err := u.access.SetRoles(ctx, userID, roleIDs); err != nil {
		return nil, err
	}
	roles, _, err := u.access.Roles(ctx, userID, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	return roles, nil
}

// Permissions returns one page of the effective permissions of the account:
// its direct permissions plus the permissions of every assigned role.
func (u *UserAccess) Permissions(ctx context.Context, userID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, 0, err
	}
	return u.access.EffectivePermissions(ctx, userID, page, sorts, filters)
}

// SetDirectPermissions replaces the permissions granted directly to the
// account and returns the new effective set. Role-derived permissions are not
// touched.
func (u *UserAccess) SetDirectPermissions(ctx context.Context, userID string, permissionIDs []string) ([]domain.Permission, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	known, _, err := u.permissions.List(ctx, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	if unknown := unknownIDs(permissionIDs, known, func(permission domain.Permission) string { return permission.ID }); len(unknown) > 0 {
		return nil, &UnknownReferencesError{Kind: "permission", IDs: unknown}
	}
	if err := u.access.SetDirectPermissions(ctx, userID, permissionIDs); err != nil {
		return nil, err
	}
	permissions, _, err := u.access.EffectivePermissions(ctx, userID, query.Page{Number: 1, Size: collectionPageSize}, nil, nil)
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

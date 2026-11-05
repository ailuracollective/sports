package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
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

// Roles returns the roles assigned to the account.
func (u *UserAccess) Roles(ctx context.Context, userID string) ([]domain.Role, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	return u.access.Roles(ctx, userID)
}

// SetRoles replaces every role of the account and returns the new set.
func (u *UserAccess) SetRoles(ctx context.Context, userID string, roleIDs []string) ([]domain.Role, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	known, err := u.roles.List(ctx)
	if err != nil {
		return nil, err
	}
	if unknown := unknownIDs(roleIDs, known, func(role domain.Role) string { return role.ID }); len(unknown) > 0 {
		return nil, &UnknownReferencesError{Kind: "role", IDs: unknown}
	}
	if err := u.access.SetRoles(ctx, userID, roleIDs); err != nil {
		return nil, err
	}
	return u.access.Roles(ctx, userID)
}

// Permissions returns the effective permissions of the account: its direct
// permissions plus the permissions of every assigned role.
func (u *UserAccess) Permissions(ctx context.Context, userID string) ([]domain.Permission, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	return u.access.EffectivePermissions(ctx, userID)
}

// SetDirectPermissions replaces the permissions granted directly to the
// account and returns the new effective set. Role-derived permissions are not
// touched.
func (u *UserAccess) SetDirectPermissions(ctx context.Context, userID string, permissionIDs []string) ([]domain.Permission, error) {
	if _, err := u.users.ByID(ctx, userID); err != nil {
		return nil, err
	}
	known, err := u.permissions.List(ctx)
	if err != nil {
		return nil, err
	}
	if unknown := unknownIDs(permissionIDs, known, func(permission domain.Permission) string { return permission.ID }); len(unknown) > 0 {
		return nil, &UnknownReferencesError{Kind: "permission", IDs: unknown}
	}
	if err := u.access.SetDirectPermissions(ctx, userID, permissionIDs); err != nil {
		return nil, err
	}
	return u.access.EffectivePermissions(ctx, userID)
}

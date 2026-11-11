package adapter

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// Roles returns one page of the roles assigned to the account.
func (r *UserAccessRepository) Roles(ctx context.Context, userID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Role, int, error) {
	total, err := applyFilters(
		r.db.NewSelect().Model((*roleModel)(nil)).
			Join("JOIN user_roles AS ur ON ur.role_id = role.id").
			Where("ur.user_id = ?", userID),
		filters, roleFilterColumns,
	).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count user roles: %w", err)
	}
	var models []roleModel
	if err := applyFilters(
		r.db.NewSelect().
			Model(&models).
			Join("JOIN user_roles AS ur ON ur.role_id = role.id").
			Where("ur.user_id = ?", userID),
		filters, roleFilterColumns,
	).
		OrderExpr(database.OrderBy(sorts, roleSortColumns, "role.name ASC", "role.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list user roles: %w", err)
	}
	return toRoleDomains(models), int(total), nil
}

// SetRoles replaces every role of the account.
func (r *UserAccessRepository) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	ids := uniqueIDs(roleIDs)
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*userRoleModel)(nil)).
			Where("user_id = ?", userID).Exec(ctx); err != nil {
			return fmt.Errorf("clear user roles: %w", err)
		}
		if len(ids) == 0 {
			return nil
		}
		rows := make([]userRoleModel, 0, len(ids))
		for _, id := range ids {
			rows = append(rows, userRoleModel{UserID: userID, RoleID: id})
		}
		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return fmt.Errorf("set user roles: %w", err)
		}
		return nil
	})
}

// AddRole grants one role and keeps the account's other roles.
func (r *UserAccessRepository) AddRole(ctx context.Context, userID, roleID string) error {
	if _, err := r.db.NewInsert().
		Model(&userRoleModel{UserID: userID, RoleID: roleID}).
		On("CONFLICT DO NOTHING").
		Exec(ctx); err != nil {
		return fmt.Errorf("add user role: %w", err)
	}
	return nil
}

// EffectivePermissions returns one page of the direct permissions plus the
// permissions of every assigned role.
func (r *UserAccessRepository) EffectivePermissions(ctx context.Context, userID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	// The WHERE is built once so the count and the page agree.
	applyWhere := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = applyFilters(q, filters, permissionFilterColumns)
		return q.WhereGroup(" AND ", func(group *bun.SelectQuery) *bun.SelectQuery {
			return group.
				Where("perm.id IN (SELECT permission_id FROM user_permissions WHERE user_id = ?)", userID).
				WhereOr("perm.id IN (SELECT rp.permission_id FROM user_roles ur JOIN role_permissions rp ON rp.role_id = ur.role_id WHERE ur.user_id = ?)", userID)
		})
	}
	total, err := applyWhere(r.db.NewSelect().Model((*permissionModel)(nil))).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count effective permissions: %w", err)
	}
	var models []permissionModel
	if err := applyWhere(r.db.NewSelect().Model(&models)).
		OrderExpr(database.OrderBy(sorts, permissionSortColumns, "perm.name ASC", "perm.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list effective permissions: %w", err)
	}
	return toPermissionDomains(models), int(total), nil
}

// SetDirectPermissions replaces the permissions granted directly to the
// account, leaving role-derived permissions untouched.
func (r *UserAccessRepository) SetDirectPermissions(ctx context.Context, userID string, permissionIDs []string) error {
	ids := uniqueIDs(permissionIDs)
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*userPermissionModel)(nil)).
			Where("user_id = ?", userID).Exec(ctx); err != nil {
			return fmt.Errorf("clear user permissions: %w", err)
		}
		if len(ids) == 0 {
			return nil
		}
		rows := make([]userPermissionModel, 0, len(ids))
		for _, id := range ids {
			rows = append(rows, userPermissionModel{UserID: userID, PermissionID: id})
		}
		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return fmt.Errorf("set user permissions: %w", err)
		}
		return nil
	})
}

// HasPermission reports whether the account holds the permission directly or
// through a role. One round trip answers both the account's existence and the
// grant, so middleware keeps its 401/403 split.
func (r *UserAccessRepository) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	var userExists, allowed int
	err := r.db.QueryRowContext(ctx, `
SELECT
	EXISTS(SELECT 1 FROM users WHERE id = ?),
	EXISTS(
		SELECT 1 FROM user_permissions up
		JOIN permissions p ON p.id = up.permission_id
		WHERE up.user_id = ? AND p.name = ?
	) OR EXISTS(
		SELECT 1 FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ? AND p.name = ?
	)`, userID, userID, permission, userID, permission).Scan(&userExists, &allowed)
	if err != nil {
		return false, fmt.Errorf("check permission %s: %w", permission, err)
	}
	if userExists == 0 {
		return false, fmt.Errorf("check permission %s: %w", permission, apperr.ErrNotFound)
	}
	return allowed != 0, nil
}

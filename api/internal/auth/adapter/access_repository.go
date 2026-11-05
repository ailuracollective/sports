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

// permissionModel is the Bun representation of a permission row.
type permissionModel struct {
	bun.BaseModel `bun:"table:permissions,alias:perm"`

	ID          string    `bun:",pk,type:text"`
	Name        string    `bun:",notnull,type:text"`
	Description string    `bun:",notnull,type:text"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

// roleModel is the Bun representation of a role row.
type roleModel struct {
	bun.BaseModel `bun:"table:roles,alias:role"`

	ID          string    `bun:",pk,type:text"`
	Name        string    `bun:",notnull,type:text"`
	Description string    `bun:",notnull,type:text"`
	CreatedAt   time.Time `bun:",notnull"`
	UpdatedAt   time.Time `bun:",notnull"`
}

type rolePermissionModel struct {
	bun.BaseModel `bun:"table:role_permissions"`

	RoleID       string `bun:"role_id,pk,type:text"`
	PermissionID string `bun:"permission_id,pk,type:text"`
}

type userRoleModel struct {
	bun.BaseModel `bun:"table:user_roles"`

	UserID string `bun:"user_id,pk,type:text"`
	RoleID string `bun:"role_id,pk,type:text"`
}

type userPermissionModel struct {
	bun.BaseModel `bun:"table:user_permissions"`

	UserID       string `bun:"user_id,pk,type:text"`
	PermissionID string `bun:"permission_id,pk,type:text"`
}

// PermissionRepository stores the permission catalog.
type PermissionRepository struct {
	db *bun.DB
}

// NewPermissionRepository returns the permission repository.
func NewPermissionRepository(db *bun.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// RoleRepository stores roles and the permissions each role grants.
type RoleRepository struct {
	db *bun.DB
}

// NewRoleRepository returns the role repository.
func NewRoleRepository(db *bun.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// UserAccessRepository assigns roles and direct permissions to accounts.
type UserAccessRepository struct {
	db *bun.DB
}

// NewUserAccessRepository returns the account-authorization repository.
func NewUserAccessRepository(db *bun.DB) *UserAccessRepository {
	return &UserAccessRepository{db: db}
}

// CreatePermission inserts a permission. A duplicate name becomes
// apperr.ErrConflict.
func (r *PermissionRepository) Create(ctx context.Context, permission domain.Permission) error {
	model := toPermissionModel(permission)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("create permission: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create permission: %w", err)
	}
	return nil
}

// UpdatePermission stores the name and description of an existing permission.
func (r *PermissionRepository) Update(ctx context.Context, permission domain.Permission) error {
	result, err := r.db.NewUpdate().
		Model((*permissionModel)(nil)).
		Set("name = ?", permission.Name).
		Set("description = ?", permission.Description).
		Set("updated_at = ?", permission.UpdatedAt).
		Where("perm.id = ?", permission.ID).
		Exec(ctx)
	if err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("update permission: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("update permission: %w", err)
	}
	return requireAffected(result, "update permission")
}

// DeletePermission removes the permission and every relationship that points
// at it.
func (r *PermissionRepository) Delete(ctx context.Context, id string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*rolePermissionModel)(nil)).
			Where("permission_id = ?", id).Exec(ctx); err != nil {
			return fmt.Errorf("delete permission relationships: %w", err)
		}
		if _, err := tx.NewDelete().Model((*userPermissionModel)(nil)).
			Where("permission_id = ?", id).Exec(ctx); err != nil {
			return fmt.Errorf("delete permission grants: %w", err)
		}
		result, err := tx.NewDelete().Model((*permissionModel)(nil)).
			Where("perm.id = ?", id).Exec(ctx)
		if err != nil {
			return fmt.Errorf("delete permission: %w", err)
		}
		return requireAffected(result, "delete permission")
	})
}

// PermissionByID returns the permission with the given id.
func (r *PermissionRepository) ByID(ctx context.Context, id string) (domain.Permission, error) {
	var model permissionModel
	if err := r.db.NewSelect().Model(&model).Where("perm.id = ?", id).Scan(ctx); err != nil {
		return domain.Permission{}, accessLookupError("permission", err)
	}
	return toPermissionDomain(model), nil
}

// PermissionByName returns the permission with the given name.
func (r *PermissionRepository) ByName(ctx context.Context, name string) (domain.Permission, error) {
	var model permissionModel
	if err := r.db.NewSelect().Model(&model).Where("perm.name = ?", name).Scan(ctx); err != nil {
		return domain.Permission{}, accessLookupError("permission", err)
	}
	return toPermissionDomain(model), nil
}

// ListPermissions returns every permission ordered by name.
func (r *PermissionRepository) List(ctx context.Context) ([]domain.Permission, error) {
	var models []permissionModel
	if err := r.db.NewSelect().Model(&models).Order("perm.name ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	return toPermissionDomains(models), nil
}

// CreateRole inserts a role. A duplicate name becomes apperr.ErrConflict.
func (r *RoleRepository) Create(ctx context.Context, role domain.Role) error {
	model := toRoleModel(role)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("create role: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create role: %w", err)
	}
	return nil
}

// UpdateRole stores the name and description of an existing role.
func (r *RoleRepository) Update(ctx context.Context, role domain.Role) error {
	result, err := r.db.NewUpdate().
		Model((*roleModel)(nil)).
		Set("name = ?", role.Name).
		Set("description = ?", role.Description).
		Set("updated_at = ?", role.UpdatedAt).
		Where("role.id = ?", role.ID).
		Exec(ctx)
	if err != nil {
		if database.IsConstraintViolation(err) {
			return fmt.Errorf("update role: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("update role: %w", err)
	}
	return requireAffected(result, "update role")
}

// DeleteRole removes the role and every relationship that points at it.
func (r *RoleRepository) Delete(ctx context.Context, id string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*rolePermissionModel)(nil)).
			Where("role_id = ?", id).Exec(ctx); err != nil {
			return fmt.Errorf("delete role permissions: %w", err)
		}
		if _, err := tx.NewDelete().Model((*userRoleModel)(nil)).
			Where("role_id = ?", id).Exec(ctx); err != nil {
			return fmt.Errorf("delete role assignments: %w", err)
		}
		result, err := tx.NewDelete().Model((*roleModel)(nil)).
			Where("role.id = ?", id).Exec(ctx)
		if err != nil {
			return fmt.Errorf("delete role: %w", err)
		}
		return requireAffected(result, "delete role")
	})
}

// RoleByID returns the role with the given id.
func (r *RoleRepository) ByID(ctx context.Context, id string) (domain.Role, error) {
	var model roleModel
	if err := r.db.NewSelect().Model(&model).Where("role.id = ?", id).Scan(ctx); err != nil {
		return domain.Role{}, accessLookupError("role", err)
	}
	return toRoleDomain(model), nil
}

// RoleByName returns the role with the given name.
func (r *RoleRepository) ByName(ctx context.Context, name string) (domain.Role, error) {
	var model roleModel
	if err := r.db.NewSelect().Model(&model).Where("role.name = ?", name).Scan(ctx); err != nil {
		return domain.Role{}, accessLookupError("role", err)
	}
	return toRoleDomain(model), nil
}

// ListRoles returns every role ordered by name.
func (r *RoleRepository) List(ctx context.Context) ([]domain.Role, error) {
	var models []roleModel
	if err := r.db.NewSelect().Model(&models).Order("role.name ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return toRoleDomains(models), nil
}

// RolePermissions returns the permissions granted by the role.
func (r *RoleRepository) Permissions(ctx context.Context, roleID string) ([]domain.Permission, error) {
	var models []permissionModel
	if err := r.db.NewSelect().
		Model(&models).
		Join("JOIN role_permissions AS rp ON rp.permission_id = perm.id").
		Where("rp.role_id = ?", roleID).
		Order("perm.name ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list role permissions: %w", err)
	}
	return toPermissionDomains(models), nil
}

// SetRolePermissions replaces every permission of the role.
func (r *RoleRepository) SetPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	ids := uniqueIDs(permissionIDs)
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*rolePermissionModel)(nil)).
			Where("role_id = ?", roleID).Exec(ctx); err != nil {
			return fmt.Errorf("clear role permissions: %w", err)
		}
		if len(ids) == 0 {
			return nil
		}
		rows := make([]rolePermissionModel, 0, len(ids))
		for _, id := range ids {
			rows = append(rows, rolePermissionModel{RoleID: roleID, PermissionID: id})
		}
		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return fmt.Errorf("set role permissions: %w", err)
		}
		return nil
	})
}

// Roles returns the roles assigned to the account.
func (r *UserAccessRepository) Roles(ctx context.Context, userID string) ([]domain.Role, error) {
	var models []roleModel
	if err := r.db.NewSelect().
		Model(&models).
		Join("JOIN user_roles AS ur ON ur.role_id = role.id").
		Where("ur.user_id = ?", userID).
		Order("role.name ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list user roles: %w", err)
	}
	return toRoleDomains(models), nil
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

// EffectivePermissions returns the direct permissions plus the permissions of
// every assigned role.
func (r *UserAccessRepository) EffectivePermissions(ctx context.Context, userID string) ([]domain.Permission, error) {
	var models []permissionModel
	if err := r.db.NewSelect().
		Model(&models).
		Where("perm.id IN (SELECT permission_id FROM user_permissions WHERE user_id = ?)", userID).
		WhereOr("perm.id IN (SELECT rp.permission_id FROM user_roles ur JOIN role_permissions rp ON rp.role_id = ur.role_id WHERE ur.user_id = ?)", userID).
		Order("perm.name ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list effective permissions: %w", err)
	}
	return toPermissionDomains(models), nil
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
// through a role.
func (r *UserAccessRepository) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	var exists int
	if err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)`, userID).Scan(&exists); err != nil {
		return false, fmt.Errorf("find permission account: %w", err)
	}
	if exists == 0 {
		return false, fmt.Errorf("find permission account: %w", apperr.ErrNotFound)
	}

	var allowed int
	err := r.db.QueryRowContext(ctx, `
SELECT EXISTS(
	SELECT 1 FROM user_permissions up
	JOIN permissions p ON p.id = up.permission_id
	WHERE up.user_id = ? AND p.name = ?
) OR EXISTS(
	SELECT 1 FROM user_roles ur
	JOIN role_permissions rp ON rp.role_id = ur.role_id
	JOIN permissions p ON p.id = rp.permission_id
	WHERE ur.user_id = ? AND p.name = ?
)`, userID, permission, userID, permission).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check permission %s: %w", permission, err)
	}
	return allowed != 0, nil
}

// requireAffected maps an update or delete that matched no row to NotFound.
func requireAffected(result interface{ RowsAffected() (int64, error) }, operation string) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	if affected == 0 {
		return fmt.Errorf("%s: %w", operation, apperr.ErrNotFound)
	}
	return nil
}

// accessLookupError maps a missing row to apperr.ErrNotFound.
func accessLookupError(kind string, err error) error {
	if database.IsNotFound(err) {
		return fmt.Errorf("find %s: %w", kind, apperr.ErrNotFound)
	}
	return fmt.Errorf("find %s: %w", kind, err)
}

// uniqueIDs keeps the first occurrence of each id so a relationship document
// with duplicates does not violate a composite primary key.
func uniqueIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func toPermissionModel(permission domain.Permission) permissionModel {
	return permissionModel{
		ID:          permission.ID,
		Name:        permission.Name,
		Description: permission.Description,
		CreatedAt:   permission.CreatedAt,
		UpdatedAt:   permission.UpdatedAt,
	}
}

func toPermissionDomain(model permissionModel) domain.Permission {
	return domain.Permission{
		ID:          model.ID,
		Name:        model.Name,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func toPermissionDomains(models []permissionModel) []domain.Permission {
	permissions := make([]domain.Permission, 0, len(models))
	for _, model := range models {
		permissions = append(permissions, toPermissionDomain(model))
	}
	return permissions
}

func toRoleModel(role domain.Role) roleModel {
	return roleModel{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}

func toRoleDomain(model roleModel) domain.Role {
	return domain.Role{
		ID:          model.ID,
		Name:        model.Name,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func toRoleDomains(models []roleModel) []domain.Role {
	roles := make([]domain.Role, 0, len(models))
	for _, model := range models {
		roles = append(roles, toRoleDomain(model))
	}
	return roles
}

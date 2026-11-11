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

// Create inserts a permission. A duplicate name becomes
// apperr.ErrConflict.
func (r *PermissionRepository) Create(ctx context.Context, permission domain.Permission) error {
	model := toPermissionModel(permission)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("create permission: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create permission: %w", err)
	}
	return nil
}

// Update stores the name and description of an existing permission.
func (r *PermissionRepository) Update(ctx context.Context, permission domain.Permission) error {
	result, err := r.db.NewUpdate().
		Model((*permissionModel)(nil)).
		Set("name = ?", permission.Name).
		Set("description = ?", permission.Description).
		Set("updated_at = ?", permission.UpdatedAt).
		Where("perm.id = ?", permission.ID).
		Exec(ctx)
	if err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("update permission: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("update permission: %w", err)
	}
	return requireAffected(result, "update permission")
}

// Delete removes the permission and every relationship that points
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

// ByID returns the permission with the given id.
func (r *PermissionRepository) ByID(ctx context.Context, id string) (domain.Permission, error) {
	var model permissionModel
	if err := r.db.NewSelect().Model(&model).Where("perm.id = ?", id).Scan(ctx); err != nil {
		return domain.Permission{}, accessLookupError("permission", err)
	}
	return toPermissionDomain(model), nil
}

// ByName returns the permission with the given name.
func (r *PermissionRepository) ByName(ctx context.Context, name string) (domain.Permission, error) {
	var model permissionModel
	if err := r.db.NewSelect().Model(&model).Where("perm.name = ?", name).Scan(ctx); err != nil {
		return domain.Permission{}, accessLookupError("permission", err)
	}
	return toPermissionDomain(model), nil
}

// permissionSortColumns maps the public sort fields of a permission list to
// their SQL expressions.
var permissionSortColumns = map[string]string{
	"name":       "LOWER(perm.name)",
	"created_at": "perm.created_at",
}

// roleSortColumns maps the public sort fields of a role collection to their
// SQL expressions.
var roleSortColumns = map[string]string{
	"name":       "LOWER(role.name)",
	"created_at": "role.created_at",
}

// permissionFilterColumns maps the public filter fields of a permission
// collection to their SQL expressions.
var permissionFilterColumns = map[string]string{
	"name": "LOWER(perm.name)",
}

// roleFilterColumns maps the public filter fields of a role collection to their
// SQL expressions.
var roleFilterColumns = map[string]string{
	"name": "LOWER(role.name)",
}

// List returns one page of permissions in the requested order. The count is
// the number of rows before paging.
func (r *PermissionRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*permissionModel)(nil)), filters, permissionFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count permissions: %w", err)
	}
	var models []permissionModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, permissionFilterColumns).
		OrderExpr(database.OrderBy(sorts, permissionSortColumns, "perm.name ASC", "perm.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list permissions: %w", err)
	}
	return toPermissionDomains(models), int(total), nil
}

// Create inserts a role. A duplicate name becomes apperr.ErrConflict.
func (r *RoleRepository) Create(ctx context.Context, role domain.Role) error {
	model := toRoleModel(role)
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("create role: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("create role: %w", err)
	}
	return nil
}

// Update stores the name and description of an existing role.
func (r *RoleRepository) Update(ctx context.Context, role domain.Role) error {
	result, err := r.db.NewUpdate().
		Model((*roleModel)(nil)).
		Set("name = ?", role.Name).
		Set("description = ?", role.Description).
		Set("updated_at = ?", role.UpdatedAt).
		Where("role.id = ?", role.ID).
		Exec(ctx)
	if err != nil {
		if sqlite.IsConstraintViolation(err) {
			return fmt.Errorf("update role: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("update role: %w", err)
	}
	return requireAffected(result, "update role")
}

// Delete removes the role and every relationship that points at it.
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

// ByID returns the role with the given id.
func (r *RoleRepository) ByID(ctx context.Context, id string) (domain.Role, error) {
	var model roleModel
	if err := r.db.NewSelect().Model(&model).Where("role.id = ?", id).Scan(ctx); err != nil {
		return domain.Role{}, accessLookupError("role", err)
	}
	return toRoleDomain(model), nil
}

// ByName returns the role with the given name.
func (r *RoleRepository) ByName(ctx context.Context, name string) (domain.Role, error) {
	var model roleModel
	if err := r.db.NewSelect().Model(&model).Where("role.name = ?", name).Scan(ctx); err != nil {
		return domain.Role{}, accessLookupError("role", err)
	}
	return toRoleDomain(model), nil
}

// List returns one page of roles in the requested order.
func (r *RoleRepository) List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Role, int, error) {
	total, err := applyFilters(r.db.NewSelect().Model((*roleModel)(nil)), filters, roleFilterColumns).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count roles: %w", err)
	}
	var models []roleModel
	if err := applyFilters(r.db.NewSelect().Model(&models), filters, roleFilterColumns).
		OrderExpr(database.OrderBy(sorts, roleSortColumns, "role.name ASC", "role.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list roles: %w", err)
	}
	return toRoleDomains(models), int(total), nil
}

// Permissions returns one page of the permissions granted by the role.
func (r *RoleRepository) Permissions(ctx context.Context, roleID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Permission, int, error) {
	total, err := applyFilters(
		r.db.NewSelect().Model((*permissionModel)(nil)).
			Join("JOIN role_permissions AS rp ON rp.permission_id = perm.id").
			Where("rp.role_id = ?", roleID),
		filters, permissionFilterColumns,
	).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count role permissions: %w", err)
	}
	var models []permissionModel
	if err := applyFilters(
		r.db.NewSelect().
			Model(&models).
			Join("JOIN role_permissions AS rp ON rp.permission_id = perm.id").
			Where("rp.role_id = ?", roleID),
		filters, permissionFilterColumns,
	).
		OrderExpr(database.OrderBy(sorts, permissionSortColumns, "perm.name ASC", "perm.id ASC")).
		Limit(int64(page.Size)).Offset(int64(page.Offset())).
		Scan(ctx); err != nil {
		return nil, 0, fmt.Errorf("list role permissions: %w", err)
	}
	return toPermissionDomains(models), int(total), nil
}

// SetPermissions replaces every permission of the role.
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

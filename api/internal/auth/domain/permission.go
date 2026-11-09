package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
)

// Built-in role names. They are seeded by the permissions migration and cannot
// be renamed or deleted.
const (
	RoleAdminName = "admin"
	RoleUserName  = "user"
)

const (
	// MinAccessNameLength is the shortest permission or role name.
	MinAccessNameLength = 3
	// MaxAccessNameLength is the longest permission or role name.
	MaxAccessNameLength = 100
	// MaxDescriptionLength is the longest permission or role description.
	MaxDescriptionLength = 255
)

// Permission names enforced by the API routes. They are also the initial
// catalog the permissions migration seeds.
const (
	PermissionUsersList              = "users.list"
	PermissionUsersRead              = "users.read"
	PermissionUsersRolesUpdate       = "users.roles.update"
	PermissionUsersPermissionsUpdate = "users.permissions.update"
	PermissionRolesList              = "roles.list"
	PermissionRolesRead              = "roles.read"
	PermissionRolesCreate            = "roles.create"
	PermissionRolesUpdate            = "roles.update"
	PermissionRolesDelete            = "roles.delete"
	PermissionRolesPermissionsUpdate = "roles.permissions.update"
	PermissionPermissionsList        = "permissions.list"
	PermissionPermissionsRead        = "permissions.read"
	PermissionPermissionsCreate      = "permissions.create"
	PermissionPermissionsUpdate      = "permissions.update"
	PermissionPermissionsDelete      = "permissions.delete"

	PermissionDisciplinesRead       = authz.PermissionDisciplinesRead
	PermissionDisciplinesCreate     = authz.PermissionDisciplinesCreate
	PermissionDisciplinesUpdate     = authz.PermissionDisciplinesUpdate
	PermissionDisciplinesDeactivate = authz.PermissionDisciplinesDeactivate
	PermissionModalitiesRead        = authz.PermissionModalitiesRead
	PermissionModalitiesCreate      = authz.PermissionModalitiesCreate
	PermissionModalitiesUpdate      = authz.PermissionModalitiesUpdate
	PermissionModalitiesDeactivate  = authz.PermissionModalitiesDeactivate
	PermissionCapabilitiesRead      = authz.PermissionCapabilitiesRead
	PermissionRulesetsRead          = authz.PermissionRulesetsRead
	PermissionRulesetsCreate        = authz.PermissionRulesetsCreate
	PermissionRulesetsUpdate        = authz.PermissionRulesetsUpdate
	PermissionRulesetsPublish       = authz.PermissionRulesetsPublish
)

// accessNamePattern accepts lowercase names that start with a letter and use
// dots, underscores or hyphens as separators, such as "users.list".
var accessNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*([._-][a-z0-9]+)*$`)

// Permission is a named ability that a role or an account can hold.
type Permission struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Role groups permissions. Accounts receive roles, and every permission of an
// assigned role counts as granted.
type Role struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PermissionSeed is one entry of the initial permission catalog.
type PermissionSeed struct {
	Name        string
	Description string
}

// Catalog returns the permissions the routes declare, which the migration seeds
// and grants to the admin role.
func Catalog() []PermissionSeed {
	return []PermissionSeed{
		{Name: PermissionUsersList, Description: "List accounts"},
		{Name: PermissionUsersRead, Description: "Read one account"},
		{Name: PermissionUsersRolesUpdate, Description: "Change an account's roles"},
		{Name: PermissionUsersPermissionsUpdate, Description: "Change an account's direct permissions"},
		{Name: PermissionRolesList, Description: "List roles"},
		{Name: PermissionRolesRead, Description: "Read one role"},
		{Name: PermissionRolesCreate, Description: "Create roles"},
		{Name: PermissionRolesUpdate, Description: "Rename or describe roles"},
		{Name: PermissionRolesDelete, Description: "Delete roles"},
		{Name: PermissionRolesPermissionsUpdate, Description: "Change a role's permissions"},
		{Name: PermissionPermissionsList, Description: "List permissions"},
		{Name: PermissionPermissionsRead, Description: "Read one permission"},
		{Name: PermissionPermissionsCreate, Description: "Create permissions"},
		{Name: PermissionPermissionsUpdate, Description: "Rename or describe permissions"},
		{Name: PermissionPermissionsDelete, Description: "Delete permissions"},
		{Name: PermissionDisciplinesRead, Description: "Read disciplines"},
		{Name: PermissionDisciplinesCreate, Description: "Create disciplines"},
		{Name: PermissionDisciplinesUpdate, Description: "Update disciplines"},
		{Name: PermissionDisciplinesDeactivate, Description: "Deactivate disciplines"},
		{Name: PermissionModalitiesRead, Description: "Read modalities"},
		{Name: PermissionModalitiesCreate, Description: "Create modalities"},
		{Name: PermissionModalitiesUpdate, Description: "Update modalities"},
		{Name: PermissionModalitiesDeactivate, Description: "Deactivate modalities"},
		{Name: PermissionCapabilitiesRead, Description: "Read capabilities"},
		{Name: PermissionRulesetsRead, Description: "Read rulesets"},
		{Name: PermissionRulesetsCreate, Description: "Create rulesets"},
		{Name: PermissionRulesetsUpdate, Description: "Update rulesets"},
		{Name: PermissionRulesetsPublish, Description: "Publish rulesets"},
	}
}

// NormalizePermissionName trims and lowercases a permission name.
func NormalizePermissionName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// NormalizeRoleName trims and lowercases a role name.
func NormalizeRoleName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// ValidatePermission returns the invalid fields of a permission.
func ValidatePermission(name, description string) error {
	fields := accessNameFields("name", name)
	fields = append(fields, descriptionFields(description)...)
	return apperr.Validation(fields...)
}

// ValidateRole returns the invalid fields of a role.
func ValidateRole(name, description string) error {
	fields := accessNameFields("name", name)
	fields = append(fields, descriptionFields(description)...)
	return apperr.Validation(fields...)
}

// IsBuiltInRole reports whether name is one of the seeded roles.
func IsBuiltInRole(name string) bool {
	return name == RoleAdminName || name == RoleUserName
}

// ValidAccessName reports whether name matches the permission and role naming
// rule. The HTTP validation rule delegates to this function.
func ValidAccessName(name string) bool {
	return accessNamePattern.MatchString(name)
}

func accessNameFields(field, name string) []apperr.FieldError {
	switch {
	case name == "":
		return []apperr.FieldError{{Field: field, Detail: "is required"}}
	case len(name) < MinAccessNameLength:
		return []apperr.FieldError{{Field: field, Detail: "must be at least 3 characters"}}
	case len(name) > MaxAccessNameLength:
		return []apperr.FieldError{{Field: field, Detail: "must be at most 100 characters"}}
	case !ValidAccessName(name):
		return []apperr.FieldError{{
			Field:  field,
			Detail: "must start with a letter and contain only lowercase letters, digits, dots, underscores or hyphens",
		}}
	}
	return nil
}

func descriptionFields(description string) []apperr.FieldError {
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		return []apperr.FieldError{{Field: "description", Detail: "must be at most 255 characters"}}
	}
	return nil
}

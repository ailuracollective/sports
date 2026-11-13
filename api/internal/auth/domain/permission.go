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

	PermissionDisciplinesRead            = authz.PermissionDisciplinesRead
	PermissionDisciplinesCreate          = authz.PermissionDisciplinesCreate
	PermissionDisciplinesUpdate          = authz.PermissionDisciplinesUpdate
	PermissionDisciplinesDeactivate      = authz.PermissionDisciplinesDeactivate
	PermissionModalitiesRead             = authz.PermissionModalitiesRead
	PermissionModalitiesCreate           = authz.PermissionModalitiesCreate
	PermissionModalitiesUpdate           = authz.PermissionModalitiesUpdate
	PermissionModalitiesDeactivate       = authz.PermissionModalitiesDeactivate
	PermissionCapabilitiesRead           = authz.PermissionCapabilitiesRead
	PermissionRulesetsRead               = authz.PermissionRulesetsRead
	PermissionRulesetsCreate             = authz.PermissionRulesetsCreate
	PermissionRulesetsUpdate             = authz.PermissionRulesetsUpdate
	PermissionRulesetsPublish            = authz.PermissionRulesetsPublish
	PermissionNeighborhoodsRead          = authz.PermissionNeighborhoodsRead
	PermissionNeighborhoodsCreate        = authz.PermissionNeighborhoodsCreate
	PermissionNeighborhoodsUpdate        = authz.PermissionNeighborhoodsUpdate
	PermissionInstitutionsRead           = authz.PermissionInstitutionsRead
	PermissionInstitutionsCreate         = authz.PermissionInstitutionsCreate
	PermissionInstitutionsUpdate         = authz.PermissionInstitutionsUpdate
	PermissionInstitutionsDeactivate     = authz.PermissionInstitutionsDeactivate
	PermissionInstitutionsReactivate     = authz.PermissionInstitutionsReactivate
	PermissionTeamsRead                  = authz.PermissionTeamsRead
	PermissionTeamsCreate                = authz.PermissionTeamsCreate
	PermissionTeamsUpdate                = authz.PermissionTeamsUpdate
	PermissionTeamsDeactivate            = authz.PermissionTeamsDeactivate
	PermissionAthletesRead               = authz.PermissionAthletesRead
	PermissionAthletesCreate             = authz.PermissionAthletesCreate
	PermissionAthletesUpdate             = authz.PermissionAthletesUpdate
	PermissionAthletesAffiliationsManage = authz.PermissionAthletesAffiliationsManage
	PermissionSeasonsRead                = authz.PermissionSeasonsRead
	PermissionSeasonsCreate              = authz.PermissionSeasonsCreate
	PermissionSeasonsUpdate              = authz.PermissionSeasonsUpdate
	PermissionChampionshipsRead          = authz.PermissionChampionshipsRead
	PermissionChampionshipsCreate        = authz.PermissionChampionshipsCreate
	PermissionChampionshipsUpdate        = authz.PermissionChampionshipsUpdate
	PermissionCompetitionsRead           = authz.PermissionCompetitionsRead
	PermissionCompetitionsCreate         = authz.PermissionCompetitionsCreate
	PermissionCompetitionsUpdate         = authz.PermissionCompetitionsUpdate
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
		{Name: PermissionUsersList, Description: "Listar cuentas"},
		{Name: PermissionUsersRead, Description: "Ver una cuenta"},
		{Name: PermissionUsersRolesUpdate, Description: "Cambiar los roles de una cuenta"},
		{Name: PermissionUsersPermissionsUpdate, Description: "Cambiar los permisos directos de una cuenta"},
		{Name: PermissionRolesList, Description: "Listar roles"},
		{Name: PermissionRolesRead, Description: "Ver un rol"},
		{Name: PermissionRolesCreate, Description: "Crear roles"},
		{Name: PermissionRolesUpdate, Description: "Renombrar o describir roles"},
		{Name: PermissionRolesDelete, Description: "Eliminar roles"},
		{Name: PermissionRolesPermissionsUpdate, Description: "Cambiar los permisos de un rol"},
		{Name: PermissionPermissionsList, Description: "Listar permisos"},
		{Name: PermissionPermissionsRead, Description: "Ver un permiso"},
		{Name: PermissionPermissionsCreate, Description: "Crear permisos"},
		{Name: PermissionPermissionsUpdate, Description: "Renombrar o describir permisos"},
		{Name: PermissionPermissionsDelete, Description: "Eliminar permisos"},
		{Name: PermissionDisciplinesRead, Description: "Ver disciplinas"},
		{Name: PermissionDisciplinesCreate, Description: "Crear disciplinas"},
		{Name: PermissionDisciplinesUpdate, Description: "Actualizar disciplinas"},
		{Name: PermissionDisciplinesDeactivate, Description: "Desactivar disciplinas"},
		{Name: PermissionModalitiesRead, Description: "Ver modalidades"},
		{Name: PermissionModalitiesCreate, Description: "Crear modalidades"},
		{Name: PermissionModalitiesUpdate, Description: "Actualizar modalidades"},
		{Name: PermissionModalitiesDeactivate, Description: "Desactivar modalidades"},
		{Name: PermissionCapabilitiesRead, Description: "Ver capacidades"},
		{Name: PermissionRulesetsRead, Description: "Ver reglamentos"},
		{Name: PermissionRulesetsCreate, Description: "Crear reglamentos"},
		{Name: PermissionRulesetsUpdate, Description: "Actualizar reglamentos"},
		{Name: PermissionRulesetsPublish, Description: "Publicar reglamentos"},
		{Name: PermissionNeighborhoodsRead, Description: "Ver barrios"},
		{Name: PermissionNeighborhoodsCreate, Description: "Crear barrios"},
		{Name: PermissionNeighborhoodsUpdate, Description: "Actualizar barrios"},
		{Name: PermissionInstitutionsRead, Description: "Ver instituciones"},
		{Name: PermissionInstitutionsCreate, Description: "Crear instituciones"},
		{Name: PermissionInstitutionsUpdate, Description: "Actualizar instituciones"},
		{Name: PermissionInstitutionsDeactivate, Description: "Desactivar instituciones"},
		{Name: PermissionInstitutionsReactivate, Description: "Reactivar instituciones"},
		{Name: PermissionTeamsRead, Description: "Ver equipos"},
		{Name: PermissionTeamsCreate, Description: "Crear equipos"},
		{Name: PermissionTeamsUpdate, Description: "Actualizar equipos"},
		{Name: PermissionTeamsDeactivate, Description: "Desactivar equipos"},
		{Name: PermissionAthletesRead, Description: "Ver deportistas"},
		{Name: PermissionAthletesCreate, Description: "Registrar deportistas"},
		{Name: PermissionAthletesUpdate, Description: "Actualizar deportistas"},
		{Name: PermissionAthletesAffiliationsManage, Description: "Cambiar la institución de un deportista"},
		{Name: PermissionSeasonsRead, Description: "Ver temporadas"},
		{Name: PermissionSeasonsCreate, Description: "Crear temporadas"},
		{Name: PermissionSeasonsUpdate, Description: "Actualizar temporadas"},
		{Name: PermissionChampionshipsRead, Description: "Ver campeonatos"},
		{Name: PermissionChampionshipsCreate, Description: "Crear campeonatos"},
		{Name: PermissionChampionshipsUpdate, Description: "Actualizar campeonatos"},
		{Name: PermissionCompetitionsRead, Description: "Ver competiciones"},
		{Name: PermissionCompetitionsCreate, Description: "Crear competiciones"},
		{Name: PermissionCompetitionsUpdate, Description: "Actualizar competiciones"},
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

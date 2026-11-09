// Package authz holds the named permissions shared by the feature slices.
// They are shared vocabulary, not a feature: routes enforce them with
// web.RequirePermission, and the auth slice seeds them.
package authz

// Permission names enforced by the API routes. They match the catalog the
// auth slice seeds.
const (
	PermissionDisciplinesRead       = "disciplines.read"
	PermissionDisciplinesCreate     = "disciplines.create"
	PermissionDisciplinesUpdate     = "disciplines.update"
	PermissionDisciplinesDeactivate = "disciplines.deactivate"
	PermissionModalitiesRead        = "modalities.read"
	PermissionModalitiesCreate      = "modalities.create"
	PermissionModalitiesUpdate      = "modalities.update"
	PermissionModalitiesDeactivate  = "modalities.deactivate"
	PermissionCapabilitiesRead      = "capabilities.read"
	PermissionRulesetsRead          = "rulesets.read"
	PermissionRulesetsCreate        = "rulesets.create"
	PermissionRulesetsUpdate        = "rulesets.update"
	PermissionRulesetsPublish       = "rulesets.publish"
)

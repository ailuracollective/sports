// Package authz holds the named permissions shared by the feature slices.
// They are shared vocabulary, not a feature: routes enforce them with
// web.RequirePermission, and the auth slice seeds them.
package authz

// Permission names enforced by the API routes. They match the catalog the
// auth slice seeds.
const (
	PermissionDisciplinesRead            = "disciplines.read"
	PermissionDisciplinesCreate          = "disciplines.create"
	PermissionDisciplinesUpdate          = "disciplines.update"
	PermissionDisciplinesDeactivate      = "disciplines.deactivate"
	PermissionModalitiesRead             = "modalities.read"
	PermissionModalitiesCreate           = "modalities.create"
	PermissionModalitiesUpdate           = "modalities.update"
	PermissionModalitiesDeactivate       = "modalities.deactivate"
	PermissionCapabilitiesRead           = "capabilities.read"
	PermissionRulesetsRead               = "rulesets.read"
	PermissionRulesetsCreate             = "rulesets.create"
	PermissionRulesetsUpdate             = "rulesets.update"
	PermissionRulesetsPublish            = "rulesets.publish"
	PermissionNeighborhoodsRead          = "neighborhoods.read"
	PermissionNeighborhoodsCreate        = "neighborhoods.create"
	PermissionNeighborhoodsUpdate        = "neighborhoods.update"
	PermissionInstitutionsRead           = "institutions.read"
	PermissionInstitutionsCreate         = "institutions.create"
	PermissionInstitutionsUpdate         = "institutions.update"
	PermissionInstitutionsDeactivate     = "institutions.deactivate"
	PermissionInstitutionsReactivate     = "institutions.reactivate"
	PermissionTeamsRead                  = "teams.read"
	PermissionTeamsCreate                = "teams.create"
	PermissionTeamsUpdate                = "teams.update"
	PermissionTeamsDeactivate            = "teams.deactivate"
	PermissionAthletesRead               = "athletes.read"
	PermissionAthletesCreate             = "athletes.create"
	PermissionAthletesUpdate             = "athletes.update"
	PermissionAthletesAffiliationsManage = "athletes.affiliations.manage"
	PermissionSeasonsRead                = "seasons.read"
	PermissionSeasonsCreate              = "seasons.create"
	PermissionSeasonsUpdate              = "seasons.update"
	PermissionChampionshipsRead          = "championships.read"
	PermissionChampionshipsCreate        = "championships.create"
	PermissionChampionshipsUpdate        = "championships.update"
	PermissionCompetitionsRead           = "competitions.read"
	PermissionCompetitionsCreate         = "competitions.create"
	PermissionCompetitionsUpdate         = "competitions.update"
)

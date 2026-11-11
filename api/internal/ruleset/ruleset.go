// Package ruleset is the versioned discipline ruleset feature slice.
package ruleset

import (
	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/web"
	"github.com/ailuracollective/sports/api/internal/ruleset/adapter"
	rulesetDomain "github.com/ailuracollective/sports/api/internal/ruleset/domain"
	"github.com/ailuracollective/sports/api/internal/ruleset/migrations"
	"github.com/ailuracollective/sports/api/internal/ruleset/usecase"
)

// Migrations returns the ruleset schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Definition returns the revision lifecycle definition for the shared state
// machine registry.
func Definition() statemachine.Definition {
	return rulesetDomain.Definition()
}

// Deps are the dependencies the ruleset routes need.
type Deps struct {
	DB              *bun.DB
	ModalityCatalog usecase.ModalityCatalog
	Catalog         capability.Catalog
	Machines        statemachine.Service
	Authenticator   web.Authenticator
	Checker         web.PermissionChecker
}

// Register mounts the ruleset routes on r, every route behind its named
// permission. The lifecycle transitions are constructors that fail at
// startup when the state machine definition was never registered, so a
// wiring mistake stops the process instead of failing per request.
func Register(r *gin.Engine, deps Deps) error {
	rulesets := adapter.NewRulesetRepository(deps.DB)
	versions := adapter.NewVersionRepository(deps.DB)

	validate, err := usecase.NewValidateVersion(versions, deps.Catalog, deps.Machines)
	if err != nil {
		return err
	}
	publish, err := usecase.NewPublishVersion(versions, deps.Catalog, deps.Machines)
	if err != nil {
		return err
	}
	returnToDraft, err := usecase.NewReturnToDraft(versions, deps.Machines)
	if err != nil {
		return err
	}
	supersede, err := usecase.NewSupersedeVersion(versions, deps.Machines)
	if err != nil {
		return err
	}

	handler := adapter.NewHandler(adapter.Dependencies{
		CreateRuleset: usecase.NewCreateRuleset(deps.ModalityCatalog, rulesets),
		GetRuleset:    usecase.NewGetRuleset(rulesets),
		ListRulesets:  usecase.NewListRulesets(rulesets),
		CreateVersion: usecase.NewCreateDraftRevision(rulesets, versions, deps.Catalog),
		GetVersion:    usecase.NewGetVersion(versions),
		ListVersions:  usecase.NewListVersions(rulesets, versions),
		UpdateDraft:   usecase.NewUpdateDraft(versions, deps.Catalog),
		Validate:      validate,
		Publish:       publish,
		ReturnToDraft: returnToDraft,
		Supersede:     supersede,
		Transitions:   usecase.NewListTransitions(versions),
		Catalog:       deps.Catalog,
	})

	admin := r.Group("/api/admin", web.RequireAuth(deps.Authenticator))
	admin.GET("/capabilities", web.RequirePermission(deps.Checker, authz.PermissionCapabilitiesRead), handler.ListCapabilities)

	admin.POST("/rulesets", web.RequirePermission(deps.Checker, authz.PermissionRulesetsCreate), handler.CreateRuleset)
	admin.GET("/rulesets", web.RequirePermission(deps.Checker, authz.PermissionRulesetsRead), handler.ListRulesets)
	admin.GET("/rulesets/:id", web.RequirePermission(deps.Checker, authz.PermissionRulesetsRead), handler.GetRuleset)
	admin.GET("/rulesets/:id/versions", web.RequirePermission(deps.Checker, authz.PermissionRulesetsRead), handler.ListVersions)
	admin.POST("/rulesets/:id/versions", web.RequirePermission(deps.Checker, authz.PermissionRulesetsUpdate), handler.CreateVersion)

	admin.GET("/ruleset-versions/:id", web.RequirePermission(deps.Checker, authz.PermissionRulesetsRead), handler.GetVersion)
	admin.PATCH("/ruleset-versions/:id", web.RequirePermission(deps.Checker, authz.PermissionRulesetsUpdate), handler.UpdateVersion)
	admin.GET("/ruleset-versions/:id/transitions", web.RequirePermission(deps.Checker, authz.PermissionRulesetsRead), handler.ListTransitions)
	admin.POST("/ruleset-versions/:id/validate", web.RequirePermission(deps.Checker, authz.PermissionRulesetsPublish), handler.Validate)
	admin.POST("/ruleset-versions/:id/publish", web.RequirePermission(deps.Checker, authz.PermissionRulesetsPublish), handler.Publish)
	admin.POST("/ruleset-versions/:id/return-to-draft", web.RequirePermission(deps.Checker, authz.PermissionRulesetsUpdate), handler.ReturnToDraft)
	admin.POST("/ruleset-versions/:id/supersede", web.RequirePermission(deps.Checker, authz.PermissionRulesetsPublish), handler.Supersede)
	return nil
}

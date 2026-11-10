// Package discipline is the sports discipline catalog feature slice.
package discipline

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/discipline/adapter"
	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
	"github.com/ailuracollective/sports/api/internal/discipline/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Migrations returns the discipline schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Deps are the dependencies the discipline routes need. The composition root
// builds the authenticator and the permission checker from the auth slice so
// no feature imports another feature's internals.
type Deps struct {
	Context       context.Context
	DB            *bun.DB
	Catalog       capability.Catalog
	Authenticator web.Authenticator
	Checker       web.PermissionChecker
}

// Register mounts the discipline catalog routes on r, every route behind
// its named permission.
func Register(r *gin.Engine, deps Deps) {
	disciplines := adapter.NewDisciplineRepository(deps.DB)
	modalities := adapter.NewModalityRepository(deps.DB)
	handler := adapter.NewHandler(adapter.Dependencies{
		Disciplines:   usecase.NewCreateDiscipline(disciplines),
		List:          usecase.NewListDisciplines(disciplines),
		Get:           usecase.NewGetDiscipline(disciplines),
		Update:        usecase.NewUpdateDiscipline(disciplines),
		Deactivate:    usecase.NewDeactivateDiscipline(disciplines),
		CreateMod:     usecase.NewCreateModality(disciplines, modalities),
		ListMod:       usecase.NewListModalities(disciplines, modalities),
		GetMod:        usecase.NewGetModality(modalities),
		UpdateMod:     usecase.NewUpdateModality(modalities),
		DeactivateMod: usecase.NewDeactivateModality(modalities),
	})

	admin := r.Group("/api/admin", web.RequireAuth(deps.Authenticator))
	admin.GET("/disciplines", web.RequirePermission(deps.Checker, authz.PermissionDisciplinesRead), handler.ListDisciplines)
	admin.POST("/disciplines", web.RequirePermission(deps.Checker, authz.PermissionDisciplinesCreate), handler.CreateDiscipline)
	admin.GET("/disciplines/:id", web.RequirePermission(deps.Checker, authz.PermissionDisciplinesRead), handler.GetDiscipline)
	admin.PATCH("/disciplines/:id", web.RequirePermission(deps.Checker, authz.PermissionDisciplinesUpdate), handler.UpdateDiscipline)
	admin.POST("/disciplines/:id/deactivate", web.RequirePermission(deps.Checker, authz.PermissionDisciplinesDeactivate), handler.DeactivateDiscipline)

	admin.GET("/disciplines/:id/modalities", web.RequirePermission(deps.Checker, authz.PermissionModalitiesRead), handler.ListModalities)
	admin.POST("/disciplines/:id/modalities", web.RequirePermission(deps.Checker, authz.PermissionModalitiesCreate), handler.CreateModality)
	admin.GET("/modalities/:id", web.RequirePermission(deps.Checker, authz.PermissionModalitiesRead), handler.GetModality)
	admin.PATCH("/modalities/:id", web.RequirePermission(deps.Checker, authz.PermissionModalitiesUpdate), handler.UpdateModality)
	admin.POST("/modalities/:id/deactivate", web.RequirePermission(deps.Checker, authz.PermissionModalitiesDeactivate), handler.DeactivateModality)
}

// BootstrapDeps is the typed dependency contract for Bootstrap. It is an alias
// for Deps so callers can name bootstrap dependencies explicitly.
type BootstrapDeps = Deps

// BootstrapOptions is an alias for BootstrapDeps.
type BootstrapOptions = Deps

// BootstrapParams is an alias for BootstrapDeps.
type BootstrapParams = Deps

// BootstrapInput is an alias for BootstrapDeps.
type BootstrapInput = Deps

// BootstrapArguments is an alias for BootstrapDeps.
type BootstrapArguments = Deps

// BootstrapConfig is an alias for BootstrapDeps.
type BootstrapConfig = Deps

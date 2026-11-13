// Package organization is the neighborhood, institution and team feature
// slice.
package organization

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/organization/adapter"
	"github.com/ailuracollective/sports/api/internal/organization/migrations"
	"github.com/ailuracollective/sports/api/internal/organization/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Migrations returns the organization schema migrations for the composition
// root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Deps are the dependencies the organization routes need. The composition root
// builds the authenticator and the permission checker from the auth slice so
// no feature imports another feature's internals.
type Deps struct {
	DB            *bun.DB
	Authenticator web.Authenticator
	Checker       web.PermissionChecker
	Media         objectstore.Store
	Library       media.Store
	MediaTTL      time.Duration
	MediaMaxBytes int64
}

// Register mounts the organization routes on r, every route behind its named
// permission.
func Register(r *gin.Engine, deps Deps) {
	neighborhoods := adapter.NewNeighborhoodRepository(deps.DB)
	institutions := adapter.NewInstitutionRepository(deps.DB)
	teams := adapter.NewTeamRepository(deps.DB)

	handler := adapter.NewHandler(adapter.Dependencies{
		CreateNeighborhood:    usecase.NewCreateNeighborhood(neighborhoods),
		ListNeighborhoods:     usecase.NewListNeighborhoods(neighborhoods),
		GetNeighborhood:       usecase.NewGetNeighborhood(neighborhoods),
		UpdateNeighborhood:    usecase.NewUpdateNeighborhood(neighborhoods),
		CreateInstitution:     usecase.NewCreateInstitution(institutions, neighborhoods),
		ListInstitutions:      usecase.NewListInstitutions(institutions),
		GetInstitution:        usecase.NewGetInstitution(institutions),
		UpdateInstitution:     usecase.NewUpdateInstitution(institutions, neighborhoods),
		DeactivateInstitution: usecase.NewDeactivateInstitution(institutions),
		ReactivateInstitution: usecase.NewReactivateInstitution(institutions),
		CreateTeam:            usecase.NewCreateTeam(institutions, teams),
		ListTeams:             usecase.NewListTeams(teams),
		ListAllTeams:          usecase.NewListAllTeams(teams),
		GetTeam:               usecase.NewGetTeam(teams),
		UpdateTeam:            usecase.NewUpdateTeam(teams),
		DeactivateTeam:        usecase.NewDeactivateTeam(teams),
		Media:                 deps.Media,
		Library:               deps.Library,
		MediaTTL:              deps.MediaTTL,
		MediaMaxBytes:         deps.MediaMaxBytes,
	})

	admin := r.Group("/api/admin", web.RequireAuth(deps.Authenticator))
	admin.GET("/neighborhoods", web.RequirePermission(deps.Checker, authz.PermissionNeighborhoodsRead), handler.ListNeighborhoods)
	admin.POST("/neighborhoods", web.RequirePermission(deps.Checker, authz.PermissionNeighborhoodsCreate), handler.CreateNeighborhood)
	admin.GET("/neighborhoods/:id", web.RequirePermission(deps.Checker, authz.PermissionNeighborhoodsRead), handler.GetNeighborhood)
	admin.PATCH("/neighborhoods/:id", web.RequirePermission(deps.Checker, authz.PermissionNeighborhoodsUpdate), handler.UpdateNeighborhood)

	admin.GET("/institutions", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsRead), handler.ListInstitutions)
	admin.POST("/institutions", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsCreate), handler.CreateInstitution)
	admin.GET("/institutions/:id", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsRead), handler.GetInstitution)
	admin.PATCH("/institutions/:id", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsUpdate), handler.UpdateInstitution)
	admin.POST("/institutions/:id/deactivate", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsDeactivate), handler.DeactivateInstitution)
	admin.POST("/institutions/:id/reactivate", web.RequirePermission(deps.Checker, authz.PermissionInstitutionsReactivate), handler.ReactivateInstitution)

	admin.GET("/institutions/:id/teams", web.RequirePermission(deps.Checker, authz.PermissionTeamsRead), handler.ListTeams)
	admin.POST("/institutions/:id/teams", web.RequirePermission(deps.Checker, authz.PermissionTeamsCreate), handler.CreateTeam)
	admin.GET("/teams", web.RequirePermission(deps.Checker, authz.PermissionTeamsRead), handler.ListAllTeams)
	admin.GET("/teams/:id", web.RequirePermission(deps.Checker, authz.PermissionTeamsRead), handler.GetTeam)
	admin.PATCH("/teams/:id", web.RequirePermission(deps.Checker, authz.PermissionTeamsUpdate), handler.UpdateTeam)
	admin.POST("/teams/:id/deactivate", web.RequirePermission(deps.Checker, authz.PermissionTeamsDeactivate), handler.DeactivateTeam)
	admin.POST("/teams/:id/crest/upload-url", web.RequirePermission(deps.Checker, authz.PermissionTeamsUpdate), handler.CreateCrestUploadURL)
	admin.POST("/teams/:id/crest/confirm", web.RequirePermission(deps.Checker, authz.PermissionTeamsUpdate), handler.ConfirmCrest)
}

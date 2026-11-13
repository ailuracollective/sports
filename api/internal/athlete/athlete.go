// Package athlete is the athlete identity and institutional affiliation
// feature slice.
package athlete

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/athlete/adapter"
	"github.com/ailuracollective/sports/api/internal/athlete/migrations"
	"github.com/ailuracollective/sports/api/internal/athlete/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Migrations returns the athlete schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Deps are the dependencies the athlete routes need.
type Deps struct {
	DB            *bun.DB
	Authenticator web.Authenticator
	Checker       web.PermissionChecker
	Media         objectstore.Store
	Library       media.Store
	MediaTTL      time.Duration
	MediaMaxBytes int64
}

// Register mounts the athlete routes on r, every route behind its named
// permission.
func Register(r *gin.Engine, deps Deps) {
	athletes := adapter.NewAthleteRepository(deps.DB)
	institutions := adapter.NewInstitutionCatalog(deps.DB)
	teams := adapter.NewTeamCatalog(deps.DB)
	affiliations := adapter.NewAffiliationRepository(deps.DB)
	roster := adapter.NewTeamRosterRepository(deps.DB)

	createAthlete := usecase.NewCreateAthlete(athletes)
	assignAffiliation := usecase.NewAssignAffiliation(athletes, institutions, affiliations)

	handler := adapter.NewHandler(adapter.Dependencies{
		CreateAthlete:     createAthlete,
		ListAthletes:      usecase.NewListAthletes(athletes),
		GetAthlete:        usecase.NewGetAthlete(athletes),
		UpdateAthlete:     usecase.NewUpdateAthlete(athletes),
		BulkAthletes:      usecase.NewBulkCreateAthletes(athletes, createAthlete, assignAffiliation, teams, roster),
		AssignAffiliation: assignAffiliation,
		ListAffiliations:  usecase.NewListAffiliations(athletes, affiliations),
		EndAffiliation:    usecase.NewEndAffiliation(affiliations),
		ListTeamAthletes:  usecase.NewListTeamAthletes(roster),
		Media:             deps.Media,
		Library:           deps.Library,
		MediaTTL:          deps.MediaTTL,
		MediaMaxBytes:     deps.MediaMaxBytes,
	})

	admin := r.Group("/api/admin", web.RequireAuth(deps.Authenticator))
	admin.GET("/athletes", web.RequirePermission(deps.Checker, authz.PermissionAthletesRead), handler.ListAthletes)
	admin.POST("/athletes", web.RequirePermission(deps.Checker, authz.PermissionAthletesCreate), handler.CreateAthlete)
	admin.POST("/athletes/batch", web.RequirePermission(deps.Checker, authz.PermissionAthletesCreate), handler.BatchCreateAthletes)
	admin.GET("/athletes/:id", web.RequirePermission(deps.Checker, authz.PermissionAthletesRead), handler.GetAthlete)
	admin.PATCH("/athletes/:id", web.RequirePermission(deps.Checker, authz.PermissionAthletesUpdate), handler.UpdateAthlete)

	admin.POST("/athletes/:id/photo/upload-url", web.RequirePermission(deps.Checker, authz.PermissionAthletesUpdate), handler.CreatePhotoUploadURL)
	admin.POST("/athletes/:id/photo/confirm", web.RequirePermission(deps.Checker, authz.PermissionAthletesUpdate), handler.ConfirmPhoto)

	admin.GET("/athletes/:id/affiliations", web.RequirePermission(deps.Checker, authz.PermissionAthletesRead), handler.ListAffiliations)
	admin.POST("/athletes/:id/affiliations", web.RequirePermission(deps.Checker, authz.PermissionAthletesAffiliationsManage), handler.AssignAffiliation)
	admin.POST("/athletes/:id/affiliations/:affiliationId/end", web.RequirePermission(deps.Checker, authz.PermissionAthletesAffiliationsManage), handler.EndAffiliation)

	admin.GET("/teams/:id/athletes", web.RequirePermission(deps.Checker, authz.PermissionTeamsRead), handler.ListTeamAthletes)
}

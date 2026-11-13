// Package competition is the season, championship and competition feature slice.
package competition

import (
	"github.com/gin-gonic/gin"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/competition/adapter"
	"github.com/ailuracollective/sports/api/internal/competition/migrations"
	"github.com/ailuracollective/sports/api/internal/competition/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/authz"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Migrations is part of the competition adapter.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Deps is part of the competition adapter.
type Deps struct {
	DB            *bun.DB
	Authenticator web.Authenticator
	Checker       web.PermissionChecker
}

// Register is part of the competition adapter.
func Register(r *gin.Engine, deps Deps) {
	seasons := adapter.NewSeasonRepository(deps.DB)
	championships := adapter.NewChampionshipRepository(deps.DB)
	competitions := adapter.NewCompetitionRepository(deps.DB)
	seasonCatalog := adapter.NewSeasonCatalog(deps.DB)
	modalityCatalog := adapter.NewModalityCatalog(deps.DB)
	rulesetCatalog := adapter.NewRulesetVersionCatalog(deps.DB)

	handler := adapter.NewHandler(adapter.Dependencies{
		CreateSeason:       usecase.NewCreateSeason(seasons),
		ListSeasons:        usecase.NewListSeasons(seasons),
		GetSeason:          usecase.NewGetSeason(seasons),
		UpdateSeason:       usecase.NewUpdateSeason(seasons),
		CreateChampionship: usecase.NewCreateChampionship(championships, seasonCatalog),
		ListChampionships:  usecase.NewListChampionships(championships),
		GetChampionship:    usecase.NewGetChampionship(championships),
		UpdateChampionship: usecase.NewUpdateChampionship(championships),
		CreateCompetition:  usecase.NewCreateCompetition(competitions, championships, modalityCatalog, rulesetCatalog),
		ListCompetitions:   usecase.NewListCompetitions(competitions),
		GetCompetition:     usecase.NewGetCompetition(competitions),
		UpdateCompetition:  usecase.NewUpdateCompetition(competitions),
	})

	admin := r.Group("/api/admin", web.RequireAuth(deps.Authenticator))
	admin.GET("/seasons", web.RequirePermission(deps.Checker, authz.PermissionSeasonsRead), handler.ListSeasons)
	admin.POST("/seasons", web.RequirePermission(deps.Checker, authz.PermissionSeasonsCreate), handler.CreateSeason)
	admin.GET("/seasons/:id", web.RequirePermission(deps.Checker, authz.PermissionSeasonsRead), handler.GetSeason)
	admin.PATCH("/seasons/:id", web.RequirePermission(deps.Checker, authz.PermissionSeasonsUpdate), handler.UpdateSeason)

	admin.GET("/seasons/:id/championships", web.RequirePermission(deps.Checker, authz.PermissionChampionshipsRead), handler.ListChampionships)
	admin.POST("/seasons/:id/championships", web.RequirePermission(deps.Checker, authz.PermissionChampionshipsCreate), handler.CreateChampionship)

	admin.GET("/championships", web.RequirePermission(deps.Checker, authz.PermissionChampionshipsRead), handler.ListAllChampionships)
	admin.GET("/championships/:id", web.RequirePermission(deps.Checker, authz.PermissionChampionshipsRead), handler.GetChampionship)
	admin.PATCH("/championships/:id", web.RequirePermission(deps.Checker, authz.PermissionChampionshipsUpdate), handler.UpdateChampionship)

	admin.GET("/championships/:id/competitions", web.RequirePermission(deps.Checker, authz.PermissionCompetitionsRead), handler.ListCompetitions)
	admin.POST("/championships/:id/competitions", web.RequirePermission(deps.Checker, authz.PermissionCompetitionsCreate), handler.CreateCompetition)

	admin.GET("/competitions/:id", web.RequirePermission(deps.Checker, authz.PermissionCompetitionsRead), handler.GetCompetition)
	admin.PATCH("/competitions/:id", web.RequirePermission(deps.Checker, authz.PermissionCompetitionsUpdate), handler.UpdateCompetition)
}

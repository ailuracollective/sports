// Package adapter implements the competition HTTP and persistence adapters.
package adapter

import (
	"net/http"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/competition/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/competition/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves season, championship and competition endpoints.
type Handler struct {
	createSeason *usecase.CreateSeason
	listSeasons  *usecase.ListSeasons
	getSeason    *usecase.GetSeason
	updateSeason *usecase.UpdateSeason

	createChampionship *usecase.CreateChampionship
	listChampionships  *usecase.ListChampionships
	getChampionship    *usecase.GetChampionship
	updateChampionship *usecase.UpdateChampionship

	createCompetition *usecase.CreateCompetition
	listCompetitions  *usecase.ListCompetitions
	getCompetition    *usecase.GetCompetition
	updateCompetition *usecase.UpdateCompetition
}

// Dependencies are the use cases behind the handlers.
type Dependencies struct {
	CreateSeason *usecase.CreateSeason
	ListSeasons  *usecase.ListSeasons
	GetSeason    *usecase.GetSeason
	UpdateSeason *usecase.UpdateSeason

	CreateChampionship *usecase.CreateChampionship
	ListChampionships  *usecase.ListChampionships
	GetChampionship    *usecase.GetChampionship
	UpdateChampionship *usecase.UpdateChampionship

	CreateCompetition *usecase.CreateCompetition
	ListCompetitions  *usecase.ListCompetitions
	GetCompetition    *usecase.GetCompetition
	UpdateCompetition *usecase.UpdateCompetition
}

// NewHandler wires handlers.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		createSeason:       deps.CreateSeason,
		listSeasons:        deps.ListSeasons,
		getSeason:          deps.GetSeason,
		updateSeason:       deps.UpdateSeason,
		createChampionship: deps.CreateChampionship,
		listChampionships:  deps.ListChampionships,
		getChampionship:    deps.GetChampionship,
		updateChampionship: deps.UpdateChampionship,
		createCompetition:  deps.CreateCompetition,
		listCompetitions:   deps.ListCompetitions,
		getCompetition:     deps.GetCompetition,
		updateCompetition:  deps.UpdateCompetition,
	}
}

// ListSeasons handles the request.
func (h *Handler) ListSeasons(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	seasons, total, err := h.listSeasons.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toSeasonResources(seasons),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateSeason handles the request.
func (h *Handler) CreateSeason(c *gin.Context) {
	var doc requests.CreateSeasonRequest
	if !web.BindJSONAPI(c, &doc) {
		return
	}
	season, err := h.createSeason.Execute(c.Request.Context(), doc.ID, doc.Name, doc.AgeReferenceDate, doc.StartDate, doc.EndDate, doc.JuvenileMaxAge)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toSeasonResource(season))
}

// GetSeason handles the request.
func (h *Handler) GetSeason(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	season, err := h.getSeason.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toSeasonResource(season))
}

// UpdateSeason handles the request.
func (h *Handler) UpdateSeason(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var doc requests.UpdateSeasonRequest
	if !web.DecodeJSONAPI(c, &doc) {
		return
	}
	if !web.CheckDocumentID(c, doc.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &doc) {
		return
	}
	season, err := h.updateSeason.Execute(c.Request.Context(), id, doc.Name, doc.AgeReferenceDate, doc.StartDate, doc.EndDate, doc.JuvenileMaxAge)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toSeasonResource(season))
}

// ListChampionships handles GET /api/admin/seasons/:id/championships.
func (h *Handler) ListChampionships(c *gin.Context) {
	seasonID := c.Param("id")
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	championships, total, err := h.listChampionships.Execute(c.Request.Context(), seasonID, list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toChampionshipResources(championships),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// ListAllChampionships handles GET /api/admin/championships. The season is an
// optional filter; without it every season is listed.
func (h *Handler) ListAllChampionships(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true, "season_id": true, "has_competitions": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	seasonID := ""
	filters := make([]query.Filter, 0, len(list.Filters))
	for _, filter := range list.Filters {
		if filter.Field == "season_id" {
			seasonID = filter.Value
			continue
		}
		filters = append(filters, filter)
	}
	championships, total, err := h.listChampionships.Execute(c.Request.Context(), seasonID, list.Page, list.Sort, filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toChampionshipResources(championships),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateChampionship handles the request.
func (h *Handler) CreateChampionship(c *gin.Context) {
	// allow season_id from URL? handler mounted under /seasons/:id/championships sets via param
	seasonID := c.Param("id")
	var doc requests.CreateChampionshipRequest
	if !web.BindJSONAPI(c, &doc) {
		return
	}
	// if season id provided via body? no. If path param empty, allow query
	if seasonID == "" {
		seasonID = c.Query("season_id")
	}
	championship, err := h.createChampionship.Execute(c.Request.Context(), doc.ID, seasonID, doc.Name)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toChampionshipResource(championship))
}

// GetChampionship handles the request.
func (h *Handler) GetChampionship(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	championship, err := h.getChampionship.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toChampionshipResource(championship))
}

// UpdateChampionship handles the request.
func (h *Handler) UpdateChampionship(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var doc requests.UpdateChampionshipRequest
	if !web.DecodeJSONAPI(c, &doc) {
		return
	}
	if !web.CheckDocumentID(c, doc.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &doc) {
		return
	}
	championship, err := h.updateChampionship.Execute(c.Request.Context(), id, doc.Name)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toChampionshipResource(championship))
}

// ListCompetitions handles the request.
func (h *Handler) ListCompetitions(c *gin.Context) {
	championshipID := c.Param("id")
	if championshipID == "" {
		championshipID = c.Query("championship_id")
	}
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort", "filter[name]"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	competitions, total, err := h.listCompetitions.Execute(c.Request.Context(), championshipID, list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toCompetitionResources(competitions),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateCompetition handles the request.
func (h *Handler) CreateCompetition(c *gin.Context) {
	championshipID := c.Param("id")
	var doc requests.CreateCompetitionRequest
	if !web.BindJSONAPI(c, &doc) {
		return
	}
	if championshipID == "" {
		championshipID = c.Query("championship_id")
	}
	competition, err := h.createCompetition.Execute(c.Request.Context(), doc.ID, championshipID, doc.ModalityID, doc.RulesetVersionID, doc.Name, doc.Policy)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toCompetitionResource(competition))
}

// GetCompetition handles the request.
func (h *Handler) GetCompetition(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	competition, err := h.getCompetition.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toCompetitionResource(competition))
}

// UpdateCompetition handles the request.
func (h *Handler) UpdateCompetition(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var doc requests.UpdateCompetitionRequest
	if !web.DecodeJSONAPI(c, &doc) {
		return
	}
	if !web.CheckDocumentID(c, doc.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &doc) {
		return
	}
	competition, err := h.updateCompetition.Execute(c.Request.Context(), id, doc.Name, doc.Policy)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toCompetitionResource(competition))
}

func pathID(c *gin.Context) (string, bool) {
	id, err := web.PathID(c)
	if err != nil {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

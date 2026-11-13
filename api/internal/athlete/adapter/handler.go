package adapter

import (
	"net/http"
	"time"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/athlete/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/athlete/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves the athlete and affiliation HTTP endpoints.
type Handler struct {
	createAthlete *usecase.CreateAthlete
	listAthletes  *usecase.ListAthletes
	getAthlete    *usecase.GetAthlete
	updateAthlete *usecase.UpdateAthlete
	bulkAthletes  *usecase.BulkCreateAthletes

	assignAffiliation *usecase.AssignAffiliation
	listAffiliations  *usecase.ListAffiliations
	endAffiliation    *usecase.EndAffiliation
	listTeamAthletes  *usecase.ListTeamAthletes

	library       media.Store
	media         objectstore.Store
	mediaTTL      time.Duration
	mediaMaxBytes int64
}

// Dependencies are the use cases behind the HTTP handlers.
type Dependencies struct {
	CreateAthlete *usecase.CreateAthlete
	ListAthletes  *usecase.ListAthletes
	GetAthlete    *usecase.GetAthlete
	UpdateAthlete *usecase.UpdateAthlete
	BulkAthletes  *usecase.BulkCreateAthletes

	AssignAffiliation *usecase.AssignAffiliation
	ListAffiliations  *usecase.ListAffiliations
	EndAffiliation    *usecase.EndAffiliation
	ListTeamAthletes  *usecase.ListTeamAthletes

	Media         objectstore.Store
	Library       media.Store
	MediaTTL      time.Duration
	MediaMaxBytes int64
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		createAthlete:     deps.CreateAthlete,
		listAthletes:      deps.ListAthletes,
		getAthlete:        deps.GetAthlete,
		updateAthlete:     deps.UpdateAthlete,
		bulkAthletes:      deps.BulkAthletes,
		assignAffiliation: deps.AssignAffiliation,
		listAffiliations:  deps.ListAffiliations,
		endAffiliation:    deps.EndAffiliation,
		listTeamAthletes:  deps.ListTeamAthletes,
		media:             deps.Media,
		library:           deps.Library,
		mediaTTL:          deps.MediaTTL,
		mediaMaxBytes:     deps.MediaMaxBytes,
	}
}

// ListAthletes handles GET /api/admin/athletes.
func (h *Handler) ListAthletes(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params: []string{"page[number]", "page[size]", "sort"},
		Sort:   map[string]bool{"name": true, "document_number": true, "birth_date": true, "created_at": true},
		Filters: map[string]bool{
			"name":            true,
			"document_number": true,
			"search":          true,
			"institution_id":  true,
			"team_id":         true,
			"affiliation":     true,
		},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	athletes, total, err := h.listAthletes.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toAthleteSummaryResources(c.Request.Context(), athletes),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateAthlete handles POST /api/admin/athletes.
func (h *Handler) CreateAthlete(c *gin.Context) {
	var document requests.CreateAthleteRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	athlete, err := h.createAthlete.Execute(c.Request.Context(), document.ID, document.FirstName, document.LastName, document.DocumentNumber, document.BirthDate, document.Foreigner)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	// An institution is optional at registration; when present the athlete is
	// affiliated in the same request so the two steps do not have to be repeated.
	if document.InstitutionID != "" {
		if _, err := h.assignAffiliation.Execute(c.Request.Context(), athlete.ID, "", document.InstitutionID, document.StartDate); err != nil {
			web.ServiceError(c, err, nil)
			return
		}
	}
	web.JSONAPI(c, http.StatusCreated, h.toAthleteResource(c.Request.Context(), athlete))
}

// BatchCreateAthletes handles POST /api/admin/athletes/batch.
func (h *Handler) BatchCreateAthletes(c *gin.Context) {
	var document requests.BatchAthleteRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	inputs := make([]usecase.BulkAthlete, 0, len(document.Athletes))
	for _, item := range document.Athletes {
		inputs = append(inputs, usecase.BulkAthlete{
			FirstName:      item.FirstName,
			LastName:       item.LastName,
			DocumentNumber: item.DocumentNumber,
			Foreigner:      item.Foreigner,
			BirthDate:      item.BirthDate,
		})
	}
	created, err := h.bulkAthletes.Execute(c.Request.Context(), document.TeamID, document.StartDate, inputs)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, h.toAthleteResources(c.Request.Context(), created))
}

// GetAthlete handles GET /api/admin/athletes/:id.
func (h *Handler) GetAthlete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	athlete, err := h.getAthlete.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toAthleteResource(c.Request.Context(), athlete))
}

// UpdateAthlete handles PATCH /api/admin/athletes/:id.
func (h *Handler) UpdateAthlete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.UpdateAthleteRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}
	athlete, err := h.updateAthlete.Execute(c.Request.Context(), id, document.FirstName, document.LastName, document.DocumentNumber, document.Foreigner, document.BirthDate)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toAthleteResource(c.Request.Context(), athlete))
}

// ListAffiliations handles GET /api/admin/athletes/:id/affiliations.
func (h *Handler) ListAffiliations(c *gin.Context) {
	athleteID, ok := pathID(c)
	if !ok {
		return
	}
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params: []string{"page[number]", "page[size]", "sort"},
		Sort:   map[string]bool{"start_date": true, "created_at": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	affiliations, total, err := h.listAffiliations.Execute(c.Request.Context(), athleteID, list.Page, list.Sort)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toAffiliationResources(affiliations),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// AssignAffiliation handles POST /api/admin/athletes/:id/affiliations.
func (h *Handler) AssignAffiliation(c *gin.Context) {
	athleteID, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.AssignAffiliationRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	affiliation, err := h.assignAffiliation.Execute(c.Request.Context(), athleteID, document.ID, document.InstitutionID, document.StartDate)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toAffiliationResource(affiliation))
}

// ListTeamAthletes handles GET /api/admin/teams/:id/athletes.
func (h *Handler) ListTeamAthletes(c *gin.Context) {
	teamID, ok := pathID(c)
	if !ok {
		return
	}
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "document_number": true, "birth_date": true, "created_at": true},
		Filters: map[string]bool{"name": true, "document_number": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	athletes, total, err := h.listTeamAthletes.Execute(c.Request.Context(), teamID, list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toAthleteResources(c.Request.Context(), athletes),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// EndAffiliation handles POST /api/admin/athletes/:id/affiliations/:affiliationId/end.
func (h *Handler) EndAffiliation(c *gin.Context) {
	athleteID, ok := pathID(c)
	if !ok {
		return
	}
	affiliationID, ok := affiliationPathID(c)
	if !ok {
		return
	}
	var document requests.EndAffiliationRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	affiliation, err := h.endAffiliation.Execute(c.Request.Context(), athleteID, affiliationID, document.EndDate)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toAffiliationResource(affiliation))
}

// pathID binds the :id parameter or writes the existing 404.
func pathID(c *gin.Context) (string, bool) {
	id, err := web.PathID(c)
	if err != nil {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

// affiliationPathID binds the :affiliationId parameter or writes the existing
// 404.
func affiliationPathID(c *gin.Context) (string, bool) {
	id := c.Param("affiliationId")
	if id == "" {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

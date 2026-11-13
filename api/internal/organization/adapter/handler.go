package adapter

import (
	"net/http"
	"time"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/organization/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/organization/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves the neighborhood, institution and team HTTP endpoints.
type Handler struct {
	createNeighborhood *usecase.CreateNeighborhood
	listNeighborhoods  *usecase.ListNeighborhoods
	getNeighborhood    *usecase.GetNeighborhood
	updateNeighborhood *usecase.UpdateNeighborhood

	createInstitution     *usecase.CreateInstitution
	listInstitutions      *usecase.ListInstitutions
	getInstitution        *usecase.GetInstitution
	updateInstitution     *usecase.UpdateInstitution
	deactivateInstitution *usecase.DeactivateInstitution
	reactivateInstitution *usecase.ReactivateInstitution

	createTeam     *usecase.CreateTeam
	listTeams      *usecase.ListTeams
	listAllTeams   *usecase.ListAllTeams
	getTeam        *usecase.GetTeam
	updateTeam     *usecase.UpdateTeam
	deactivateTeam *usecase.DeactivateTeam

	library       media.Store
	media         objectstore.Store
	mediaTTL      time.Duration
	mediaMaxBytes int64
}

// Dependencies are the use cases behind the HTTP handlers.
type Dependencies struct {
	CreateNeighborhood *usecase.CreateNeighborhood
	ListNeighborhoods  *usecase.ListNeighborhoods
	GetNeighborhood    *usecase.GetNeighborhood
	UpdateNeighborhood *usecase.UpdateNeighborhood

	CreateInstitution     *usecase.CreateInstitution
	ListInstitutions      *usecase.ListInstitutions
	GetInstitution        *usecase.GetInstitution
	UpdateInstitution     *usecase.UpdateInstitution
	DeactivateInstitution *usecase.DeactivateInstitution
	ReactivateInstitution *usecase.ReactivateInstitution

	CreateTeam     *usecase.CreateTeam
	ListTeams      *usecase.ListTeams
	ListAllTeams   *usecase.ListAllTeams
	GetTeam        *usecase.GetTeam
	UpdateTeam     *usecase.UpdateTeam
	DeactivateTeam *usecase.DeactivateTeam

	Media         objectstore.Store
	Library       media.Store
	MediaTTL      time.Duration
	MediaMaxBytes int64
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		createNeighborhood:    deps.CreateNeighborhood,
		listNeighborhoods:     deps.ListNeighborhoods,
		getNeighborhood:       deps.GetNeighborhood,
		updateNeighborhood:    deps.UpdateNeighborhood,
		createInstitution:     deps.CreateInstitution,
		listInstitutions:      deps.ListInstitutions,
		getInstitution:        deps.GetInstitution,
		updateInstitution:     deps.UpdateInstitution,
		deactivateInstitution: deps.DeactivateInstitution,
		reactivateInstitution: deps.ReactivateInstitution,
		createTeam:            deps.CreateTeam,
		listTeams:             deps.ListTeams,
		listAllTeams:          deps.ListAllTeams,
		getTeam:               deps.GetTeam,
		updateTeam:            deps.UpdateTeam,
		deactivateTeam:        deps.DeactivateTeam,
		media:                 deps.Media,
		library:               deps.Library,
		mediaTTL:              deps.MediaTTL,
		mediaMaxBytes:         deps.MediaMaxBytes,
	}
}

// ListNeighborhoods handles GET /api/admin/neighborhoods.
func (h *Handler) ListNeighborhoods(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	neighborhoods, total, err := h.listNeighborhoods.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toNeighborhoodResources(neighborhoods),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateNeighborhood handles POST /api/admin/neighborhoods.
func (h *Handler) CreateNeighborhood(c *gin.Context) {
	var document requests.CreateNeighborhoodRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	neighborhood, err := h.createNeighborhood.Execute(c.Request.Context(), document.ID, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toNeighborhoodResource(neighborhood))
}

// GetNeighborhood handles GET /api/admin/neighborhoods/:id.
func (h *Handler) GetNeighborhood(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	neighborhood, err := h.getNeighborhood.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toNeighborhoodResource(neighborhood))
}

// UpdateNeighborhood handles PATCH /api/admin/neighborhoods/:id.
func (h *Handler) UpdateNeighborhood(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.UpdateNeighborhoodRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}
	neighborhood, err := h.updateNeighborhood.Execute(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toNeighborhoodResource(neighborhood))
}

// ListInstitutions handles GET /api/admin/institutions.
func (h *Handler) ListInstitutions(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	institutions, total, err := h.listInstitutions.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toInstitutionResources(institutions),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateInstitution handles POST /api/admin/institutions.
func (h *Handler) CreateInstitution(c *gin.Context) {
	var document requests.CreateInstitutionRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	institution, err := h.createInstitution.Execute(c.Request.Context(), document.ID, document.Name, document.Description, document.NeighborhoodID)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toInstitutionResource(institution))
}

// GetInstitution handles GET /api/admin/institutions/:id.
func (h *Handler) GetInstitution(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	institution, err := h.getInstitution.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toInstitutionResource(institution))
}

// UpdateInstitution handles PATCH /api/admin/institutions/:id.
func (h *Handler) UpdateInstitution(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.UpdateInstitutionRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}
	institution, err := h.updateInstitution.Execute(c.Request.Context(), id, document.Name, document.Description, document.NeighborhoodID)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toInstitutionResource(institution))
}

// DeactivateInstitution handles POST /api/admin/institutions/:id/deactivate.
func (h *Handler) DeactivateInstitution(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	institution, err := h.deactivateInstitution.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toInstitutionResource(institution))
}

// ReactivateInstitution handles POST /api/admin/institutions/:id/reactivate.
func (h *Handler) ReactivateInstitution(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	institution, err := h.reactivateInstitution.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toInstitutionResource(institution))
}

// ListTeams handles GET /api/admin/institutions/:id/teams.
func (h *Handler) ListTeams(c *gin.Context) {
	institutionID, ok := pathID(c)
	if !ok {
		return
	}
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true},
		Filters: map[string]bool{"name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	teams, total, err := h.listTeams.Execute(c.Request.Context(), institutionID, list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toTeamResources(c.Request.Context(), teams),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// ListAllTeams handles GET /api/admin/teams. It lists teams across every
// institution, with the owning institution's name and roster size.
func (h *Handler) ListAllTeams(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"name": true, "created_at": true, "roster": true},
		Filters: map[string]bool{"name": true, "institution_id": true, "active": true, "has_roster": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	teams, total, err := h.listAllTeams.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toTeamSummaryResources(c.Request.Context(), teams),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateTeam handles POST /api/admin/institutions/:id/teams.
func (h *Handler) CreateTeam(c *gin.Context) {
	institutionID, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.CreateTeamRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	team, err := h.createTeam.Execute(c.Request.Context(), institutionID, document.ID, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, h.toTeamResource(c.Request.Context(), team))
}

// GetTeam handles GET /api/admin/teams/:id.
func (h *Handler) GetTeam(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	team, err := h.getTeam.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toTeamResource(c.Request.Context(), team))
}

// UpdateTeam handles PATCH /api/admin/teams/:id.
func (h *Handler) UpdateTeam(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var document requests.UpdateTeamRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}
	team, err := h.updateTeam.Execute(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toTeamResource(c.Request.Context(), team))
}

// DeactivateTeam handles POST /api/admin/teams/:id/deactivate.
func (h *Handler) DeactivateTeam(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	team, err := h.deactivateTeam.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, h.toTeamResource(c.Request.Context(), team))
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

package adapter

import (
	"net/http"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/discipline/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/discipline/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves the discipline catalog HTTP endpoints.
type Handler struct {
	disciplines   *usecase.CreateDiscipline
	list          *usecase.ListDisciplines
	get           *usecase.GetDiscipline
	update        *usecase.UpdateDiscipline
	deactivate    *usecase.DeactivateDiscipline
	createMod     *usecase.CreateModality
	listMod       *usecase.ListModalities
	getMod        *usecase.GetModality
	updateMod     *usecase.UpdateModality
	deactivateMod *usecase.DeactivateModality
}

// Dependencies are the use cases behind the HTTP handlers.
type Dependencies struct {
	Disciplines   *usecase.CreateDiscipline
	List          *usecase.ListDisciplines
	Get           *usecase.GetDiscipline
	Update        *usecase.UpdateDiscipline
	Deactivate    *usecase.DeactivateDiscipline
	CreateMod     *usecase.CreateModality
	ListMod       *usecase.ListModalities
	GetMod        *usecase.GetModality
	UpdateMod     *usecase.UpdateModality
	DeactivateMod *usecase.DeactivateModality
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		disciplines:   deps.Disciplines,
		list:          deps.List,
		get:           deps.Get,
		update:        deps.Update,
		deactivate:    deps.Deactivate,
		createMod:     deps.CreateMod,
		listMod:       deps.ListMod,
		getMod:        deps.GetMod,
		updateMod:     deps.UpdateMod,
		deactivateMod: deps.DeactivateMod,
	}
}

// ListDisciplines handles GET /api/admin/disciplines.
func (h *Handler) ListDisciplines(c *gin.Context) {
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"code": true, "name": true, "created_at": true},
		Filters: map[string]bool{"code": true, "name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	disciplines, total, err := h.list.Execute(c.Request.Context(), list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toDisciplineResources(disciplines),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// GetDiscipline handles GET /api/admin/disciplines/:id.
func (h *Handler) GetDiscipline(c *gin.Context) {
	id, ok := disciplineID(c)
	if !ok {
		return
	}
	discipline, err := h.get.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toDisciplineResource(discipline))
}

// CreateDiscipline handles POST /api/admin/disciplines.
func (h *Handler) CreateDiscipline(c *gin.Context) {
	var document requests.CreateDisciplineRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}

	discipline, err := h.disciplines.Execute(c.Request.Context(), document.ID, document.Code, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toDisciplineResource(discipline))
}

// UpdateDiscipline handles PATCH /api/admin/disciplines/:id.
func (h *Handler) UpdateDiscipline(c *gin.Context) {
	id, ok := disciplineID(c)
	if !ok {
		return
	}

	var document requests.UpdateDisciplineRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}

	discipline, err := h.update.Execute(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toDisciplineResource(discipline))
}

// DeactivateDiscipline handles POST /api/admin/disciplines/:id/deactivate.
func (h *Handler) DeactivateDiscipline(c *gin.Context) {
	id, ok := disciplineID(c)
	if !ok {
		return
	}
	discipline, err := h.deactivate.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toDisciplineResource(discipline))
}

// ListModalities handles GET /api/admin/disciplines/:id/modalities.
func (h *Handler) ListModalities(c *gin.Context) {
	id, ok := disciplineID(c)
	if !ok {
		return
	}
	list, err := web.ParseList(c.Request.URL.Query(), web.ListConfig{
		Params:  []string{"page[number]", "page[size]", "sort"},
		Sort:    map[string]bool{"code": true, "name": true, "created_at": true},
		Filters: map[string]bool{"code": true, "name": true},
	})
	if err != nil {
		web.WriteQueryError(c, err)
		return
	}
	modalities, total, err := h.listMod.Execute(c.Request.Context(), id, list.Page, list.Sort, list.Filters)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toModalityResources(modalities),
		jsonapi.MarshalLinks(web.PageLinks(c, total, list.Page)),
		jsonapi.MarshalMeta(web.PageMeta(total)))
}

// CreateModality handles POST /api/admin/disciplines/:id/modalities.
func (h *Handler) CreateModality(c *gin.Context) {
	id, ok := disciplineID(c)
	if !ok {
		return
	}

	var document requests.CreateModalityRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}

	modality, err := h.createMod.Execute(c.Request.Context(), id, document.ID, document.Code, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toModalityResource(modality))
}

// GetModality handles GET /api/admin/modalities/:id.
func (h *Handler) GetModality(c *gin.Context) {
	id, ok := modalityID(c)
	if !ok {
		return
	}
	modality, err := h.getMod.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toModalityResource(modality))
}

// UpdateModality handles PATCH /api/admin/modalities/:id.
func (h *Handler) UpdateModality(c *gin.Context) {
	id, ok := modalityID(c)
	if !ok {
		return
	}

	var document requests.UpdateModalityRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}

	modality, err := h.updateMod.Execute(c.Request.Context(), id, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toModalityResource(modality))
}

// DeactivateModality handles POST /api/admin/modalities/:id/deactivate.
func (h *Handler) DeactivateModality(c *gin.Context) {
	id, ok := modalityID(c)
	if !ok {
		return
	}
	modality, err := h.deactivateMod.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toModalityResource(modality))
}

// disciplineID binds the discipline :id parameter or writes the existing 404,
// the same mapping the admin routes use.
func disciplineID(c *gin.Context) (string, bool) {
	id, err := web.PathID(c)
	if err != nil {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

// modalityID binds the modality :id parameter or writes the existing 404.
func modalityID(c *gin.Context) (string, bool) {
	return disciplineID(c)
}

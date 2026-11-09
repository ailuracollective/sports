package adapter

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/web"
	"github.com/ailuracollective/sports/api/internal/ruleset/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/ruleset/usecase"
)

// Handler serves the ruleset and capability discovery HTTP endpoints.
type Handler struct {
	createRuleset *usecase.CreateRuleset
	getRuleset    *usecase.GetRuleset
	createVersion *usecase.CreateDraftRevision
	getVersion    *usecase.GetVersion
	listVersions  *usecase.ListVersions
	updateDraft   *usecase.UpdateDraft
	validate      *usecase.ValidateVersion
	publish       *usecase.PublishVersion
	returnToDraft *usecase.ReturnToDraft
	supersede     *usecase.SupersedeVersion
	transitions   *usecase.ListTransitions
	catalog       capability.Catalog
}

// Dependencies are the use cases and the capability catalog behind the
// HTTP handlers.
type Dependencies struct {
	CreateRuleset *usecase.CreateRuleset
	GetRuleset    *usecase.GetRuleset
	CreateVersion *usecase.CreateDraftRevision
	GetVersion    *usecase.GetVersion
	ListVersions  *usecase.ListVersions
	UpdateDraft   *usecase.UpdateDraft
	Validate      *usecase.ValidateVersion
	Publish       *usecase.PublishVersion
	ReturnToDraft *usecase.ReturnToDraft
	Supersede     *usecase.SupersedeVersion
	Transitions   *usecase.ListTransitions
	Catalog       capability.Catalog
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		createRuleset: deps.CreateRuleset,
		getRuleset:    deps.GetRuleset,
		createVersion: deps.CreateVersion,
		getVersion:    deps.GetVersion,
		listVersions:  deps.ListVersions,
		updateDraft:   deps.UpdateDraft,
		validate:      deps.Validate,
		publish:       deps.Publish,
		returnToDraft: deps.ReturnToDraft,
		supersede:     deps.Supersede,
		transitions:   deps.Transitions,
		catalog:       deps.Catalog,
	}
}

// ListCapabilities handles GET /api/admin/capabilities. It lists the frozen
// code-owned definitions an administrator may reference.
func (h *Handler) ListCapabilities(c *gin.Context) {
	web.JSONAPI(c, http.StatusOK, toCapabilityResources(h.catalog.Definitions()))
}

// CreateRuleset handles POST /api/admin/rulesets.
func (h *Handler) CreateRuleset(c *gin.Context) {
	var document requests.CreateRulesetRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}

	ruleset, err := h.createRuleset.Execute(c.Request.Context(), document.ID, document.ModalityID(), document.Code, document.Name, document.Description)
	if err != nil {
		web.ServiceError(c, err, map[string]bool{"modality": true})
		return
	}
	web.JSONAPI(c, http.StatusCreated, toRulesetResource(ruleset))
}

// GetRuleset handles GET /api/admin/rulesets/:id.
func (h *Handler) GetRuleset(c *gin.Context) {
	id, ok := rulesetID(c)
	if !ok {
		return
	}
	ruleset, err := h.getRuleset.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toRulesetResource(ruleset))
}

// ListVersions handles GET /api/admin/rulesets/:id/versions.
func (h *Handler) ListVersions(c *gin.Context) {
	id, ok := rulesetID(c)
	if !ok {
		return
	}
	versions, err := h.listVersions.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResources(versions))
}

// CreateVersion handles POST /api/admin/rulesets/:id/versions. The actor is
// the authenticated account; the client never names it.
func (h *Handler) CreateVersion(c *gin.Context) {
	id, ok := rulesetID(c)
	if !ok {
		return
	}

	var document requests.CreateVersionRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}

	version, err := h.createVersion.Execute(c.Request.Context(), document.ID, id, requests.ToValues(document.Capabilities), actor(c))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toVersionResource(version))
}

// GetVersion handles GET /api/admin/ruleset-versions/:id.
func (h *Handler) GetVersion(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	version, err := h.getVersion.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// UpdateVersion handles PATCH /api/admin/ruleset-versions/:id. The document
// must carry the optimistic-concurrency counter it last read.
func (h *Handler) UpdateVersion(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}

	var document requests.UpdateVersionRequest
	if !web.DecodeJSONAPI(c, &document) {
		return
	}
	if !web.CheckDocumentID(c, document.ID, id) {
		return
	}
	if !web.ValidateJSONAPI(c, &document) {
		return
	}

	version, err := h.updateDraft.Execute(c.Request.Context(), id, document.Version, requests.ToValues(document.Capabilities))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// Validate handles POST /api/admin/ruleset-versions/:id/validate.
func (h *Handler) Validate(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	version, err := h.validate.Execute(c.Request.Context(), id, actor(c))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// Publish handles POST /api/admin/ruleset-versions/:id/publish.
func (h *Handler) Publish(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	version, err := h.publish.Execute(c.Request.Context(), id, actor(c))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// ReturnToDraft handles POST /api/admin/ruleset-versions/:id/return-to-draft.
func (h *Handler) ReturnToDraft(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	version, err := h.returnToDraft.Execute(c.Request.Context(), id, actor(c))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// Supersede handles POST /api/admin/ruleset-versions/:id/supersede.
func (h *Handler) Supersede(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	version, err := h.supersede.Execute(c.Request.Context(), id, actor(c))
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toVersionResource(version))
}

// ListTransitions handles GET /api/admin/ruleset-versions/:id/transitions.
func (h *Handler) ListTransitions(c *gin.Context) {
	id, ok := versionID(c)
	if !ok {
		return
	}
	records, err := h.transitions.Execute(c.Request.Context(), id)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toTransitionResources(records))
}

// actor returns the authenticated account id; RequireAuth guarantees its
// presence, so an empty value can only mean a wiring mistake.
func actor(c *gin.Context) string {
	subject, _ := web.SubjectFrom(c)
	return subject.ID
}

// rulesetID binds the ruleset :id parameter as a UUID or writes the
// existing 404.
func rulesetID(c *gin.Context) (string, bool) {
	id, err := web.PathID(c)
	if err != nil {
		web.Error(c, http.StatusNotFound, "Resource not found.", "not_found")
		return "", false
	}
	return id, true
}

// versionID binds the revision :id parameter as a UUID or writes the
// existing 404.
func versionID(c *gin.Context) (string, bool) {
	return rulesetID(c)
}

package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/organization/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

type mediaUploadResource struct {
	ID        string            `jsonapi:"primary,media-uploads"`
	URL       string            `jsonapi:"attribute" json:"url"`
	Method    string            `jsonapi:"attribute" json:"method"`
	Headers   map[string]string `jsonapi:"attribute" json:"headers"`
	ExpiresAt string            `jsonapi:"attribute" json:"expires_at"`
}

func teamCrestKey(id string) string {
	return fmt.Sprintf("teams/%s/crest", id)
}

func (h *Handler) toTeamResource(ctx context.Context, team domain.Team) *teamResource {
	resource := toTeamResource(team)
	h.attachCrestURL(ctx, team.ID, team.CrestUpdatedAt, &resource.CrestURL)
	return resource
}

func (h *Handler) toTeamResources(ctx context.Context, teams []domain.Team) []*teamResource {
	resources := make([]*teamResource, 0, len(teams))
	for _, team := range teams {
		resources = append(resources, h.toTeamResource(ctx, team))
	}
	return resources
}

func (h *Handler) toTeamSummaryResources(ctx context.Context, teams []domain.TeamSummary) []*teamSummaryResource {
	resources := make([]*teamSummaryResource, 0, len(teams))
	for _, team := range teams {
		resource := toTeamSummaryResource(team)
		h.attachCrestURL(ctx, team.ID, team.CrestUpdatedAt, &resource.CrestURL)
		resources = append(resources, resource)
	}
	return resources
}

func (h *Handler) attachCrestURL(ctx context.Context, id string, updatedAt *time.Time, target *string) {
	if h.media == nil || updatedAt == nil {
		return
	}
	signed, err := h.media.SignedDownloadURL(ctx, teamCrestKey(id), fmt.Sprintf("%d", updatedAt.Unix()), h.mediaTTL)
	if err != nil {
		log.Warn().Err(err).Str("team_id", id).Msg("api: could not sign team crest URL")
		return
	}
	*target = signed.URL
}

// CreateCrestUploadURL signs a direct PUT for the team crest.
func (h *Handler) CreateCrestUploadURL(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.media == nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is not configured.", "media_unavailable")
		return
	}
	if _, err := h.getTeam.Execute(c.Request.Context(), id); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	var document requests.MediaUploadRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	if err := objectstore.ValidateImage(document.ContentType, document.Size, h.mediaMaxBytes); err != nil {
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "crest", Detail: err.Error()}), nil)
		return
	}
	signed, err := h.media.SignedUploadURL(c.Request.Context(), teamCrestKey(id), document.ContentType, h.mediaTTL)
	if err != nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is unavailable.", "media_unavailable")
		return
	}
	web.JSONAPI(c, http.StatusOK, mediaUploadResource{
		ID:        id,
		URL:       signed.URL,
		Method:    signed.Method,
		Headers:   signed.Headers,
		ExpiresAt: signed.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// ConfirmCrest checks the uploaded object and records its version.
func (h *Handler) ConfirmCrest(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.media == nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is not configured.", "media_unavailable")
		return
	}
	object, err := h.media.Stat(c.Request.Context(), teamCrestKey(id))
	if errors.Is(err, objectstore.ErrNotFound) {
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "crest", Detail: "uploaded object was not found"}), nil)
		return
	}
	if err != nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is unavailable.", "media_unavailable")
		return
	}
	if err := objectstore.ValidateImage(object.ContentType, object.Size, h.mediaMaxBytes); err != nil {
		_ = h.media.Delete(c.Request.Context(), teamCrestKey(id))
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "crest", Detail: err.Error()}), nil)
		return
	}
	if _, err := h.setCrest.Execute(c.Request.Context(), id); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	c.Status(http.StatusNoContent)
}

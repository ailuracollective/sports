package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/athlete/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/athlete/domain"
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

func athletePhotoKey(id string) string {
	return fmt.Sprintf("athletes/%s/photo", id)
}

func (h *Handler) toAthleteResource(ctx context.Context, athlete domain.Athlete) *athleteResource {
	resource := toAthleteResource(athlete)
	h.attachPhotoURL(ctx, athlete.ID, athlete.PhotoUpdatedAt, &resource.PhotoURL)
	return resource
}

func (h *Handler) toAthleteResources(ctx context.Context, athletes []domain.Athlete) []*athleteResource {
	resources := make([]*athleteResource, 0, len(athletes))
	for _, athlete := range athletes {
		resources = append(resources, h.toAthleteResource(ctx, athlete))
	}
	return resources
}

func (h *Handler) toAthleteSummaryResources(ctx context.Context, athletes []domain.AthleteSummary) []*athleteSummaryResource {
	resources := make([]*athleteSummaryResource, 0, len(athletes))
	for _, athlete := range athletes {
		resource := toAthleteSummaryResource(athlete)
		h.attachPhotoURL(ctx, athlete.ID, athlete.PhotoUpdatedAt, &resource.PhotoURL)
		resources = append(resources, resource)
	}
	return resources
}

func (h *Handler) attachPhotoURL(ctx context.Context, id string, updatedAt *time.Time, target *string) {
	if h.media == nil || updatedAt == nil {
		return
	}
	signed, err := h.media.SignedDownloadURL(ctx, athletePhotoKey(id), fmt.Sprintf("%d", updatedAt.Unix()), h.mediaTTL)
	if err != nil {
		log.Warn().Err(err).Str("athlete_id", id).Msg("api: could not sign athlete photo URL")
		return
	}
	*target = signed.URL
}

// CreatePhotoUploadURL signs a direct PUT for the athlete photo. The API never
// receives the image bytes.
func (h *Handler) CreatePhotoUploadURL(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.media == nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is not configured.", "media_unavailable")
		return
	}
	if _, err := h.getAthlete.Execute(c.Request.Context(), id); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	var document requests.MediaUploadRequest
	if !web.BindJSONAPI(c, &document) {
		return
	}
	if err := objectstore.ValidateImage(document.ContentType, document.Size, h.mediaMaxBytes); err != nil {
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: err.Error()}), nil)
		return
	}
	signed, err := h.media.SignedUploadURL(c.Request.Context(), athletePhotoKey(id), document.ContentType, h.mediaTTL)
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

// ConfirmPhoto checks the uploaded object and records its version.
func (h *Handler) ConfirmPhoto(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.media == nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is not configured.", "media_unavailable")
		return
	}
	object, err := h.media.Stat(c.Request.Context(), athletePhotoKey(id))
	if errors.Is(err, objectstore.ErrNotFound) {
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: "uploaded object was not found"}), nil)
		return
	}
	if err != nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is unavailable.", "media_unavailable")
		return
	}
	if err := objectstore.ValidateImage(object.ContentType, object.Size, h.mediaMaxBytes); err != nil {
		_ = h.media.Delete(c.Request.Context(), athletePhotoKey(id))
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: err.Error()}), nil)
		return
	}
	if _, err := h.setPhoto.Execute(c.Request.Context(), id); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	c.Status(http.StatusNoContent)
}

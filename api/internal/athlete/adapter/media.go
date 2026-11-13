package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/athlete/adapter/requests"
	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/imageinfo"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

const (
	// imageHeaderBytes bounds the header read used to confirm an upload.
	imageHeaderBytes = 64 << 10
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
	var items []media.Media
	if h.library != nil {
		loaded, err := h.library.ByOwner(ctx, media.OwnerAthlete, athlete.ID)
		if err != nil {
			log.Warn().Err(err).Str("athlete_id", athlete.ID).Msg("api: could not load athlete media")
		} else {
			items = loaded
		}
	}
	return h.toAthleteResourceWithMedia(ctx, athlete, items)
}

func (h *Handler) toAthleteResourceWithMedia(ctx context.Context, athlete domain.Athlete, items []media.Media) *athleteResource {
	resource := toAthleteResource(athlete)
	resource.Media = h.mediaResources(ctx, items)
	return resource
}

func (h *Handler) toAthleteResources(ctx context.Context, athletes []domain.Athlete) []*athleteResource {
	grouped := h.mediaByOwners(ctx, media.OwnerAthlete, athleteIDs(athletes))
	resources := make([]*athleteResource, 0, len(athletes))
	for _, athlete := range athletes {
		resources = append(resources, h.toAthleteResourceWithMedia(ctx, athlete, grouped[athlete.ID]))
	}
	return resources
}

func (h *Handler) toAthleteSummaryResources(ctx context.Context, athletes []domain.AthleteSummary) []*athleteSummaryResource {
	grouped := h.mediaByOwners(ctx, media.OwnerAthlete, athleteSummaryIDs(athletes))
	resources := make([]*athleteSummaryResource, 0, len(athletes))
	for _, athlete := range athletes {
		resource := toAthleteSummaryResource(athlete)
		resource.Media = h.mediaResources(ctx, grouped[athlete.ID])
		resources = append(resources, resource)
	}
	return resources
}

func athleteIDs(athletes []domain.Athlete) []string {
	ids := make([]string, 0, len(athletes))
	for _, athlete := range athletes {
		ids = append(ids, athlete.ID)
	}
	return ids
}

func athleteSummaryIDs(athletes []domain.AthleteSummary) []string {
	ids := make([]string, 0, len(athletes))
	for _, athlete := range athletes {
		ids = append(ids, athlete.ID)
	}
	return ids
}

func (h *Handler) mediaByOwners(ctx context.Context, ownerType media.OwnerType, ownerIDs []string) map[string][]media.Media {
	if h.library == nil || len(ownerIDs) == 0 {
		return nil
	}
	grouped, err := h.library.ByOwners(ctx, ownerType, ownerIDs)
	if err != nil {
		log.Warn().Err(err).Str("owner_type", string(ownerType)).Msg("api: could not load media")
		return nil
	}
	return grouped
}

func (h *Handler) mediaResources(ctx context.Context, items []media.Media) []media.Resource {
	return media.Resources(items, func(item media.Media) (string, error) {
		if h.media == nil {
			return "", nil
		}
		signed, err := h.media.SignedDownloadURL(ctx, item.Path,
			strconv.FormatInt(item.UpdatedAt.UnixNano(), 10), h.mediaTTL)
		if err != nil {
			log.Warn().Err(err).Str("media_id", item.ID).Msg("api: could not sign media URL")
			return "", err
		}
		return signed.URL, nil
	})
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

// ConfirmPhoto checks the uploaded image header and records its media row.
func (h *Handler) ConfirmPhoto(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if h.media == nil || h.library == nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is not configured.", "media_unavailable")
		return
	}
	ctx := c.Request.Context()
	key := athletePhotoKey(id)
	object, err := h.media.Stat(ctx, key)
	if errors.Is(err, objectstore.ErrNotFound) {
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: "uploaded object was not found"}), nil)
		return
	}
	if err != nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is unavailable.", "media_unavailable")
		return
	}
	header, err := h.media.ReadRange(ctx, key, 0, imageHeaderBytes)
	if err != nil {
		web.Error(c, http.StatusServiceUnavailable, "Media storage is unavailable.", "media_unavailable")
		return
	}
	info, err := imageinfo.Decode(header)
	if err != nil {
		_ = h.media.Delete(ctx, key)
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: "must be a JPEG, PNG or WebP image"}), nil)
		return
	}
	if err := media.ImageShape(media.CollectionPhoto, info.Width, info.Height); err != nil {
		_ = h.media.Delete(ctx, key)
		web.ServiceError(c, apperr.Validation(apperr.FieldError{
			Field:  "photo",
			Detail: "must be a 3:4 portrait between 128 and 2048 pixels",
		}), nil)
		return
	}
	if err := objectstore.ValidateImage(info.MIME, object.Size, h.mediaMaxBytes); err != nil {
		_ = h.media.Delete(ctx, key)
		web.ServiceError(c, apperr.Validation(apperr.FieldError{Field: "photo", Detail: err.Error()}), nil)
		return
	}
	if _, err := h.library.Put(ctx, media.Media{
		OwnerType:  media.OwnerAthlete,
		OwnerID:    id,
		Collection: media.CollectionPhoto,
		Disk:       media.DiskGCS,
		Path:       key,
		FileName:   "photo." + info.Extension(),
		MIMEType:   info.MIME,
		Size:       object.Size,
		Width:      info.Width,
		Height:     info.Height,
	}); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	c.Status(http.StatusNoContent)
}

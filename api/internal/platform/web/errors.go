package web

import (
	"errors"
	"net/http"

	"github.com/DataDog/jsonapi"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// ValidationError writes a 422 for every invalid field using JSON:API source
// pointers. Fields listed in relationships point at a relationship; "id"
// points at the resource id and everything else at an attribute.
func ValidationError(c *gin.Context, invalid *apperr.ValidationError, relationships map[string]bool) {
	status := http.StatusUnprocessableEntity
	errs := make([]jsonapi.Error, 0, len(invalid.Fields))
	for _, field := range invalid.Fields {
		pointer := "/data/attributes/" + field.Field
		switch {
		case field.Field == "id":
			pointer = "/data/id"
		case relationships[field.Field]:
			pointer = "/data/relationships/" + field.Field
		}
		errs = append(errs, jsonapi.Error{
			Status: &status,
			Code:   "invalid_attribute",
			Title:  http.StatusText(status),
			Detail: field.Detail,
			Source: &jsonapi.ErrorSource{Pointer: pointer},
		})
	}
	JSONAPI(c, status, errs)
}

// FieldError writes a 422 for one field.
func FieldError(c *gin.Context, field, detail string, relationships map[string]bool) {
	ValidationError(c, &apperr.ValidationError{
		Fields: []apperr.FieldError{{Field: field, Detail: detail}},
	}, relationships)
}

// ServiceError writes the JSON:API error for a use case error and logs
// unexpected failures.
func ServiceError(c *gin.Context, err error, relationships map[string]bool) {
	var invalid *apperr.ValidationError
	switch {
	case errors.As(err, &invalid):
		ValidationError(c, invalid, relationships)
	case errors.Is(err, apperr.ErrNotFound):
		Error(c, http.StatusNotFound, "Resource not found.", "not_found")
	case errors.Is(err, apperr.ErrConflict):
		Error(c, http.StatusConflict, "Resource already exists.", "conflict")
	default:
		log.Error().Err(err).Msg("api: unhandled service error")
		Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
	}
}

package web

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// RequestValidationError writes the JSON:API errors for validator failures.
// Attribute errors use their public JSON names and source pointers; a rule that
// declares an ErrorSpec owns the whole response instead.
func RequestValidationError(c *gin.Context, err error, relationships map[string]bool) {
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		log.Error().Err(err).Msg("api: validation configuration failed")
		Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
		return
	}

	for _, fieldErr := range invalid {
		if spec := errorSpecFor(fieldErr); spec != nil {
			ErrorWithPointer(c, spec.Status, spec.Pointer, spec.Detail, spec.Code)
			return
		}
	}

	fields := make([]apperr.FieldError, 0, len(invalid))
	for _, fieldErr := range invalid {
		field := fieldErr.Field()
		if field == "" {
			field = fieldErr.StructField()
		}
		fields = append(fields, apperr.FieldError{Field: field, Detail: messageFor(fieldErr)})
	}
	ValidationError(c, &apperr.ValidationError{Fields: fields}, relationships)
}

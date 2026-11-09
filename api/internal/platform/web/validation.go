package web

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// RequestNormalizer canonicalizes a decoded request before validation. The
// handler-facing request types implement it so validation tags see the same
// trimmed and lowercased values the application stores.
type RequestNormalizer interface {
	NormalizeRequest()
}

var (
	validatorOnce sync.Once
	validatorErr  error
)

// ConfigureValidator installs the registered rules on Gin's shared validator.
// It is idempotent and must run before requests are served; web.New calls it and
// the bind helpers call it for routers assembled directly in tests. Rules must
// be registered before this point.
func ConfigureValidator() error {
	validatorOnce.Do(func() {
		validationRules.markConfigured()

		if binding.Validator == nil {
			validatorErr = errors.New("gin binding validator is not configured")
			return
		}
		shared, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			validatorErr = fmt.Errorf("gin binding validator engine is %T, want *validator.Validate", binding.Validator.Engine())
			return
		}

		// Errors use the public JSON name, not the Go field name.
		shared.RegisterTagNameFunc(func(field reflect.StructField) string {
			name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				return field.Name
			}
			return name
		})

		for _, rule := range validationRules.snapshot() {
			if err := shared.RegisterValidation(rule.Tag, rule.Validate); err != nil {
				validatorErr = fmt.Errorf("register %q validator: %w", rule.Tag, err)
				return
			}
		}
	})
	return validatorErr
}

// BindJSONAPI decodes a JSON:API document into v and validates it. It writes
// the appropriate error response and reports false on failure.
func BindJSONAPI(c *gin.Context, v any) bool {
	return DecodeJSONAPI(c, v) && ValidateJSONAPI(c, v)
}

// DecodeJSONAPI decodes a JSON:API document without validating it. PATCH
// handlers use it to enforce the document-id match before attribute rules, as
// the endpoint did before validation was centralized.
func DecodeJSONAPI(c *gin.Context, v any) bool {
	if err := Decode(c, v); err != nil {
		DecodeError(c, err)
		return false
	}
	return true
}

// ValidateJSONAPI runs the NormalizeRequest hook when present and validates v
// with Gin's shared validator. It writes the validation response and reports
// false on failure.
func ValidateJSONAPI(c *gin.Context, v any) bool {
	if normalizer, ok := v.(RequestNormalizer); ok {
		normalizer.NormalizeRequest()
	}
	err := ValidateStruct(v)
	if err == nil {
		return true
	}
	RequestValidationError(c, err, nil)
	return false
}

// ValidateStruct validates v with Gin's shared engine. Tests and custom
// binders use it when they cannot go through BindJSONAPI.
func ValidateStruct(v any) error {
	if err := ConfigureValidator(); err != nil {
		return err
	}
	return binding.Validator.ValidateStruct(v)
}

// PathID binds and validates the :id path parameter. Identifiers are not
// restricted to UUIDs because seeded built-in rows use stable readable ids
// (for example "modality-basketball-3x3"); an unknown id is rejected later by
// the repository, still as a 404. The caller decides how an invalid
// identifier maps to its route's error contract.
func PathID(c *gin.Context) (string, error) {
	if err := ConfigureValidator(); err != nil {
		return "", err
	}
	var params struct {
		ID string `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&params); err != nil {
		return "", err
	}
	return params.ID, nil
}

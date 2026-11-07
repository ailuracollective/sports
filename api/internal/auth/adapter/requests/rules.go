package requests

import (
	"reflect"

	"github.com/go-playground/validator/v10"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// init registers the auth vertical's rule in the shared registry before any
// request is served. Rules must not be registered per request.
func init() {
	if err := web.RegisterRule(web.Rule{
		Tag:      "accessname",
		Validate: validateAccessName,
		Message: func(validator.FieldError) string {
			return "must start with a letter and contain only lowercase letters, digits, dots, underscores or hyphens"
		},
	}); err != nil {
		panic("register accessname validation rule: " + err.Error())
	}
}

func validateAccessName(field validator.FieldLevel) bool {
	return field.Field().Kind() == reflect.String && domain.ValidAccessName(field.Field().String())
}

package web

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

// MessageFunc renders the public detail of one validation failure.
type MessageFunc func(validator.FieldError) string

// ErrorFunc lets a rule take over the whole JSON:API error, for protocol rules
// that do not map to a normal attribute error.
type ErrorFunc func(validator.FieldError) *ErrorSpec

// ErrorSpec is a complete error response for a rule.
type ErrorSpec struct {
	Status  int
	Code    string
	Detail  string
	Pointer string
}

// Rule is one named validation rule and its presentation. A rule owns its
// validator, message and optional protocol error, so adding a rule does not
// require changing the error translator.
type Rule struct {
	Tag      string
	Validate validator.Func
	Message  MessageFunc
	Error    ErrorFunc
}

// RegisterRule adds a rule to the shared registry. Feature packages register
// their domain-specific rules from their own validation.go; core protocol and
// generic rules are registered by this package. Registration must happen before
// ConfigureValidator, is safe for concurrent use and rejects duplicate tags.
func RegisterRule(rule Rule) error {
	validationRules.mu.Lock()
	defer validationRules.mu.Unlock()
	if validationRules.configured {
		return errors.New("validation rules must be registered before ConfigureValidator")
	}
	return validationRules.register(rule)
}

type ruleRegistry struct {
	mu         sync.RWMutex
	rules      map[string]Rule
	configured bool
}

var validationRules = newRuleRegistry()

func newRuleRegistry() *ruleRegistry {
	registry := &ruleRegistry{rules: make(map[string]Rule)}
	for _, rule := range coreRules() {
		if err := registry.register(rule); err != nil {
			panic(fmt.Sprintf("register core validation rule %q: %v", rule.Tag, err))
		}
	}
	return registry
}

func (r *ruleRegistry) register(rule Rule) error {
	if rule.Tag == "" {
		return errors.New("validation rule needs a tag")
	}
	if rule.Validate == nil {
		return fmt.Errorf("validation rule %q needs a validator", rule.Tag)
	}
	if rule.Message == nil {
		return fmt.Errorf("validation rule %q needs a message", rule.Tag)
	}
	if _, exists := r.rules[rule.Tag]; exists {
		return fmt.Errorf("validation rule %q is already registered", rule.Tag)
	}
	r.rules[rule.Tag] = rule
	return nil
}

func (r *ruleRegistry) snapshot() []Rule {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rules := make([]Rule, 0, len(r.rules))
	for _, rule := range r.rules {
		rules = append(rules, rule)
	}
	return rules
}

func (r *ruleRegistry) rule(tag string) (Rule, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rule, ok := r.rules[tag]
	return rule, ok
}

func (r *ruleRegistry) markConfigured() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.configured = true
}

// messageFor returns the rule message first and falls back to the built-in tag
// vocabulary. Unknown tags still produce a safe, non-internal detail.
func messageFor(fieldErr validator.FieldError) string {
	if rule, ok := validationRules.rule(fieldErr.Tag()); ok {
		return rule.Message(fieldErr)
	}
	if message, ok := standardMessages[fieldErr.Tag()]; ok {
		return message(fieldErr)
	}
	return "is invalid"
}

// errorSpecFor returns a protocol error when the matching rule declares one.
func errorSpecFor(fieldErr validator.FieldError) *ErrorSpec {
	if rule, ok := validationRules.rule(fieldErr.Tag()); ok && rule.Error != nil {
		return rule.Error(fieldErr)
	}
	return nil
}

func coreRules() []Rule {
	return []Rule{
		{
			Tag:      "clientid",
			Validate: validateClientID,
			Message:  func(validator.FieldError) string { return "must be a valid UUID" },
			Error: func(validator.FieldError) *ErrorSpec {
				return &ErrorSpec{
					Status:  http.StatusBadRequest,
					Code:    "invalid_id",
					Detail:  "A client-generated id must be a UUID.",
					Pointer: "/data/id",
				}
			},
		},
		{
			Tag:      "documentid",
			Validate: validateDocumentID,
			Message:  func(validator.FieldError) string { return "is required" },
			Error: func(validator.FieldError) *ErrorSpec {
				return &ErrorSpec{
					Status:  http.StatusBadRequest,
					Code:    "missing_id",
					Detail:  "The document must include the resource id.",
					Pointer: "/data/id",
				}
			},
		},
		{
			Tag:      "minbytes",
			Validate: validateMinBytes,
			Message: func(fieldErr validator.FieldError) string {
				return fmt.Sprintf("must be at least %s characters", fieldErr.Param())
			},
		},
		{
			Tag:      "maxbytes",
			Validate: validateMaxBytes,
			Message: func(fieldErr validator.FieldError) string {
				return fmt.Sprintf("must be at most %s bytes", fieldErr.Param())
			},
		},
	}
}

// standardMessages covers validator's built-in tags used by the API. Custom
// rules carry their own Message in RegisterRule.
var standardMessages = map[string]MessageFunc{
	"required": func(validator.FieldError) string { return "is required" },
	"email":    func(validator.FieldError) string { return "must be a valid email address" },
	"min": func(fieldErr validator.FieldError) string {
		return fmt.Sprintf("must be at least %s characters", fieldErr.Param())
	},
	"max": func(fieldErr validator.FieldError) string {
		return fmt.Sprintf("must be at most %s characters", fieldErr.Param())
	},
	"uuid": func(validator.FieldError) string { return "must be a valid UUID" },
	"oneof": func(fieldErr validator.FieldError) string {
		return "must be one of: " + strings.ReplaceAll(fieldErr.Param(), " ", ", ")
	},
}

func validateClientID(field validator.FieldLevel) bool {
	value := field.Field().String()
	if value == "" {
		return true
	}
	_, err := uuid.Parse(value)
	return err == nil
}

func validateDocumentID(field validator.FieldLevel) bool {
	return field.Field().Kind() == reflect.String && field.Field().String() != ""
}

func validateMinBytes(field validator.FieldLevel) bool {
	if field.Field().Kind() != reflect.String {
		return false
	}
	limit, err := strconv.Atoi(field.Param())
	return err == nil && len(field.Field().String()) >= limit
}

func validateMaxBytes(field validator.FieldLevel) bool {
	if field.Field().Kind() != reflect.String {
		return false
	}
	limit, err := strconv.Atoi(field.Param())
	return err == nil && len(field.Field().String()) <= limit
}

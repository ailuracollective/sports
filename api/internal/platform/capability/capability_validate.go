package capability

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Validate reports whether a capability code/version is registered.
func (r *Registry) Validate(code string, version ...int) error {
	v := 0
	if len(version) > 0 {
		v = version[0]
	}
	if v == 0 {
		if _, ok := r.DefinitionAny(code); !ok {
			return fmt.Errorf("%w: %q", ErrUnknownCapability, code)
		}
		return nil
	}
	if _, ok := r.Definition(code, v); !ok {
		return fmt.Errorf("%w: %q", ErrUnknownCapability, code)
	}
	return nil
}

// ValidateBinding reports whether a binding references a registered capability.
func (r *Registry) ValidateBinding(binding Binding) error {
	if _, ok := r.Definition(binding.Code, binding.Version); !ok {
		return fmt.Errorf("%w: %q", ErrUnknownCapability, binding.Code)
	}
	return nil
}

// ValidateBindings reports whether every binding is known and the set is
// compatible.
func (r *Registry) ValidateBindings(bindings []Binding) error {
	seen := make(map[string]struct{}, len(bindings))
	codes := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		if err := r.ValidateBinding(binding); err != nil {
			return err
		}
		if _, ok := seen[binding.Code]; ok {
			return fmt.Errorf("%w: %q", ErrDuplicateDefinition, binding.Code)
		}
		seen[binding.Code] = struct{}{}
		codes = append(codes, binding.Code)
	}
	return r.ValidateCombination(codes)
}

// ValidateCombination reports whether the given capability codes are compatible.
func (r *Registry) ValidateCombination(codes []string) error {
	present := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		if _, ok := present[code]; ok {
			return fmt.Errorf("%w: %q", ErrDuplicateDefinition, code)
		}
		present[code] = struct{}{}
	}
	for _, code := range codes {
		definition, ok := r.DefinitionAny(code)
		if !ok {
			return fmt.Errorf("%w: %q", ErrUnknownCapability, code)
		}
		for _, required := range definition.Requires {
			if _, ok := present[required]; !ok {
				return fmt.Errorf("%w: %q requires %q", ErrIncompatibleCapabilities, code, required)
			}
		}
		for _, conflict := range definition.Conflicts {
			if _, ok := present[conflict]; ok {
				return fmt.Errorf("%w: %q conflicts with %q", ErrIncompatibleCapabilities, code, conflict)
			}
		}
	}
	return nil
}

// ValidateParameters type-checks a parameter map against a capability's schema.
func (r *Registry) ValidateParameters(code string, version int, params map[string]any) error {
	definition, ok := r.Definition(code, version)
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownCapability, code)
	}
	return definition.ValidateParameters(params)
}

// ValidateParameters type-checks params against the definition's schema.
func (d Definition) ValidateParameters(params map[string]any) error {
	allowed := make(map[string]Parameter, len(d.Parameters))
	for _, parameter := range d.Parameters {
		allowed[parameter.Name] = parameter
	}

	for key := range params {
		if _, ok := allowed[key]; !ok {
			return fmt.Errorf("%w: %q for capability %q", ErrUnsupportedParameter, key, d.Code)
		}
	}
	for _, parameter := range d.Parameters {
		value, present := params[parameter.Name]
		if !present || value == nil {
			if parameter.Required {
				return fmt.Errorf("%w: %q for capability %q", ErrMissingParameter, parameter.Name, d.Code)
			}
			continue
		}
		if !matchesType(parameter.Type, value) {
			return fmt.Errorf("%w: %q for capability %q", ErrInvalidParameterType, parameter.Name, d.Code)
		}
	}
	if d.Validate != nil {
		if err := d.Validate(params); err != nil {
			return err
		}
	}
	return nil
}

func matchesType(t ParameterType, value any) bool {
	switch t {
	case ParameterTypeString:
		_, ok := value.(string)
		return ok
	case ParameterTypeBoolean:
		_, ok := value.(bool)
		return ok
	case ParameterTypeInteger:
		switch v := value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		case float32:
			f := float64(v)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				return false
			}
			return f == math.Trunc(f)
		case float64:
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return false
			}
			return v == math.Trunc(v)
		case json.Number:
			if _, err := v.Int64(); err == nil {
				return true
			}
			f, err := v.Float64()
			return err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f == math.Trunc(f)
		}
		return false
	case ParameterTypeNumber:
		switch v := value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		case float32:
			f := float64(v)
			return !math.IsNaN(f) && !math.IsInf(f, 0)
		case float64:
			return !math.IsNaN(v) && !math.IsInf(v, 0)
		case json.Number:
			_, err := v.Float64()
			return err == nil
		}
		return false
	}
	return false
}

// validate validates a definition before registration. Existence of
// Requires/Conflicts targets is checked at Freeze; shape and self-references
// are checked here so registration fails fast on obvious mistakes.
func (d Definition) validate() error {
	if strings.TrimSpace(d.Code) == "" {
		return fmt.Errorf("%w: code is required", ErrInvalidDefinition)
	}
	if d.Code != strings.TrimSpace(d.Code) {
		return fmt.Errorf("%w: code %q is invalid", ErrInvalidDefinition, d.Code)
	}
	if !isValidCode(d.Code) {
		return fmt.Errorf("%w: code %q is invalid", ErrInvalidDefinition, d.Code)
	}
	if d.Version < 1 {
		return fmt.Errorf("%w: version must be >= 1", ErrInvalidDefinition)
	}
	names := make(map[string]struct{}, len(d.Parameters))
	for i, parameter := range d.Parameters {
		if strings.TrimSpace(parameter.Name) == "" {
			return fmt.Errorf("%w: parameters[%d].name is required", ErrInvalidDefinition, i)
		}
		if parameter.Name != strings.TrimSpace(parameter.Name) || strings.ContainsAny(parameter.Name, " .") {
			return fmt.Errorf("%w: parameters[%d].name %q is invalid", ErrInvalidDefinition, i, parameter.Name)
		}
		if !isValidParameterName(parameter.Name) {
			return fmt.Errorf("%w: parameters[%d].name %q is invalid", ErrInvalidDefinition, i, parameter.Name)
		}
		if _, ok := names[parameter.Name]; ok {
			return fmt.Errorf("%w: duplicate parameter %q", ErrInvalidDefinition, parameter.Name)
		}
		names[parameter.Name] = struct{}{}
		if !isValidParameterType(parameter.Type) {
			return fmt.Errorf("%w: parameters[%d].type is invalid", ErrInvalidDefinition, i)
		}
	}
	for i, required := range d.Requires {
		if required == d.Code {
			return fmt.Errorf("%w: requires[%d] cannot reference itself", ErrInvalidDefinition, i)
		}
		if !isValidCode(required) {
			return fmt.Errorf("%w: requires[%d] is invalid", ErrInvalidDefinition, i)
		}
	}
	for i, conflict := range d.Conflicts {
		if conflict == d.Code {
			return fmt.Errorf("%w: conflicts[%d] cannot reference itself", ErrInvalidDefinition, i)
		}
		if !isValidCode(conflict) {
			return fmt.Errorf("%w: conflicts[%d] is invalid", ErrInvalidDefinition, i)
		}
	}
	return nil
}

func isValidParameterName(name string) bool {
	for i, r := range name {
		if r == '_' || r == '-' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if i == 0 && !(r >= 'a' && r <= 'z') {
				return false
			}
			continue
		}
		return false
	}
	return len(name) > 0
}

func isValidCode(code string) bool {
	// dotted segments
	segments := strings.Split(code, ".")
	if len(segments) < 2 {
		return false
	}
	for _, segment := range segments {
		if segment == "" {
			return false
		}
		for i, r := range segment {
			if !(r == '_' || r == '-' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
				return false
			}
			if i == 0 && !(r >= 'a' && r <= 'z') {
				return false
			}
		}
	}
	return true
}

func isValidParameterType(t ParameterType) bool {
	switch t {
	case ParameterTypeString, ParameterTypeInteger, ParameterTypeNumber, ParameterTypeBoolean:
		return true
	}
	return false
}

func (d Definition) clone() Definition {
	clone := d
	clone.Parameters = append([]Parameter(nil), d.Parameters...)
	clone.Requires = append([]string(nil), d.Requires...)
	clone.Conflicts = append([]string(nil), d.Conflicts...)
	return clone
}

// The errors returned by registry validation.
var (
	ErrInvalidDefinition        = errors.New("capability: invalid definition")
	ErrDuplicateDefinition      = errors.New("capability: duplicate definition")
	ErrRegistryFrozen           = errors.New("capability: registry frozen")
	ErrUnknownCapability        = errors.New("capability: unknown capability")
	ErrUnsupportedParameter     = errors.New("capability: unsupported parameter")
	ErrMissingParameter         = errors.New("capability: missing required parameter")
	ErrInvalidParameterType     = errors.New("capability: invalid parameter type")
	ErrIncompatibleCapabilities = errors.New("capability: incompatible capabilities")
)

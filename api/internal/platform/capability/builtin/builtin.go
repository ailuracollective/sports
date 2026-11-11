// Package builtin is the only package that names concrete capabilities. Only the
// composition root imports it; the shared capability contract stays sport-free.
package builtin

import (
	"fmt"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
)

// Definitions returns the MVP capability catalog.
func Definitions() []capability.Definition {
	return []capability.Definition{
		{
			Code:        "participants.sides",
			Version:     1,
			Name:        "Lados participantes",
			Description: "Cuántos competidores o equipos juegan en cada lado.",
			Parameters: []capability.Parameter{
				{Name: "per_side", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("per_side"),
		},
		{
			Code:        "match.periods",
			Version:     1,
			Name:        "Períodos del partido",
			Description: "Períodos de duración fija dentro de un partido.",
			Parameters: []capability.Parameter{
				{Name: "count", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "duration_seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("count", "duration_seconds"),
		},
		{
			Code:        "match.sets",
			Version:     1,
			Name:        "Sets del partido",
			Description: "Puntuación por sets.",
			Parameters: []capability.Parameter{
				{Name: "best_of", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "points_per_set", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("best_of", "points_per_set"),
		},
		{
			Code:        "match.rounds",
			Version:     1,
			Name:        "Rondas del partido",
			Description: "Puntuación por rondas.",
			Parameters: []capability.Parameter{
				{Name: "count", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "duration_seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("count", "duration_seconds"),
		},
		{
			Code:        "scoring.points",
			Version:     1,
			Name:        "Puntuación por puntos",
			Description: "El partido se decide por puntos.",
		},
		{
			Code:        "match.substitutions",
			Version:     1,
			Name:        "Sustituciones",
			Description: "Sustitutos permitidos, amistosos 'A' y ventanas de cambio.",
			Parameters: []capability.Parameter{
				{Name: "max_used", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "friendly_max_used", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "friendly_max_used_with_agreement", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "opportunities", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("max_used", "friendly_max_used", "friendly_max_used_with_agreement", "opportunities"),
		},
		{
			Code:        "match.substitution_exit",
			Version:     1,
			Name:        "Salida del sustituido",
			Description: "Tiempo máximo para abandonar el campo tras el cambio; el sustituto espera un minuto.",
			Parameters: []capability.Parameter{
				{Name: "seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Requires: []string{"match.substitutions"},
			Validate: atLeastOne("seconds"),
		},
		{
			Code:        "restart.countdown",
			Version:     1,
			Name:        "Cuenta atrás de reinicios",
			Description: "Cuenta atrás visible en saques de banda y de meta; al agotarse, el saque pasa al rival.",
			Parameters: []capability.Parameter{
				{Name: "seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("seconds"),
		},
		{
			Code:        "officiating.var",
			Version:     1,
			Name:        "Asistencia de video (VAR)",
			Description: "Revisiones opcionales del VAR definidas por la competición.",
			Parameters: []capability.Parameter{
				{Name: "second_yellow", Type: capability.ParameterTypeBoolean, Required: true},
				{Name: "mistaken_identity", Type: capability.ParameterTypeBoolean, Required: true},
				{Name: "corner_kick", Type: capability.ParameterTypeBoolean, Required: true},
			},
		},
		{
			Code:        "match.turns",
			Version:     1,
			Name:        "Juego por turnos",
			Description: "Los jugadores alternan turnos sin lados ni períodos.",
		},
	}
}

// atLeastOne returns a validator requiring each named integer parameter to be
// present and >= 1. Called only after type checking, so non-numeric values do
// not reach it.
func atLeastOne(names ...string) func(params map[string]any) error {
	return func(params map[string]any) error {
		for _, name := range names {
			value, present := params[name]
			if !present {
				continue
			}
			if !isPositiveInteger(value) {
				return fmt.Errorf("%w: %q must be at least 1", capability.ErrInvalidParameterType, name)
			}
		}
		return nil
	}
}

func isPositiveInteger(value any) bool {
	switch v := value.(type) {
	case int:
		return v >= 1
	case int8:
		return v >= 1
	case int16:
		return v >= 1
	case int32:
		return v >= 1
	case int64:
		return v >= 1
	case uint:
		return v >= 1
	case uint8:
		return v >= 1
	case uint16:
		return v >= 1
	case uint32:
		return v >= 1
	case uint64:
		return v >= 1
	case float32:
		return v >= 1 && float64(v) == float64(int64(v))
	case float64:
		return v >= 1 && v == float64(int64(v))
	default:
		return false
	}
}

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
			Name:        "Participant sides",
			Description: "How many competitors or teams play on each side.",
			Parameters: []capability.Parameter{
				{Name: "per_side", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("per_side"),
		},
		{
			Code:        "match.periods",
			Version:     1,
			Name:        "Match periods",
			Description: "Fixed-length periods in a match.",
			Parameters: []capability.Parameter{
				{Name: "count", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "duration_seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("count", "duration_seconds"),
		},
		{
			Code:        "match.sets",
			Version:     1,
			Name:        "Match sets",
			Description: "Set-based scoring.",
			Parameters: []capability.Parameter{
				{Name: "best_of", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "points_per_set", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("best_of", "points_per_set"),
		},
		{
			Code:        "match.rounds",
			Version:     1,
			Name:        "Match rounds",
			Description: "Round-based scoring.",
			Parameters: []capability.Parameter{
				{Name: "count", Type: capability.ParameterTypeInteger, Required: true},
				{Name: "duration_seconds", Type: capability.ParameterTypeInteger, Required: true},
			},
			Validate: atLeastOne("count", "duration_seconds"),
		},
		{
			Code:        "scoring.points",
			Version:     1,
			Name:        "Point scoring",
			Description: "A match is decided by points.",
		},
		{
			Code:        "match.turns",
			Version:     1,
			Name:        "Turn-based play",
			Description: "Players alternate turns without sides or periods.",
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

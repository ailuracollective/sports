package capability_test

import (
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
)

func mustRegistry(defs ...capability.Definition) *capability.Registry {
	r := capability.NewRegistry()
	if err := r.Register(defs...); err != nil {
		panic(err)
	}
	_ = r.Freeze()
	return r
}

func TestRegisterRejectsSpacedCode(t *testing.T) {
	r := capability.NewRegistry()
	err := r.Register(capability.Definition{Code: " match.periods ", Version: 1})
	if !errors.Is(err, capability.ErrInvalidDefinition) {
		t.Fatalf("Register(spaced) error = %v, want ErrInvalidDefinition", err)
	}
	if _, ok := r.Definition("match.periods", 1); ok {
		t.Fatal("spaced code was stored")
	}
}

func TestRegisterRejectsSelfRequiresAndConflicts(t *testing.T) {
	for _, tt := range []struct {
		name string
		def  capability.Definition
	}{
		{"self requires", capability.Definition{Code: "match.sets", Version: 1, Requires: []string{"match.sets"}}},
		{"self conflicts", capability.Definition{Code: "match.sets", Version: 1, Conflicts: []string{"match.sets"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := capability.NewRegistry().Register(tt.def)
			if !errors.Is(err, capability.ErrInvalidDefinition) {
				t.Fatalf("Register() error = %v, want ErrInvalidDefinition", err)
			}
		})
	}
}

func TestFreezeRejectsUnknownReference(t *testing.T) {
	r := capability.NewRegistry()
	if err := r.Register(capability.Definition{Code: "match.sets", Version: 1, Requires: []string{"missing.cap"}}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if err := r.Freeze(); !errors.Is(err, capability.ErrInvalidDefinition) {
		t.Fatalf("Freeze() error = %v, want ErrInvalidDefinition", err)
	}
	if r.Frozen() {
		t.Fatal("Frozen() = true after failed Freeze")
	}
	// Fixing the reference allows a later freeze.
	r2 := capability.NewRegistry()
	if err := r2.Register(
		capability.Definition{Code: "scoring.points", Version: 1},
		capability.Definition{Code: "match.sets", Version: 1, Requires: []string{"scoring.points"}},
	); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if err := r2.Freeze(); err != nil {
		t.Fatalf("Freeze() error = %v", err)
	}
	// Idempotent.
	if err := r2.Freeze(); err != nil {
		t.Fatalf("second Freeze() error = %v", err)
	}
	if err := r2.Register(capability.Definition{Code: "match.turns", Version: 1}); !errors.Is(err, capability.ErrRegistryFrozen) {
		t.Fatalf("Register after Freeze error = %v, want ErrRegistryFrozen", err)
	}
}

func TestUnknownCapabilityRejected(t *testing.T) {
	r := mustRegistry(builtin.Definitions()...)
	if _, ok := r.Definition("unknown.cap", 1); ok {
		t.Fatal("Definition(unknown) found")
	}
	err := r.ValidateParameters("unknown.cap", 1, map[string]any{})
	if !errors.Is(err, capability.ErrUnknownCapability) {
		t.Fatalf("ValidateParameters(unknown) error = %v, want ErrUnknownCapability", err)
	}
	err = r.ValidateCombination([]string{"unknown.cap"})
	if !errors.Is(err, capability.ErrUnknownCapability) {
		t.Fatalf("ValidateCombination(unknown) error = %v, want ErrUnknownCapability", err)
	}
	err = r.ValidateBindings([]capability.Binding{{Code: "unknown.cap", Version: 1}})
	if !errors.Is(err, capability.ErrUnknownCapability) {
		t.Fatalf("ValidateBindings(unknown) error = %v, want ErrUnknownCapability", err)
	}
}

func TestParameterTypeChecking(t *testing.T) {
	r := mustRegistry(builtin.Definitions()...)
	if err := r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": 11}); err != nil {
		t.Fatalf("ValidateParameters(valid) error = %v", err)
	}
	// Float 11.0 is how JSON decodes integers; it must pass.
	if err := r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": float64(11)}); err != nil {
		t.Fatalf("ValidateParameters(float int) error = %v", err)
	}
	err := r.ValidateParameters("participants.sides", 1, map[string]any{})
	if !errors.Is(err, capability.ErrMissingParameter) {
		t.Fatalf("ValidateParameters(missing) error = %v, want ErrMissingParameter", err)
	}
	err = r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": "eleven"})
	if !errors.Is(err, capability.ErrInvalidParameterType) {
		t.Fatalf("ValidateParameters(wrong type) error = %v, want ErrInvalidParameterType", err)
	}
	err = r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": 11, "extra": 1})
	if !errors.Is(err, capability.ErrUnsupportedParameter) {
		t.Fatalf("ValidateParameters(extra) error = %v, want ErrUnsupportedParameter", err)
	}
	// Range: zero and negative fail via builtin validator.
	err = r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": 0})
	if !errors.Is(err, capability.ErrInvalidParameterType) {
		t.Fatalf("ValidateParameters(zero) error = %v, want ErrInvalidParameterType", err)
	}
	err = r.ValidateParameters("participants.sides", 1, map[string]any{"per_side": -3})
	if !errors.Is(err, capability.ErrInvalidParameterType) {
		t.Fatalf("ValidateParameters(negative) error = %v, want ErrInvalidParameterType", err)
	}
}

func TestCompatibility(t *testing.T) {
	r := capability.NewRegistry()
	if err := r.Register(
		capability.Definition{Code: "scoring.points", Version: 1},
		capability.Definition{Code: "match.sets", Version: 1, Requires: []string{"scoring.points"}},
		capability.Definition{Code: "match.turns", Version: 1, Conflicts: []string{"match.sets"}},
	); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if err := r.Freeze(); err != nil {
		t.Fatalf("Freeze() error = %v", err)
	}
	if err := r.ValidateCombination([]string{"match.sets", "scoring.points"}); err != nil {
		t.Fatalf("ValidateCombination(ok) error = %v", err)
	}
	err := r.ValidateCombination([]string{"match.sets"})
	if !errors.Is(err, capability.ErrIncompatibleCapabilities) {
		t.Fatalf("ValidateCombination(missing requires) error = %v, want ErrIncompatibleCapabilities", err)
	}
	err = r.ValidateCombination([]string{"match.turns", "match.sets", "scoring.points"})
	if !errors.Is(err, capability.ErrIncompatibleCapabilities) {
		t.Fatalf("ValidateCombination(conflict) error = %v, want ErrIncompatibleCapabilities", err)
	}
	err = r.ValidateCombination([]string{"match.sets", "match.sets"})
	if !errors.Is(err, capability.ErrDuplicateDefinition) {
		t.Fatalf("ValidateCombination(duplicate) error = %v, want ErrDuplicateDefinition", err)
	}
}

func TestRegistrySnapshotIsCopied(t *testing.T) {
	r := mustRegistry(builtin.Definitions()...)
	got, ok := r.Definition("participants.sides", 1)
	if !ok {
		t.Fatal("Definition not found")
	}
	got.Parameters[0].Name = "tampered"
	again, _ := r.Definition("participants.sides", 1)
	if again.Parameters[0].Name == "tampered" {
		t.Fatal("registry mutated through returned copy")
	}
	defs := r.Definitions()
	defs[0].Parameters = append(defs[0].Parameters, capability.Parameter{Name: "x"})
	again2, _ := r.DefinitionAny(defs[0].Code)
	for _, p := range again2.Parameters {
		if p.Name == "x" {
			t.Fatal("Definitions() exposed internal slice")
		}
	}
}

func TestBuiltinLoadsAndFreezes(t *testing.T) {
	r := capability.NewRegistry()
	if err := r.Register(builtin.Definitions()...); err != nil {
		t.Fatalf("Register(builtin) error = %v", err)
	}
	if err := r.Freeze(); err != nil {
		t.Fatalf("Freeze() error = %v", err)
	}
	for _, code := range []string{"participants.sides", "match.periods", "match.sets", "match.rounds", "scoring.points", "match.turns"} {
		if _, ok := r.DefinitionAny(code); !ok {
			t.Errorf("%s missing from builtin catalog", code)
		}
	}
}

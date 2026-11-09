// Package capability defines the code-owned typed capability contract shared by
// the API slices. A capability is a behaviour unit identified by a dotted code
// and an integer version; its parameter schema and validator are declared in Go
// and frozen during bootstrap, so administrator data can only reference a
// registered definition and supply values the code validates.
package capability

import (
	"fmt"
	"sort"
	"sync"
)

// ParameterType is the declared type of one capability parameter.
type ParameterType string

// The supported parameter types.
const (
	ParameterTypeString  ParameterType = "string"
	ParameterTypeInteger ParameterType = "integer"
	ParameterTypeNumber  ParameterType = "number"
	ParameterTypeBoolean ParameterType = "boolean"
)

// Parameter describes one entry of a capability's parameter schema.
type Parameter struct {
	Name     string
	Type     ParameterType
	Required bool
}

// Definition is a code-owned capability contract. Code and Version identify it;
// Parameters is the accepted parameter schema; Validate is an optional extra
// invariant check over the supplied values. Requires and Conflicts express
// compatibility constraints between capability codes.
type Definition struct {
	Code        string
	Version     int
	Name        string
	Description string
	Parameters  []Parameter
	Requires    []string
	Conflicts   []string
	Validate    func(params map[string]any) error
}

// Binding records that a modality supports a capability, and whether a published
// ruleset must include it.
type Binding struct {
	Code     string
	Version  int
	Required bool
}

// Catalog is the read-only view of the frozen capability registry consumed by
// other slices.
type Catalog interface {
	Definition(code string, version int) (Definition, bool)
	DefinitionAny(code string) (Definition, bool)
	Definitions() []Definition
	Names() []string
	ValidateParameters(code string, version int, params map[string]any) error
	ValidateCombination(codes []string) error
	ValidateBindings(bindings []Binding) error
}

// Registry holds capability definitions registered during bootstrap. It is safe
// for concurrent use and rejects duplicates atomically, mirroring the
// state-machine registry.
type Registry struct {
	mu          sync.RWMutex
	definitions map[string]map[int]Definition
	frozen      bool
}

// NewRegistry returns an empty, mutable registry.
func NewRegistry() *Registry {
	return &Registry{definitions: make(map[string]map[int]Definition)}
}

// registryKey identifies a code/version pair for batch duplicate tracking.
type registryKey struct {
	code    string
	version int
}

func capabilityKey(code string, version int) registryKey {
	return registryKey{code: code, version: version}
}

// Register validates and adds definitions. If any definition is invalid or
// duplicates another one in the batch or the registry, it adds none of them.
func (r *Registry) Register(definitions ...Definition) error {
	if len(definitions) == 0 {
		return nil
	}

	validated := make([]Definition, 0, len(definitions))
	pending := make(map[registryKey]struct{}, len(definitions))
	for _, definition := range definitions {
		if err := definition.validate(); err != nil {
			return fmt.Errorf("register %q: %w", definition.Code, err)
		}
		key := capabilityKey(definition.Code, definition.Version)
		if _, ok := pending[key]; ok {
			return fmt.Errorf("%w: %q", ErrDuplicateDefinition, definition.Code)
		}
		pending[key] = struct{}{}
		validated = append(validated, definition.clone())
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.frozen {
		return ErrRegistryFrozen
	}
	for _, definition := range validated {
		if versions, ok := r.definitions[definition.Code]; ok {
			if _, ok := versions[definition.Version]; ok {
				return fmt.Errorf("%w: %q", ErrDuplicateDefinition, definition.Code)
			}
		}
	}
	for _, definition := range validated {
		if r.definitions[definition.Code] == nil {
			r.definitions[definition.Code] = make(map[int]Definition)
		}
		r.definitions[definition.Code][definition.Version] = definition
	}
	return nil
}

// Freeze validates compatibility references and makes the registry immutable.
// It is idempotent when successful; a broken reference leaves the registry
// mutable and returns an error.
func (r *Registry) Freeze() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.frozen {
		return nil
	}
	for code, versions := range r.definitions {
		for _, definition := range versions {
			for _, required := range definition.Requires {
				if _, ok := r.definitions[required]; !ok {
					return fmt.Errorf("%w: %q requires unknown capability %q", ErrInvalidDefinition, code, required)
				}
			}
			for _, conflict := range definition.Conflicts {
				if _, ok := r.definitions[conflict]; !ok {
					return fmt.Errorf("%w: %q conflicts with unknown capability %q", ErrInvalidDefinition, code, conflict)
				}
			}
		}
	}
	r.frozen = true
	return nil
}

// Frozen reports whether Freeze has run.
func (r *Registry) Frozen() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.frozen
}

// Definition returns a copy of the named capability definition.
func (r *Registry) Definition(code string, version int) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	versions, ok := r.definitions[code]
	if !ok || len(versions) == 0 {
		return Definition{}, false
	}
	definition, ok := versions[version]
	if !ok {
		return Definition{}, false
	}
	return definition.clone(), true
}

// DefinitionAny returns a copy of any registered version of the named capability.
func (r *Registry) DefinitionAny(code string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	versions, ok := r.definitions[code]
	if !ok || len(versions) == 0 {
		return Definition{}, false
	}
	highest := 0
	for v := range versions {
		if v > highest {
			highest = v
		}
	}
	return versions[highest].clone(), true
}

// Definitions returns a copy of every definition, ordered by code then version.
func (r *Registry) Definitions() []Definition {
	r.mu.RLock()
	definitions := make([]Definition, 0)
	for _, versions := range r.definitions {
		for _, definition := range versions {
			definitions = append(definitions, definition.clone())
		}
	}
	r.mu.RUnlock()

	sort.Slice(definitions, func(i, j int) bool {
		if definitions[i].Code != definitions[j].Code {
			return definitions[i].Code < definitions[j].Code
		}
		return definitions[i].Version < definitions[j].Version
	})
	return definitions
}

// Names returns the registered capability codes, ordered lexicographically.
func (r *Registry) Names() []string {
	r.mu.RLock()
	names := make([]string, 0, len(r.definitions))
	for code := range r.definitions {
		names = append(names, code)
	}
	r.mu.RUnlock()
	sort.Strings(names)
	return names
}

// Versions returns the registered versions for a capability code.
func (r *Registry) Versions(code string) []int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	versions := r.definitions[code]
	out := make([]int, 0, len(versions))
	for v := range versions {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

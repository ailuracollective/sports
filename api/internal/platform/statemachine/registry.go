package statemachine

import (
	"fmt"
	"sort"
	"sync"
)

// Registry holds the machine definitions registered during bootstrap. It is
// safe for concurrent use and rejects duplicates atomically.
//
// Bootstrap freezes the registry once every slice has registered its
// definitions. After Freeze, registrations fail with ErrRegistryFrozen, so a
// request can never mutate the catalog. The adapter snapshots the definitions
// when it is built; it does not read the registry again.
type Registry struct {
	mu          sync.RWMutex
	definitions map[string]Definition
	frozen      bool
}

// NewRegistry returns an empty, mutable registry.
func NewRegistry() *Registry {
	return &Registry{definitions: make(map[string]Definition)}
}

// Register validates and adds definitions. If any definition is invalid or
// duplicates another one in the batch or the registry, it adds none of them.
func (r *Registry) Register(definitions ...Definition) error {
	if len(definitions) == 0 {
		return nil
	}

	validated := make([]Definition, 0, len(definitions))
	pending := make(map[string]struct{}, len(definitions))
	for _, definition := range definitions {
		if err := definition.validate(); err != nil {
			return fmt.Errorf("register %q: %w", definition.Name, err)
		}
		if _, ok := pending[definition.Name]; ok {
			return fmt.Errorf("%w: %q", ErrDuplicateDefinition, definition.Name)
		}
		pending[definition.Name] = struct{}{}
		validated = append(validated, definition.clone())
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.frozen {
		return ErrRegistryFrozen
	}
	for name := range pending {
		if _, ok := r.definitions[name]; ok {
			return fmt.Errorf("%w: %q", ErrDuplicateDefinition, name)
		}
	}
	for _, definition := range validated {
		r.definitions[definition.Name] = definition
	}
	return nil
}

// Freeze makes the registry immutable. It is idempotent.
func (r *Registry) Freeze() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frozen = true
}

// Frozen reports whether Freeze has run.
func (r *Registry) Frozen() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.frozen
}

// Definition returns a copy of the named definition.
func (r *Registry) Definition(name string) (Definition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	definition, ok := r.definitions[name]
	if !ok {
		return Definition{}, false
	}
	return definition.clone(), true
}

// Definitions returns a copy of every definition, ordered by name.
func (r *Registry) Definitions() []Definition {
	r.mu.RLock()
	definitions := make([]Definition, 0, len(r.definitions))
	for _, definition := range r.definitions {
		definitions = append(definitions, definition.clone())
	}
	r.mu.RUnlock()

	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].Name < definitions[j].Name
	})
	return definitions
}

// Names returns the registered machine names, ordered lexicographically.
func (r *Registry) Names() []string {
	r.mu.RLock()
	names := make([]string, 0, len(r.definitions))
	for name := range r.definitions {
		names = append(names, name)
	}
	r.mu.RUnlock()
	sort.Strings(names)
	return names
}

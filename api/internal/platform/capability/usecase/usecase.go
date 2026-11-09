// Package usecase exposes read-only discovery over the capability catalog.
package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
)

// ListCapabilities returns every registered capability definition.
type ListCapabilities struct {
	catalog capability.Catalog
}

// NewListCapabilities wires the list-capabilities use case.
func NewListCapabilities(catalog capability.Catalog) *ListCapabilities {
	return &ListCapabilities{catalog: catalog}
}

// Execute returns all capability definitions in registration order.
func (l *ListCapabilities) Execute(ctx context.Context) ([]capability.Definition, error) {
	_ = ctx
	return l.catalog.Definitions(), nil
}

// GetCapability returns one capability definition by code and optional version.
type GetCapability struct {
	catalog capability.Catalog
}

// NewGetCapability wires the get-capability use case.
func NewGetCapability(catalog capability.Catalog) *GetCapability {
	return &GetCapability{catalog: catalog}
}

// Execute returns the capability definition, or false when unknown. Zero
// version means the latest registered version.
func (g *GetCapability) Execute(ctx context.Context, code string, version int) (capability.Definition, bool, error) {
	_ = ctx
	if version == 0 {
		definition, ok := g.catalog.DefinitionAny(code)
		return definition, ok, nil
	}
	definition, ok := g.catalog.Definition(code, version)
	return definition, ok, nil
}

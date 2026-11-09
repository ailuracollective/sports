// Package usecase implements the ruleset use cases.
package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// CreateRuleset creates a regulation identity under an active modality.
type CreateRuleset struct {
	modalities ModalityCatalog
	rulesets   RulesetRepository
	now        func() time.Time
}

// NewCreateRuleset wires the create-ruleset use case.
func NewCreateRuleset(modalities ModalityCatalog, rulesets RulesetRepository) *CreateRuleset {
	return &CreateRuleset{modalities: modalities, rulesets: rulesets, now: time.Now}
}

// Execute validates and stores a new ruleset. The code is normalized,
// immutable and unique within the modality; an unknown modality is
// apperr.ErrNotFound and a retired one apperr.ErrConflict. A non-empty
// clientID is kept as the id; the binding guarantees it is a UUID.
func (c *CreateRuleset) Execute(ctx context.Context, clientID, modalityID, code, name, description string) (domain.Ruleset, error) {
	modalityID = domain.NormalizeText(modalityID)
	code = domain.NormalizeCode(code)
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if err := domain.ValidateDefinition(modalityID, code, name, description); err != nil {
		return domain.Ruleset{}, err
	}
	if err := c.modalities.ActiveModality(ctx, modalityID); err != nil {
		return domain.Ruleset{}, err
	}

	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	ruleset := domain.Ruleset{
		ID:          clientID,
		ModalityID:  modalityID,
		Code:        code,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.rulesets.Create(ctx, ruleset); err != nil {
		return domain.Ruleset{}, err
	}
	return ruleset, nil
}

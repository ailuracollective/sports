package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// CreateDraftRevision starts a new draft revision of a ruleset.
type CreateDraftRevision struct {
	rulesets RulesetRepository
	versions VersionRepository
	catalog  capability.Catalog
	now      func() time.Time
}

// NewCreateDraftRevision wires the create-draft-revision use case.
func NewCreateDraftRevision(rulesets RulesetRepository, versions VersionRepository, catalog capability.Catalog) *CreateDraftRevision {
	return &CreateDraftRevision{rulesets: rulesets, versions: versions, catalog: catalog, now: time.Now}
}

// Execute validates the capabilities against the registered schemas and
// stores the next draft revision. An unknown ruleset is apperr.ErrNotFound;
// an unknown capability or an invalid parameter is a 422 validation error.
// A non-empty clientID is kept as the id; the binding guarantees it is a UUID.
func (c *CreateDraftRevision) Execute(ctx context.Context, clientID, rulesetID string, capabilities []domain.CapabilityValue, createdBy string) (domain.Version, error) {
	rulesetID = domain.NormalizeText(rulesetID)
	if rulesetID == "" {
		return domain.Version{}, apperr.Validation(apperr.FieldError{Field: "ruleset", Detail: "is required"})
	}
	if _, err := c.rulesets.ByID(ctx, rulesetID); err != nil {
		return domain.Version{}, err
	}
	capabilities = normalizeCapabilities(capabilities)
	if err := validateAgainstCatalog(c.catalog, capabilities); err != nil {
		return domain.Version{}, err
	}

	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	version := domain.Version{
		ID:           clientID,
		RulesetID:    rulesetID,
		State:        domain.StateDraft,
		Version:      1,
		CreatedBy:    domain.NormalizeText(createdBy),
		Capabilities: capabilities,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return c.versions.Create(ctx, version)
}

// normalizeCapabilities trims capability codes and turns a missing parameter
// map into an empty one, so a capability without parameters stores `{}`.
func normalizeCapabilities(values []domain.CapabilityValue) []domain.CapabilityValue {
	out := make([]domain.CapabilityValue, 0, len(values))
	for _, value := range values {
		value.Code = domain.NormalizeCode(value.Code)
		if value.Parameters == nil {
			value.Parameters = map[string]any{}
		}
		out = append(out, value)
	}
	return out
}

// validateAgainstCatalog rejects unknown capabilities, duplicates and
// parameters that do not match the recorded capability version. Unknown
// fields are rejected, not ignored. The failures become a 422 validation
// error so the HTTP layer maps them like every other input error.
func validateAgainstCatalog(catalog capability.Catalog, capabilities []domain.CapabilityValue) error {
	if err := domain.ValidateCapabilities(capabilities); err != nil {
		return err
	}
	codes := make([]string, 0, len(capabilities))
	for _, value := range capabilities {
		if err := catalog.ValidateParameters(value.Code, value.Version, value.Parameters); err != nil {
			return apperr.Validation(apperr.FieldError{Field: "capabilities", Detail: err.Error()})
		}
		codes = append(codes, value.Code)
	}
	if err := catalog.ValidateCombination(codes); err != nil {
		return apperr.Validation(apperr.FieldError{Field: "capabilities", Detail: err.Error()})
	}
	return nil
}

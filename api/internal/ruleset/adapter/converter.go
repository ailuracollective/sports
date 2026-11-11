// Package adapter implements the ruleset HTTP handlers and repository.
package adapter

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

func toRulesetModel(ruleset domain.Ruleset) rulesetModel {
	return rulesetModel{
		ID:          ruleset.ID,
		ModalityID:  ruleset.ModalityID,
		Code:        ruleset.Code,
		Name:        ruleset.Name,
		Description: ruleset.Description,
		CreatedAt:   ruleset.CreatedAt,
		UpdatedAt:   ruleset.UpdatedAt,
	}
}

func toRulesetDomain(model rulesetModel) domain.Ruleset {
	return domain.Ruleset{
		ID:          model.ID,
		ModalityID:  model.ModalityID,
		Code:        model.Code,
		Name:        model.Name,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}

func toCapabilityModel(versionID string, value domain.CapabilityValue) (capabilityModel, error) {
	parameters := value.Parameters
	if parameters == nil {
		parameters = map[string]any{}
	}
	raw, err := json.Marshal(parameters)
	if err != nil {
		return capabilityModel{}, fmt.Errorf("encode parameters for %q: %w", value.Code, err)
	}
	return capabilityModel{
		RulesetVersionID: versionID,
		CapabilityCode:   value.Code,
		Version:          value.Version,
		Parameters:       string(raw),
	}, nil
}

func toCapabilityDomain(model capabilityModel) (domain.CapabilityValue, error) {
	parameters := map[string]any{}
	if err := json.Unmarshal([]byte(model.Parameters), &parameters); err != nil {
		return domain.CapabilityValue{}, fmt.Errorf("decode parameters for %q: %w", model.CapabilityCode, err)
	}
	return domain.CapabilityValue{
		Code:       model.CapabilityCode,
		Version:    model.Version,
		Parameters: parameters,
	}, nil
}

func toRulesetResource(ruleset domain.Ruleset) *rulesetResource {
	return &rulesetResource{
		ID:          ruleset.ID,
		Code:        ruleset.Code,
		Name:        ruleset.Name,
		Description: ruleset.Description,
		CreatedAt:   ruleset.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   ruleset.UpdatedAt.UTC().Format(time.RFC3339),
		Modality:    &modalityRef{ID: ruleset.ModalityID},
	}
}

func toRulesetResources(rulesets []domain.Ruleset) []*rulesetResource {
	resources := make([]*rulesetResource, 0, len(rulesets))
	for _, ruleset := range rulesets {
		resources = append(resources, toRulesetResource(ruleset))
	}
	return resources
}

func toVersionResource(version domain.Version) *versionResource {
	values := make([]*capabilityValue, 0, len(version.Capabilities))
	for _, value := range version.Capabilities {
		values = append(values, toCapabilityValue(value))
	}
	publishedAt := ""
	if version.PublishedAt != nil {
		publishedAt = version.PublishedAt.UTC().Format(time.RFC3339)
	}
	return &versionResource{
		ID:           version.ID,
		Revision:     version.Revision,
		State:        version.State,
		Version:      version.Version,
		CreatedBy:    version.CreatedBy,
		PublishedBy:  version.PublishedBy,
		PublishedAt:  publishedAt,
		Capabilities: values,
		CreatedAt:    version.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    version.UpdatedAt.UTC().Format(time.RFC3339),
		Ruleset:      &rulesetRef{ID: version.RulesetID},
	}
}

func toCapabilityValue(value domain.CapabilityValue) *capabilityValue {
	parameters := value.Parameters
	if parameters == nil {
		parameters = map[string]any{}
	}
	return &capabilityValue{Code: value.Code, Version: value.Version, Parameters: parameters}
}

func toVersionResources(versions []domain.Version) []*versionResource {
	resources := make([]*versionResource, 0, len(versions))
	for _, version := range versions {
		resources = append(resources, toVersionResource(version))
	}
	return resources
}

func toCapabilityResource(definition capability.Definition) *capabilityResource {
	parameters := make([]parameter, 0, len(definition.Parameters))
	for _, param := range definition.Parameters {
		parameters = append(parameters, parameter{
			Name:     param.Name,
			Type:     string(param.Type),
			Required: param.Required,
		})
	}
	return &capabilityResource{
		ID:          capabilityID(definition),
		Version:     definition.Version,
		Name:        definition.Name,
		Description: definition.Description,
		Parameters:  parameters,
	}
}

func toCapabilityResources(definitions []capability.Definition) []*capabilityResource {
	resources := make([]*capabilityResource, 0, len(definitions))
	for _, definition := range definitions {
		resources = append(resources, toCapabilityResource(definition))
	}
	return resources
}

// capabilityID identifies one registry definition. Codes may have several
// versions; the code and version together are the unique id.
func capabilityID(definition capability.Definition) string {
	return definition.Code + "@v" + strconv.Itoa(definition.Version)
}

// toTransitionResource identifies an audit record by its audit row id,
// unique per transition and stable across reads.
func toTransitionResource(record domain.TransitionRecord) *transitionResource {
	return &transitionResource{
		ID:        strconv.FormatInt(record.ID, 10),
		From:      record.From,
		To:        record.To,
		Event:     record.Event,
		Actor:     record.Actor,
		CreatedAt: record.At.UTC().Format(time.RFC3339),
		Version:   &versionRef{ID: record.VersionID},
	}
}

func toTransitionResources(records []domain.TransitionRecord) []*transitionResource {
	resources := make([]*transitionResource, 0, len(records))
	for _, record := range records {
		resources = append(resources, toTransitionResource(record))
	}
	return resources
}

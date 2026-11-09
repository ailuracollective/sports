package adapter

import (
	"encoding/json"
	"fmt"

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

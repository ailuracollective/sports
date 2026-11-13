// Package adapter implements the competition HTTP and persistence adapters.
package adapter

// seasonResource is the JSON:API representation of a season.
type seasonResource struct {
	ID               string `jsonapi:"primary,seasons"`
	Name             string `jsonapi:"attribute" json:"name"`
	AgeReferenceDate string `jsonapi:"attribute" json:"age_reference_date"`
	StartDate        string `jsonapi:"attribute" json:"start_date"`
	EndDate          string `jsonapi:"attribute" json:"end_date"`
	JuvenileMaxAge   *int   `jsonapi:"attribute" json:"juvenile_max_age"`
	CreatedAt        string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt        string `jsonapi:"attribute" json:"updated_at"`
}

// championshipResource is the JSON:API representation of a championship.
type championshipResource struct {
	ID                string     `jsonapi:"primary,championships"`
	Name              string     `jsonapi:"attribute" json:"name"`
	CompetitionsCount int        `jsonapi:"attribute" json:"competitions_count"`
	CreatedAt         string     `jsonapi:"attribute" json:"created_at"`
	UpdatedAt         string     `jsonapi:"attribute" json:"updated_at"`
	Season            *seasonRef `jsonapi:"relationship" json:"season"`
}

// competitionResource is the JSON:API representation of a competition.
type competitionResource struct {
	ID               string           `jsonapi:"primary,competitions"`
	Name             string           `jsonapi:"attribute" json:"name"`
	ModalityID       string           `jsonapi:"attribute" json:"modality_id"`
	ModalityName     string           `jsonapi:"attribute" json:"modality_name"`
	RulesetVersionID string           `jsonapi:"attribute" json:"ruleset_version_id"`
	RulesetCode      string           `jsonapi:"attribute" json:"ruleset_code"`
	RulesetRevision  int              `jsonapi:"attribute" json:"ruleset_revision"`
	RulesetState     string           `jsonapi:"attribute" json:"ruleset_state"`
	Policy           string           `jsonapi:"attribute" json:"policy"`
	CreatedAt        string           `jsonapi:"attribute" json:"created_at"`
	UpdatedAt        string           `jsonapi:"attribute" json:"updated_at"`
	Championship     *championshipRef `jsonapi:"relationship" json:"championship"`
}

type seasonRef struct {
	ID string `jsonapi:"primary,seasons"`
}
type championshipRef struct {
	ID string `jsonapi:"primary,championships"`
}

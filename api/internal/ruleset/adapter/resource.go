package adapter

// rulesetResource is the JSON:API representation of a regulation identity.
type rulesetResource struct {
	ID          string       `jsonapi:"primary,rulesets"`
	Code        string       `jsonapi:"attribute" json:"code"`
	Name        string       `jsonapi:"attribute" json:"name"`
	Description string       `jsonapi:"attribute" json:"description"`
	CreatedAt   string       `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string       `jsonapi:"attribute" json:"updated_at"`
	Modality    *modalityRef `jsonapi:"relationship" json:"modality"`
}

// modalityRef is the identifier of a ruleset's parent modality.
type modalityRef struct {
	ID string `jsonapi:"primary,modalities"`
}

// versionResource is the JSON:API representation of one ruleset revision.
// Capabilities are embedded attributes, not separate resources: the
// capability code and version identify the code-owned definition.
type versionResource struct {
	ID           string             `jsonapi:"primary,ruleset-versions"`
	Revision     int                `jsonapi:"attribute" json:"revision"`
	State        string             `jsonapi:"attribute" json:"state"`
	Version      int                `jsonapi:"attribute" json:"version"`
	CreatedBy    string             `jsonapi:"attribute" json:"created_by"`
	PublishedBy  string             `jsonapi:"attribute" json:"published_by"`
	PublishedAt  string             `jsonapi:"attribute" json:"published_at"`
	Capabilities []*capabilityValue `jsonapi:"attribute" json:"capabilities"`
	CreatedAt    string             `jsonapi:"attribute" json:"created_at"`
	UpdatedAt    string             `jsonapi:"attribute" json:"updated_at"`
	Ruleset      *rulesetRef        `jsonapi:"relationship" json:"ruleset"`
}

// capabilityValue is one embedded capability parameter snapshot.
type capabilityValue struct {
	Code       string         `json:"code"`
	Version    int            `json:"version"`
	Parameters map[string]any `json:"parameters"`
}

// rulesetRef is the identifier of a revision's parent ruleset.
type rulesetRef struct {
	ID string `jsonapi:"primary,rulesets"`
}

// capabilityResource is one code-owned capability definition.
type capabilityResource struct {
	ID          string      `jsonapi:"primary,capabilities"`
	Version     int         `jsonapi:"attribute" json:"version"`
	Name        string      `jsonapi:"attribute" json:"name"`
	Description string      `jsonapi:"attribute" json:"description"`
	Parameters  []parameter `jsonapi:"attribute" json:"parameters"`
}

// parameter is one entry of a capability's parameter schema.
type parameter struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// transitionResource is one lifecycle audit entry of a revision.
type transitionResource struct {
	ID        string      `jsonapi:"primary,ruleset-transitions"`
	From      string      `jsonapi:"attribute" json:"from_state"`
	To        string      `jsonapi:"attribute" json:"to_state"`
	Event     string      `jsonapi:"attribute" json:"event"`
	Actor     string      `jsonapi:"attribute" json:"actor"`
	CreatedAt string      `jsonapi:"attribute" json:"created_at"`
	Version   *versionRef `jsonapi:"relationship" json:"version"`
}

// versionRef is the identifier of a transition's revision.
type versionRef struct {
	ID string `jsonapi:"primary,ruleset-versions"`
}

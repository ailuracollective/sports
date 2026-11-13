package adapter

// neighborhoodResource is the JSON:API representation of a neighborhood.
type neighborhoodResource struct {
	ID          string `jsonapi:"primary,neighborhoods"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
	CreatedAt   string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string `jsonapi:"attribute" json:"updated_at"`
}

// institutionResource is the JSON:API representation of an institution. The
// neighborhood relationship is null when the institution has none.
type institutionResource struct {
	ID           string           `jsonapi:"primary,institutions"`
	Name         string           `jsonapi:"attribute" json:"name"`
	Description  string           `jsonapi:"attribute" json:"description"`
	Active       bool             `jsonapi:"attribute" json:"active"`
	CreatedAt    string           `jsonapi:"attribute" json:"created_at"`
	UpdatedAt    string           `jsonapi:"attribute" json:"updated_at"`
	Neighborhood *neighborhoodRef `jsonapi:"relationship" json:"neighborhood"`
}

// teamResource is the JSON:API representation of a team. The owning
// institution is always present; a team has no direct neighborhood.
type teamResource struct {
	ID             string          `jsonapi:"primary,teams"`
	Name           string          `jsonapi:"attribute" json:"name"`
	Description    string          `jsonapi:"attribute" json:"description"`
	Active         bool            `jsonapi:"attribute" json:"active"`
	CrestUpdatedAt string          `jsonapi:"attribute" json:"crest_updated_at"`
	CrestURL       string          `jsonapi:"attribute" json:"crest_url"`
	CreatedAt      string          `jsonapi:"attribute" json:"created_at"`
	UpdatedAt      string          `jsonapi:"attribute" json:"updated_at"`
	Institution    *institutionRef `jsonapi:"relationship" json:"institution"`
}

// teamSummaryResource adds the owning institution's name and the current
// roster size for global lists. The relationship keeps the id addressable.
type teamSummaryResource struct {
	ID              string          `jsonapi:"primary,teams"`
	Name            string          `jsonapi:"attribute" json:"name"`
	Description     string          `jsonapi:"attribute" json:"description"`
	Active          bool            `jsonapi:"attribute" json:"active"`
	CrestUpdatedAt  string          `jsonapi:"attribute" json:"crest_updated_at"`
	CrestURL        string          `jsonapi:"attribute" json:"crest_url"`
	InstitutionName string          `jsonapi:"attribute" json:"institution_name"`
	AthletesCount   int             `jsonapi:"attribute" json:"athletes_count"`
	CreatedAt       string          `jsonapi:"attribute" json:"created_at"`
	UpdatedAt       string          `jsonapi:"attribute" json:"updated_at"`
	Institution     *institutionRef `jsonapi:"relationship" json:"institution"`
}

// institutionRef is the identifier of a team's owning institution.
type institutionRef struct {
	ID string `jsonapi:"primary,institutions"`
}

// neighborhoodRef is the identifier of an institution's neighborhood.
type neighborhoodRef struct {
	ID string `jsonapi:"primary,neighborhoods"`
}

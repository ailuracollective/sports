package adapter

// athleteResource is the JSON:API representation of an athlete.
type athleteResource struct {
	ID             string `jsonapi:"primary,athletes"`
	Name           string `jsonapi:"attribute" json:"name"`
	DocumentNumber string `jsonapi:"attribute" json:"document_number"`
	Foreigner      bool   `jsonapi:"attribute" json:"foreigner"`
	BirthDate      string `jsonapi:"attribute" json:"birth_date"`
	CreatedAt      string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt      string `jsonapi:"attribute" json:"updated_at"`
}

// affiliationResource is the JSON:API representation of an affiliation
// period. An open period has a null end date.
type affiliationResource struct {
	ID          string          `jsonapi:"primary,affiliations"`
	StartDate   string          `jsonapi:"attribute" json:"start_date"`
	EndDate     *string         `jsonapi:"attribute" json:"end_date"`
	CreatedAt   string          `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string          `jsonapi:"attribute" json:"updated_at"`
	Athlete     *athleteRef     `jsonapi:"relationship" json:"athlete"`
	Institution *institutionRef `jsonapi:"relationship" json:"institution"`
}

// athleteRef is the identifier of the athlete owning an affiliation period.
type athleteRef struct {
	ID string `jsonapi:"primary,athletes"`
}

// institutionRef is the identifier of an affiliation period's institution.
type institutionRef struct {
	ID string `jsonapi:"primary,institutions"`
}

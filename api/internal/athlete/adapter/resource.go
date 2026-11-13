package adapter

// athleteResource is the JSON:API representation of an athlete.
type athleteResource struct {
	ID             string `jsonapi:"primary,athletes"`
	FirstName      string `jsonapi:"attribute" json:"first_name"`
	LastName       string `jsonapi:"attribute" json:"last_name"`
	Name           string `jsonapi:"attribute" json:"name"`
	DocumentNumber string `jsonapi:"attribute" json:"document_number"`
	Foreigner      bool   `jsonapi:"attribute" json:"foreigner"`
	BirthDate      string `jsonapi:"attribute" json:"birth_date"`
	PhotoUpdatedAt string `jsonapi:"attribute" json:"photo_updated_at"`
	PhotoURL       string `jsonapi:"attribute" json:"photo_url"`
	CreatedAt      string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt      string `jsonapi:"attribute" json:"updated_at"`
}

// athleteSummaryResource adds the names of the current institution and team
// for the global athlete list. The relationships keep the ids addressable.
type athleteSummaryResource struct {
	ID              string          `jsonapi:"primary,athletes"`
	FirstName       string          `jsonapi:"attribute" json:"first_name"`
	LastName        string          `jsonapi:"attribute" json:"last_name"`
	Name            string          `jsonapi:"attribute" json:"name"`
	DocumentNumber  string          `jsonapi:"attribute" json:"document_number"`
	Foreigner       bool            `jsonapi:"attribute" json:"foreigner"`
	BirthDate       string          `jsonapi:"attribute" json:"birth_date"`
	PhotoUpdatedAt  string          `jsonapi:"attribute" json:"photo_updated_at"`
	PhotoURL        string          `jsonapi:"attribute" json:"photo_url"`
	InstitutionID   string          `jsonapi:"attribute" json:"institution_id"`
	InstitutionName string          `jsonapi:"attribute" json:"institution_name"`
	TeamID          string          `jsonapi:"attribute" json:"team_id"`
	TeamName        string          `jsonapi:"attribute" json:"team_name"`
	CreatedAt       string          `jsonapi:"attribute" json:"created_at"`
	UpdatedAt       string          `jsonapi:"attribute" json:"updated_at"`
	Institution     *institutionRef `jsonapi:"relationship" json:"institution"`
	Team            *teamRef        `jsonapi:"relationship" json:"team"`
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

// teamRef is the identifier of an athlete's current team.
type teamRef struct {
	ID string `jsonapi:"primary,teams"`
}

package adapter

// disciplineResource is the JSON:API representation of a catalog entry.
type disciplineResource struct {
	ID          string `jsonapi:"primary,disciplines"`
	Code        string `jsonapi:"attribute" json:"code"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
	Source      string `jsonapi:"attribute" json:"source"`
	Active      bool   `jsonapi:"attribute" json:"active"`
	CreatedAt   string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string `jsonapi:"attribute" json:"updated_at"`
}

// modalityResource is the JSON:API representation of a modality.
type modalityResource struct {
	ID          string         `jsonapi:"primary,modalities"`
	Code        string         `jsonapi:"attribute" json:"code"`
	Name        string         `jsonapi:"attribute" json:"name"`
	Description string         `jsonapi:"attribute" json:"description"`
	Source      string         `jsonapi:"attribute" json:"source"`
	Active      bool           `jsonapi:"attribute" json:"active"`
	CreatedAt   string         `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string         `jsonapi:"attribute" json:"updated_at"`
	Discipline  *disciplineRef `jsonapi:"relationship" json:"discipline"`
}

// disciplineRef is the identifier of a modality's parent discipline.
type disciplineRef struct {
	ID string `jsonapi:"primary,disciplines"`
}

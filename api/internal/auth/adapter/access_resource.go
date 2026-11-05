package adapter

// permissionResource is the JSON:API representation of a permission.
type permissionResource struct {
	ID          string `jsonapi:"primary,permissions"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
	CreatedAt   string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string `jsonapi:"attribute" json:"updated_at"`
}

// roleResource is the JSON:API representation of a role.
type roleResource struct {
	ID          string `jsonapi:"primary,roles"`
	Name        string `jsonapi:"attribute" json:"name"`
	Description string `jsonapi:"attribute" json:"description"`
	CreatedAt   string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt   string `jsonapi:"attribute" json:"updated_at"`
}

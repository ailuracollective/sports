package adapter

// userResource is the JSON:API representation of an account. The password hash
// is deliberately absent.
type userResource struct {
	ID        string `jsonapi:"primary,users"`
	Email     string `jsonapi:"attribute" json:"email"`
	Name      string `jsonapi:"attribute" json:"name"`
	CreatedAt string `jsonapi:"attribute" json:"created_at"`
	UpdatedAt string `jsonapi:"attribute" json:"updated_at"`
}

// tokenResource is the JSON:API representation of an issued access token.
type tokenResource struct {
	ID          string `jsonapi:"primary,tokens"`
	AccessToken string `jsonapi:"attribute" json:"access_token"`
	TokenType   string `jsonapi:"attribute" json:"token_type"`
	ExpiresIn   int    `jsonapi:"attribute" json:"expires_in"`
	ExpiresAt   string `jsonapi:"attribute" json:"expires_at"`
}

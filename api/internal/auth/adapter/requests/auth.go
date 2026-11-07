// Package requests defines the HTTP request schemas for the auth vertical and
// their normalization rules. Handlers bind these types; validation rules stay
// in their binding tags.
package requests

import "github.com/ailuracollective/sports/api/internal/auth/domain"

// RegisterRequest is the JSON:API document that creates an account. The id is
// optional; when present it must be a UUID.
type RegisterRequest struct {
	ID       string `jsonapi:"primary,users" json:"id" binding:"clientid"`
	Email    string `jsonapi:"attribute" json:"email" binding:"required,max=254,email"`
	Name     string `jsonapi:"attribute" json:"name" binding:"required,max=120"`
	Password string `jsonapi:"attribute" json:"password" binding:"required,minbytes=8,maxbytes=72"`
}

// NormalizeRequest trims and lowercases the fields before validation.
func (r *RegisterRequest) NormalizeRequest() {
	r.Email = domain.NormalizeEmail(r.Email)
	r.Name = domain.NormalizeName(r.Name)
}

// LoginRequest is the JSON:API document that exchanges credentials for an
// access token and a refreshable session. Credential presence and format stay
// in the use case: every failure must return the same 401 to avoid account
// enumeration, so this request carries no structural tags.
type LoginRequest struct {
	ID       string `jsonapi:"primary,sessions" json:"id"`
	Email    string `jsonapi:"attribute" json:"email"`
	Password string `jsonapi:"attribute" json:"password"`
}

// NormalizeRequest normalizes the email used for the per-account rate limit.
func (r *LoginRequest) NormalizeRequest() {
	r.Email = domain.NormalizeEmail(r.Email)
}

// RefreshRequest is the JSON:API document that rotates a refresh token.
type RefreshRequest struct {
	ID           string `jsonapi:"primary,sessions" json:"id"`
	RefreshToken string `jsonapi:"attribute" json:"refresh_token" binding:"required"`
}

// ForgotPasswordRequest asks for a password reset email.
type ForgotPasswordRequest struct {
	ID    string `jsonapi:"primary,password-resets" json:"id"`
	Email string `jsonapi:"attribute" json:"email" binding:"required,max=254,email"`
}

// NormalizeRequest trims and lowercases the address before validation.
func (r *ForgotPasswordRequest) NormalizeRequest() {
	r.Email = domain.NormalizeEmail(r.Email)
}

// ResetPasswordRequest exchanges a reset token for a new password. Token
// presence stays in the use case: a missing or invalid token is the same
// application-level invalid_reset_token response.
type ResetPasswordRequest struct {
	ID       string `jsonapi:"primary,password-resets" json:"id"`
	Token    string `jsonapi:"attribute" json:"token"`
	Password string `jsonapi:"attribute" json:"password" binding:"required,minbytes=8,maxbytes=72"`
}

// ChangePasswordRequest replaces the password of the authenticated account.
type ChangePasswordRequest struct {
	ID              string `jsonapi:"primary,password-changes" json:"id"`
	CurrentPassword string `jsonapi:"attribute" json:"current_password" binding:"required"`
	NewPassword     string `jsonapi:"attribute" json:"new_password" binding:"required,minbytes=8,maxbytes=72"`
}

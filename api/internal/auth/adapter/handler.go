package adapter

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves the authentication HTTP endpoints.
type Handler struct {
	register  *usecase.Register
	login     *usecase.Login
	refresh   *usecase.Refresh
	getUser   *usecase.GetUser
	logout    *usecase.Logout
	forgot    *usecase.RequestPasswordReset
	reset     *usecase.ResetPassword
	change    *usecase.ChangePassword
	listUsers *usecase.ListUsers
	limiter   *web.Limiter
}

// Dependencies are the use cases and helpers behind the HTTP handlers.
type Dependencies struct {
	Register  *usecase.Register
	Login     *usecase.Login
	Refresh   *usecase.Refresh
	GetUser   *usecase.GetUser
	Logout    *usecase.Logout
	Forgot    *usecase.RequestPasswordReset
	Reset     *usecase.ResetPassword
	Change    *usecase.ChangePassword
	ListUsers *usecase.ListUsers
	// Limiter caps attempts per email; nil disables that extra check.
	Limiter *web.Limiter
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		register:  deps.Register,
		login:     deps.Login,
		refresh:   deps.Refresh,
		getUser:   deps.GetUser,
		logout:    deps.Logout,
		forgot:    deps.Forgot,
		reset:     deps.Reset,
		change:    deps.Change,
		listUsers: deps.ListUsers,
		limiter:   deps.Limiter,
	}
}

// registerRequest is the JSON:API document that creates an account. The id is
// optional; when present it must be a UUID.
type registerRequest struct {
	ID       string `jsonapi:"primary,users"`
	Email    string `jsonapi:"attribute" json:"email"`
	Name     string `jsonapi:"attribute" json:"name"`
	Password string `jsonapi:"attribute" json:"password"`
}

// loginRequest is the JSON:API document that exchanges credentials for an
// access token and a refreshable session.
type loginRequest struct {
	ID       string `jsonapi:"primary,sessions"`
	Email    string `jsonapi:"attribute" json:"email"`
	Password string `jsonapi:"attribute" json:"password"`
}

// refreshRequest is the JSON:API document that rotates a refresh token.
type refreshRequest struct {
	ID           string `jsonapi:"primary,sessions"`
	RefreshToken string `jsonapi:"attribute" json:"refresh_token"`
}

// forgotPasswordRequest asks for a password reset email.
type forgotPasswordRequest struct {
	ID    string `jsonapi:"primary,password-resets"`
	Email string `jsonapi:"attribute" json:"email"`
}

// resetPasswordRequest exchanges a reset token for a new password.
type resetPasswordRequest struct {
	ID       string `jsonapi:"primary,password-resets"`
	Token    string `jsonapi:"attribute" json:"token"`
	Password string `jsonapi:"attribute" json:"password"`
}

// changePasswordRequest replaces the password of the authenticated account.
type changePasswordRequest struct {
	ID              string `jsonapi:"primary,password-changes"`
	CurrentPassword string `jsonapi:"attribute" json:"current_password"`
	NewPassword     string `jsonapi:"attribute" json:"new_password"`
}

// Register handles POST /api/auth/register.
func (h *Handler) Register(c *gin.Context) {
	var document registerRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if !web.CheckClientID(c, document.ID) {
		return
	}

	user, err := h.register.Execute(c.Request.Context(), document.ID, document.Email, document.Name, document.Password)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusCreated, toUserResource(user))
}

// Login handles POST /api/auth/login.
func (h *Handler) Login(c *gin.Context) {
	// RFC 6749 §5.1: a token response must not be stored by caches.
	c.Header("Cache-Control", "no-store")

	var document loginRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}

	// Limit attempts per account as well as per address. This key is derived
	// from the submitted email, not from a proxy header, so it also protects
	// an account when client addresses are spoofed.
	if h.limiter != nil {
		if allowed, retryAfter := h.limiter.Allow("email:" + domain.NormalizeEmail(document.Email)); !allowed {
			web.TooManyRequests(c, retryAfter)
			return
		}
	}

	pair, err := h.login.Execute(c.Request.Context(), document.Email, document.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			web.Error(c, http.StatusUnauthorized, "Invalid email or password.", "invalid_credentials")
			return
		}
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toTokenResource(pair))
}

// Refresh handles POST /api/auth/refresh.
func (h *Handler) Refresh(c *gin.Context) {
	// RFC 6749 §5.1: a token response must not be stored by caches.
	c.Header("Cache-Control", "no-store")

	var document refreshRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}
	if document.RefreshToken == "" {
		web.FieldError(c, "refresh_token", "is required", nil)
		return
	}

	pair, err := h.refresh.Execute(c.Request.Context(), document.RefreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) {
			web.Error(c, http.StatusUnauthorized, "Invalid or expired refresh token.", "invalid_refresh_token")
			return
		}
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toTokenResource(pair))
}

// Me handles GET /api/auth/me for the authenticated subject.
func (h *Handler) Me(c *gin.Context) {
	subject, ok := web.SubjectFrom(c)
	if !ok {
		web.Error(c, http.StatusUnauthorized, "A Bearer access token is required.", "unauthorized")
		return
	}

	user, err := h.getUser.Execute(c.Request.Context(), subject.ID)
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toUserResource(user))
}

// ListUsers handles GET /api/admin/users. Only the admin policy reaches it, so
// the handler itself does not repeat the role check.
func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.listUsers.Execute(c.Request.Context())
	if err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toUserResources(users))
}

// Logout handles POST /api/auth/logout. The token was already validated by
// RequireAuth, which stored its id and expiry in the subject.
func (h *Handler) Logout(c *gin.Context) {
	subject, ok := web.SubjectFrom(c)
	if !ok {
		web.Error(c, http.StatusUnauthorized, "A Bearer access token is required.", "unauthorized")
		return
	}

	if err := h.logout.Execute(c.Request.Context(), subject.TokenID, subject.SessionID, subject.ID, subject.ExpiresAt); err != nil {
		web.ServiceError(c, err, nil)
		return
	}
	c.Status(http.StatusNoContent)
}

// ForgotPassword handles POST /api/auth/password/forgot. It answers 204 for
// every valid address, whether the account exists or the email could be sent,
// so the endpoint cannot be used to enumerate accounts. Internal failures are
// logged instead of returned.
func (h *Handler) ForgotPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var document forgotPasswordRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}

	// A second budget keyed by the submitted address limits reset emails sent
	// to one account even when client addresses are spoofed.
	if h.limiter != nil {
		if allowed, retryAfter := h.limiter.Allow("password-reset:" + domain.NormalizeEmail(document.Email)); !allowed {
			web.TooManyRequests(c, retryAfter)
			return
		}
	}

	if err := h.forgot.Execute(c.Request.Context(), document.Email); err != nil {
		var invalid *apperr.ValidationError
		if errors.As(err, &invalid) {
			web.ServiceError(c, err, nil)
			return
		}
		log.Error().Err(err).Msg("api: password reset request")
	}
	c.Status(http.StatusNoContent)
}

// ResetPassword handles POST /api/auth/password/reset.
func (h *Handler) ResetPassword(c *gin.Context) {
	c.Header("Cache-Control", "no-store")

	var document resetPasswordRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}

	err := h.reset.Execute(c.Request.Context(), document.Token, document.Password)
	switch {
	case errors.Is(err, domain.ErrInvalidResetToken):
		web.Error(c, http.StatusBadRequest, "The reset token is invalid or has expired.", "invalid_reset_token")
	case err != nil:
		web.ServiceError(c, err, nil)
	default:
		c.Status(http.StatusNoContent)
	}
}

// ChangePassword handles POST /api/auth/password/change for the authenticated
// account. Success ends every session, so the client must log in again.
func (h *Handler) ChangePassword(c *gin.Context) {
	subject, ok := web.SubjectFrom(c)
	if !ok {
		web.Error(c, http.StatusUnauthorized, "A Bearer access token is required.", "unauthorized")
		return
	}

	var document changePasswordRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}

	err := h.change.Execute(c.Request.Context(), subject.ID, subject.TokenID, subject.ExpiresAt,
		document.CurrentPassword, document.NewPassword)
	switch {
	case errors.Is(err, domain.ErrInvalidCurrentPassword):
		web.Error(c, http.StatusBadRequest, "The current password is incorrect.", "invalid_current_password")
	case err != nil:
		web.ServiceError(c, err, nil)
	default:
		c.Status(http.StatusNoContent)
	}
}

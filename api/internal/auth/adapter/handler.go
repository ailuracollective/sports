package adapter

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Handler serves the authentication HTTP endpoints.
type Handler struct {
	register *usecase.Register
	login    *usecase.Login
	getUser  *usecase.GetUser
}

// NewHandler wires the HTTP handlers with their use cases.
func NewHandler(register *usecase.Register, login *usecase.Login, getUser *usecase.GetUser) *Handler {
	return &Handler{register: register, login: login, getUser: getUser}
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
// access token.
type loginRequest struct {
	ID       string `jsonapi:"primary,sessions"`
	Email    string `jsonapi:"attribute" json:"email"`
	Password string `jsonapi:"attribute" json:"password"`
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
	var document loginRequest
	if err := web.Decode(c, &document); err != nil {
		web.DecodeError(c, err)
		return
	}

	token, err := h.login.Execute(c.Request.Context(), document.Email, document.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			web.Error(c, http.StatusUnauthorized, "Invalid email or password.", "invalid_credentials")
			return
		}
		web.ServiceError(c, err, nil)
		return
	}
	web.JSONAPI(c, http.StatusOK, toTokenResource(token))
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

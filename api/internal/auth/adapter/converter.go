package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/mapping"
)

func toUserModel(user domain.User) userModel {
	return userModel{
		ID:           user.ID,
		Email:        user.Email,
		Name:         user.Name,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

func toUserDomain(model userModel) domain.User {
	return domain.User{
		ID:           model.ID,
		Email:        model.Email,
		Name:         model.Name,
		PasswordHash: model.PasswordHash,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
	}
}

func toUserResource(user domain.User) *userResource {
	return &userResource{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: mapping.TimeRFC3339(user.CreatedAt),
		UpdatedAt: mapping.TimeRFC3339(user.UpdatedAt),
	}
}

func toTokenResource(token usecase.Token) *tokenResource {
	expiresIn := int(token.ExpiresIn / time.Second)
	return &tokenResource{
		ID:          token.ID,
		AccessToken: token.Value,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
		ExpiresAt:   mapping.TimeRFC3339(token.ExpiresAt),
	}
}

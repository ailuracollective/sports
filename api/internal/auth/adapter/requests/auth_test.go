package requests

import (
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

func TestRegisterRequestNormalizesBeforeValidation(t *testing.T) {
	request := RegisterRequest{
		Email:    "  ADA@Example.COM ",
		Name:     " Ada Lovelace ",
		Password: "supersecret",
	}
	request.NormalizeRequest()

	if got, want := request.Email, "ada@example.com"; got != want {
		t.Errorf("Email = %q, want %q", got, want)
	}
	if got, want := request.Name, "Ada Lovelace"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if err := web.ValidateStruct(request); err != nil {
		t.Fatalf("ValidateStruct() error = %v", err)
	}
}

func TestAuthRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{
			name:    "register requires fields",
			value:   RegisterRequest{},
			wantErr: true,
		},
		{
			name:  "valid register",
			value: RegisterRequest{Email: "ada@example.com", Name: "Ada", Password: "supersecret"},
		},
		{
			name:    "register password byte maximum",
			value:   RegisterRequest{Email: "ada@example.com", Name: "Ada", Password: strings.Repeat("ñ", 37)},
			wantErr: true,
		},
		{
			name:    "refresh token is required",
			value:   RefreshRequest{},
			wantErr: true,
		},
		{
			name:    "forgot email format",
			value:   ForgotPasswordRequest{Email: "nope"},
			wantErr: true,
		},
		{
			name:    "reset weak password",
			value:   ResetPasswordRequest{Token: "token", Password: "short"},
			wantErr: true,
		},
		{
			name:  "reset missing token stays application-level",
			value: ResetPasswordRequest{Password: "brandnewsecret"},
		},
		{
			name:    "change requires current password",
			value:   ChangePasswordRequest{NewPassword: "brandnewsecret"},
			wantErr: true,
		},
		{
			name:  "login has no structural rules",
			value: LoginRequest{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := web.ValidateStruct(tt.value)
			if tt.wantErr && err == nil {
				t.Fatal("ValidateStruct() error = nil, want an error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateStruct() error = %v", err)
			}
		})
	}
}

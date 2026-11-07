package requests

import (
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

func TestAccessNameRule(t *testing.T) {
	type request struct {
		Name string `json:"name" binding:"accessname"`
	}

	for _, name := range []string{"reports.read", "users-list", "a_b", "a1.b2-c3"} {
		if err := web.ValidateStruct(request{Name: name}); err != nil {
			t.Errorf("ValidateStruct(%q) error = %v", name, err)
		}
	}
	for _, name := range []string{"", "1bad", "UPPER", "bad..dot", "-bad", "bad?name"} {
		if err := web.ValidateStruct(request{Name: name}); err == nil {
			t.Errorf("ValidateStruct(%q) error = nil, want an error", name)
		}
	}
}

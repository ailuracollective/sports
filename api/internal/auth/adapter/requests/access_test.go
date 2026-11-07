package requests

import (
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

const testUUID = "0195c0de-0000-7000-8000-000000000001"

func TestAccessRequestNormalization(t *testing.T) {
	permission := CreatePermissionRequest{
		Name:        "  Reports.Read ",
		Description: "  Read reports  ",
	}
	permission.NormalizeRequest()
	if got, want := permission.Name, "reports.read"; got != want {
		t.Errorf("permission Name = %q, want %q", got, want)
	}
	if got, want := permission.Description, "Read reports"; got != want {
		t.Errorf("permission Description = %q, want %q", got, want)
	}

	role := CreateRoleRequest{Name: "  Support.Team "}
	role.NormalizeRequest()
	if got, want := role.Name, "support.team"; got != want {
		t.Errorf("role Name = %q, want %q", got, want)
	}
}

func TestAccessRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		wantErr bool
	}{
		{
			name:    "create permission requires a name",
			value:   CreatePermissionRequest{},
			wantErr: true,
		},
		{
			name:  "create permission valid",
			value: CreatePermissionRequest{Name: "reports.read", Description: "Read reports"},
		},
		{
			name:    "create permission rejects malformed name",
			value:   CreatePermissionRequest{Name: "1bad"},
			wantErr: true,
		},
		{
			name:    "create permission rejects invalid client id",
			value:   CreatePermissionRequest{ID: "not-a-uuid", Name: "reports.read"},
			wantErr: true,
		},
		{
			name:  "update permission allows omitted attributes",
			value: UpdatePermissionRequest{ID: testUUID},
		},
		{
			name:    "update permission requires the document id",
			value:   UpdatePermissionRequest{Name: "reports.read"},
			wantErr: true,
		},
		{
			name:    "create role requires a name",
			value:   CreateRoleRequest{},
			wantErr: true,
		},
		{
			name:  "update role allows omitted attributes",
			value: UpdateRoleRequest{ID: testUUID},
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

package authz

import "testing"

func TestAuthorize(t *testing.T) {
	enforcer, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	tests := []struct {
		name   string
		role   string
		object string
		action string
		want   bool
	}{
		{
			name:   "user reads own account",
			role:   "user",
			object: "/api/auth/me",
			action: "GET",
			want:   true,
		},
		{
			name:   "user logs out",
			role:   "user",
			object: "/api/auth/logout",
			action: "POST",
			want:   true,
		},
		{
			name:   "user cannot list admin users",
			role:   "user",
			object: "/api/admin/users",
			action: "GET",
			want:   false,
		},
		{
			name:   "user cannot write admin routes",
			role:   "user",
			object: "/api/admin/users/1",
			action: "DELETE",
			want:   false,
		},
		{
			name:   "admin lists accounts",
			role:   "admin",
			object: "/api/admin/users",
			action: "GET",
			want:   true,
		},
		{
			name:   "admin inherits self-service routes",
			role:   "admin",
			object: "/api/auth/me",
			action: "GET",
			want:   true,
		},
		{
			name:   "admin cannot use a method outside the policy",
			role:   "admin",
			object: "/api/admin/users",
			action: "TRACE",
			want:   false,
		},
		{
			name:   "unknown role is denied",
			role:   "guest",
			object: "/api/auth/me",
			action: "GET",
			want:   false,
		},
		{
			name:   "empty role is denied",
			role:   "",
			object: "/api/auth/me",
			action: "GET",
			want:   false,
		},
		{
			name:   "path matching is not a prefix match",
			role:   "user",
			object: "/api/auth/me/extra",
			action: "GET",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := enforcer.Authorize(tt.role, tt.object, tt.action)
			if err != nil {
				t.Fatalf("Authorize() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Authorize(%q, %q, %q) = %v, want %v", tt.role, tt.object, tt.action, got, tt.want)
			}
		})
	}
}

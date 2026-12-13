package auth_test

import (
	"testing"

	"github.com/octarq-org/octarq/server/internal/auth"
)

func TestAuthzCharacterizationRoles(t *testing.T) {
	if auth.RoleMember != "member" {
		t.Fatalf("RoleMember mismatch: %q", auth.RoleMember)
	}
	if auth.RoleAdmin != "admin" {
		t.Fatalf("RoleAdmin mismatch: %q", auth.RoleAdmin)
	}
	if auth.RoleOwner != "owner" {
		t.Fatalf("RoleOwner mismatch: %q", auth.RoleOwner)
	}
}

func TestAuthzCharacterizationFailClosed(t *testing.T) {
	badRoles := []auth.Role{"", "root", "system", "anonymous", "null", "OWNER", "Admin"}
	for _, r := range badRoles {
		if auth.AtLeast(r, auth.RoleMember) {
			t.Fatalf("expected role %q to fail closed against RoleMember", r)
		}
		if auth.AtLeast(auth.RoleOwner, r) {
			t.Fatalf("expected RoleOwner against invalid min %q to fail closed", r)
		}
	}
}

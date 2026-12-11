package tokenclaims_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/allodium-co/contract/tokenclaims"
)

func TestRoles(t *testing.T) {
	want := []tokenclaims.Role{
		tokenclaims.RoleWorkspaceAdmin,
		tokenclaims.RoleWorkspaceViewer,
		tokenclaims.RoleComputeManager,
		tokenclaims.RoleComputeMonitor,
		tokenclaims.RoleComputeUser,
		tokenclaims.RoleSparkUser,
		tokenclaims.RoleCatalogAdmin,
	}
	got := tokenclaims.AllRoles()
	if !slices.Equal(got, want) {
		t.Fatalf("AllRoles() = %v, want %v", got, want)
	}

	got[0] = "mutated"
	if tokenclaims.AllRoles()[0] != tokenclaims.RoleWorkspaceAdmin {
		t.Fatal("mutating AllRoles() affected subsequent calls")
	}

	for _, role := range want {
		if !role.Valid() {
			t.Errorf("%q.Valid() = false, want true", role)
		}
		parsed, err := tokenclaims.ParseRole(role.String())
		if err != nil {
			t.Errorf("ParseRole(%q) unexpected error: %v", role, err)
		}
		if parsed != role {
			t.Errorf("ParseRole(%q) = %q, want %q", role, parsed, role)
		}
	}
}

func TestParseRoleRejectsUnknown(t *testing.T) {
	unknown := []string{
		"",
		" ",
		"workspace:admin ",
		" workspace:admin",
		"Workspace:Admin",
		"WORKSPACE:ADMIN",
		"workspace",
		"compute",
		"account:admin",
		"account:viewer",
		"platform_admin",
		"offline_access",
		"other_role",
		"catalog_admin",
	}
	for _, raw := range unknown {
		if tokenclaims.Role(raw).Valid() {
			t.Errorf("Role(%q).Valid() = true, want false", raw)
		}
		got, err := tokenclaims.ParseRole(raw)
		if !errors.Is(err, tokenclaims.ErrUnknownRole) {
			t.Errorf("ParseRole(%q) error = %v, want ErrUnknownRole", raw, err)
		}
		if got != "" {
			t.Errorf("ParseRole(%q) = %q, want empty", raw, got)
		}
	}
}

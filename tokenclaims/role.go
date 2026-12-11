package tokenclaims

import (
	"errors"
	"fmt"
)

type Role string

const (
	RoleWorkspaceAdmin  Role = "workspace:admin"
	RoleWorkspaceViewer Role = "workspace:viewer"
	RoleComputeManager  Role = "compute:manager"
	RoleComputeMonitor  Role = "compute:monitor"
	RoleComputeUser     Role = "compute:user"
	RoleSparkUser       Role = "spark:user"
	RoleCatalogAdmin    Role = "catalog:admin"
)

var ErrUnknownRole = errors.New("unknown data-plane role")

func AllRoles() []Role {
	return []Role{
		RoleWorkspaceAdmin,
		RoleWorkspaceViewer,
		RoleComputeManager,
		RoleComputeMonitor,
		RoleComputeUser,
		RoleSparkUser,
		RoleCatalogAdmin,
	}
}

func (r Role) Valid() bool {
	switch r {
	case RoleWorkspaceAdmin,
		RoleWorkspaceViewer,
		RoleComputeManager,
		RoleComputeMonitor,
		RoleComputeUser,
		RoleSparkUser,
		RoleCatalogAdmin:
		return true
	}
	return false
}

func (r Role) String() string {
	return string(r)
}

func ParseRole(s string) (Role, error) {
	r := Role(s)
	if !r.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownRole, s)
	}
	return r, nil
}

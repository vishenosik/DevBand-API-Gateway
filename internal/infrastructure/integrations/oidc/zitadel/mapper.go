// Package zitadel is the Zitadel identity-provider adapter:
// project role claims and public SPA settings.
package zitadel

import (
	"encoding/json"
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

// DevBand role keys assigned in Zitadel project roles (same names as Keycloak client roles).
const (
	RoleServicesViewer = "services.viewer"
	RoleServicesEditor = "services.editor"
	RoleAdmin          = "admin"
	RoleWikiViewer     = "wiki.viewer"
	RoleWikiEditor     = "wiki.editor"
	RoleDutyViewer     = "duty.viewer"
	RoleDutyEditor     = "duty.editor"
)

const (
	projectRolesClaim       = "urn:zitadel:iam:org:project:roles"
	projectRolesClaimPrefix = "urn:zitadel:iam:org:project:"
	projectRolesClaimSuffix = ":roles"
)

var rolesMapper = map[string]*rbac.Role{
	RoleServicesViewer: rbac.RoleServicesViewer,
	RoleServicesEditor: rbac.RoleServicesEditor,
	RoleAdmin:          rbac.RoleAdmin,
	RoleWikiViewer:     rbac.RoleWikiViewer,
	RoleWikiEditor:     rbac.RoleWikiEditor,
	RoleDutyViewer:     rbac.RoleDutyViewer,
	RoleDutyEditor:     rbac.RoleDutyEditor,
}

type projectRolesPayload map[string]json.RawMessage

// MapRoles reads Zitadel project-role claims from a verified access token.
// It accepts urn:zitadel:iam:org:project:roles (current project) and
// urn:zitadel:iam:org:project:{projectId}:roles (audience projects).
// Role keys are map keys; values (org/project metadata) are ignored.
func MapRoles(payload json.RawMessage, _ string) []*rbac.Role {
	if len(payload) == 0 {
		return nil
	}

	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil
	}

	collected := make(projectRolesPayload)
	found := false
	for key, value := range claims {
		if !isProjectRolesClaim(key) {
			continue
		}
		found = true
		var roles projectRolesPayload
		if err := json.Unmarshal(value, &roles); err != nil {
			continue
		}
		for name, meta := range roles {
			collected[name] = meta
		}
	}
	if !found {
		return nil
	}
	return mapRoleKeys(collected, rolesMapper)
}

func isProjectRolesClaim(key string) bool {
	if key == projectRolesClaim {
		return true
	}
	if !strings.HasPrefix(key, projectRolesClaimPrefix) || !strings.HasSuffix(key, projectRolesClaimSuffix) {
		return false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(key, projectRolesClaimPrefix), projectRolesClaimSuffix)
	return id != "" && !strings.Contains(id, ":")
}

func mapRoleKeys(raw projectRolesPayload, mapper map[string]*rbac.Role) []*rbac.Role {
	if len(raw) == 0 {
		return nil
	}
	roles := make([]*rbac.Role, 0, len(raw))
	for name := range raw {
		role, ok := mapper[name]
		if !ok || role == nil {
			continue
		}
		roles = append(roles, role)
	}
	return roles
}

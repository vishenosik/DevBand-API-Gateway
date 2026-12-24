// Package keycloak is the Keycloak identity-provider adapter:
// realm issuer URLs, resource_access role mapping, and public SPA settings.
package keycloak

import (
	"encoding/json"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

// Client-role identifiers on resource_access.<client_id>.roles.
const (
	RoleServicesViewer = "services.viewer"
	RoleServicesEditor = "services.editor"
	RoleAdmin          = "admin"
	RoleWikiViewer     = "wiki.viewer"
	RoleWikiEditor     = "wiki.editor"
	RoleDutyViewer     = "duty.viewer"
	RoleDutyEditor     = "duty.editor"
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

type clientAccess struct {
	Roles []string `json:"roles"`
}

type resourceAccessPayload struct {
	ResourceAccess map[string]clientAccess `json:"resource_access"`
}

// MapRoles reads resource_access.<client_id>.roles from a verified access token.
// realm_access, other clients, and groups are ignored. Unknown names are dropped.
func MapRoles(payload json.RawMessage, clientID string) []*rbac.Role {
	if len(payload) == 0 {
		return nil
	}
	var p resourceAccessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil
	}
	return mapRoles(p.ResourceAccess, clientID, rolesMapper)
}

func mapRoles(
	resourceAccess map[string]clientAccess,
	clientID string,
	mapper map[string]*rbac.Role,
) []*rbac.Role {
	if len(resourceAccess) == 0 {
		return nil
	}
	raw := resourceAccess[clientID].Roles
	roles := make([]*rbac.Role, 0, len(raw))
	for _, name := range raw {
		role, ok := mapper[name]
		if !ok || role == nil {
			continue
		}
		roles = append(roles, role)
	}
	return roles
}

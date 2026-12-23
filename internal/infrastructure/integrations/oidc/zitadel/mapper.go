// Package zitadel is the Zitadel identity-provider adapter:
// project role claims and public SPA settings.
package zitadel

import (
	"encoding/json"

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

type rolesEnvelope struct {
	ProjectRoles projectRolesPayload `json:"urn:zitadel:iam:org:project:roles"`
}

// MapRoles reads urn:zitadel:iam:org:project:roles from a verified access token.
// Role keys are map keys; values (org/project metadata) are ignored.
func MapRoles(payload json.RawMessage, _ string) []*rbac.Role {
	if len(payload) == 0 {
		return nil
	}
	var envelope rolesEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return nil
	}
	if len(envelope.ProjectRoles) == 0 {
		var flat projectRolesPayload
		if err := json.Unmarshal(payload, &flat); err != nil {
			return nil
		}
		return mapRoleKeys(flat, rolesMapper)
	}
	return mapRoleKeys(envelope.ProjectRoles, rolesMapper)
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

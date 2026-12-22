package keycloak

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

func TestClientRolesFromPayload(t *testing.T) {
	t.Parallel()

	const clientID = "devband"

	admin := rbac.NewRole("admin", nil)
	umaProtection := rbac.NewRole("uma_protection", nil)
	editor := rbac.NewRole("editor", nil)
	viewer := rbac.NewRole("viewer", nil)

	customMapper := map[string]*rbac.Role{
		"admin":          admin,
		"uma_protection": umaProtection,
		"editor":         editor,
		"viewer":         viewer,
	}

	tests := []struct {
		name   string
		raw    string
		mapper map[string]*rbac.Role
		want   []*rbac.Role
	}{
		{
			name:   "roles present",
			raw:    `{"azp":"devband","aud":"account","resource_access":{"devband":{"roles":["admin","uma_protection"]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{admin, umaProtection},
		},
		{
			name:   "missing resource_access",
			raw:    `{"azp":"devband","aud":"account"}`,
			mapper: customMapper,
			want:   nil,
		},
		{
			name:   "empty roles",
			raw:    `{"resource_access":{"devband":{"roles":[]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{},
		},
		{
			name:   "realm_access ignored",
			raw:    `{"resource_access":{"devband":{"roles":["editor"]}},"realm_access":{"roles":["admin"]}}`,
			mapper: customMapper,
			want:   []*rbac.Role{editor},
		},
		{
			name:   "other clients ignored",
			raw:    `{"resource_access":{"account":{"roles":["manage-account"]},"devband":{"roles":["viewer"]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{viewer},
		},
		{
			name:   "wrong client has no roles",
			raw:    `{"resource_access":{"account":{"roles":["admin"]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{},
		},
		{
			name:   "groups ignored",
			raw:    `{"groups":["/editors"],"resource_access":{"devband":{"roles":["editor"]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{editor},
		},
		{
			name:   "unknown names dropped by custom mapper",
			raw:    `{"resource_access":{"devband":{"roles":["editor","offline_access"]}}}`,
			mapper: customMapper,
			want:   []*rbac.Role{editor},
		},
		{
			name:   "production mapper drops unknown jwt roles",
			raw:    `{"resource_access":{"devband":{"roles":["viewer","offline_access","uma_protection"]}}}`,
			mapper: rolesMapper,
			want:   []*rbac.Role{},
		},
		{
			name:   "production mapper unknown-only is empty",
			raw:    `{"resource_access":{"devband":{"roles":["offline_access","uma_authorization"]}}}`,
			mapper: rolesMapper,
			want:   []*rbac.Role{},
		},
		{
			name:   "wiki roles mapped",
			raw:    `{"resource_access":{"devband":{"roles":["wiki.viewer","wiki.editor"]}}}`,
			mapper: rolesMapper,
			want:   []*rbac.Role{rbac.RoleWikiViewer, rbac.RoleWikiEditor},
		},
		{
			name:   "duty roles mapped",
			raw:    `{"resource_access":{"devband":{"roles":["duty.viewer","duty.editor"]}}}`,
			mapper: rolesMapper,
			want:   []*rbac.Role{rbac.RoleDutyViewer, rbac.RoleDutyEditor},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var payload resourceAccessPayload
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &payload))
			require.Equal(t, tc.want, mapRoles(payload.ResourceAccess, clientID, tc.mapper))
		})
	}
}

func TestMapRolesInvalidJSON(t *testing.T) {
	t.Parallel()
	require.Nil(t, MapRoles(json.RawMessage(`{`), "devband"))
	require.Nil(t, MapRoles(nil, "devband"))
}

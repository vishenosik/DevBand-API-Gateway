package oidc

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
)

func TestVerifyAudience(t *testing.T) {
	t.Parallel()

	const clientID = "devband"

	tests := []struct {
		name    string
		aud     audience
		azp     string
		wantErr bool
	}{
		{name: "aud matches", aud: audience{clientID}, wantErr: false},
		{name: "aud among many", aud: audience{"account", clientID}, wantErr: false},
		{name: "azp matches", aud: audience{"account"}, azp: clientID, wantErr: false},
		{name: "neither matches", aud: audience{"account"}, azp: "other", wantErr: true},
		{name: "empty", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := verifyAudience(clientID, tc.aud, tc.azp)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAudienceUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want audience
	}{
		{name: "string", raw: `"devband"`, want: audience{"devband"}},
		{name: "array", raw: `["account","devband"]`, want: audience{"account", "devband"}},
		{name: "null", raw: `null`, want: nil},
		{name: "empty string", raw: `""`, want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got audience
			require.NoError(t, got.UnmarshalJSON([]byte(tc.raw)))
			require.Equal(t, tc.want, got)
		})
	}
}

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
			want:   []*rbac.Role{rbac.RoleViewer},
		},
		{
			name:   "production mapper unknown-only is empty",
			raw:    `{"resource_access":{"devband":{"roles":["offline_access","uma_authorization"]}}}`,
			mapper: rolesMapper,
			want:   []*rbac.Role{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var payload tokenPayload
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &payload))
			require.Equal(t, tc.want, mapRoles(payload.ResourceAccess, clientID, tc.mapper))
		})
	}
}

func TestNewVerifierRequiresConfig(t *testing.T) {
	t.Parallel()

	_, err := NewVerifier(context.Background(), Config{})
	require.Error(t, err)
	require.ErrorContains(t, err, "issuer URL")

	_, err = NewVerifier(context.Background(), Config{IssuerURL: "http://localhost/realms/x"})
	require.Error(t, err)
	require.ErrorContains(t, err, "client ID")
}

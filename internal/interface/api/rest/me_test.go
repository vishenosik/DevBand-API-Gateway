package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

func TestMeHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  *http.Request
		want dto.MeResponse
	}{
		{
			name: "auth off",
			req:  httptest.NewRequest(http.MethodGet, "/api/me", nil),
			want: dto.MeResponse{
				Subject:     "",
				Roles:       []string{},
				Permissions: rbac.Permissions{rbac.PermissionAll}.List(),
			},
		},
		{
			name: "auth enabled no claims",
			req: httptest.NewRequest(http.MethodGet, "/api/me", nil).WithContext(
				rbac.WithAuthEnabled(context.Background()),
			),
			want: dto.MeResponse{
				Subject:     "",
				Roles:       []string{},
				Permissions: []string{},
			},
		},
		{
			name: "editor",
			req: httptest.NewRequest(http.MethodGet, "/api/me", nil).WithContext(
				rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
					Subject: "a1b2c3-keycloak-sub",
					Roles:   rbac.Roles{rbac.RoleServicesEditor},
				}),
			),
			want: dto.MeResponse{
				Subject:     "a1b2c3-keycloak-sub",
				Roles:       []string{string(rbac.RoleServicesEditor.ID())},
				Permissions: rbac.RoleServicesEditor.Permissions(),
			},
		},
		{
			name: "admin order",
			req: httptest.NewRequest(http.MethodGet, "/api/me", nil).WithContext(
				rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
					Subject: "admin-1",
					Roles:   rbac.Roles{rbac.RoleServicesViewer, rbac.RoleAdmin, rbac.RoleServicesEditor},
				}),
			),
			want: dto.MeResponse{
				Subject: "admin-1",
				Roles: []string{
					string(rbac.RoleAdmin.ID()),
					string(rbac.RoleServicesEditor.ID()),
					string(rbac.RoleServicesViewer.ID()),
				},
				Permissions: rbac.Roles{rbac.RoleServicesViewer, rbac.RoleAdmin, rbac.RoleServicesEditor}.ListPermissions(),
			},
		},
		{
			name: "valid token no known roles",
			req: httptest.NewRequest(http.MethodGet, "/api/me", nil).WithContext(
				rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
					Subject: "nobody",
				}),
			),
			want: dto.MeResponse{
				Subject:     "nobody",
				Roles:       []string{},
				Permissions: []string{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			MeHandler().ServeHTTP(rec, tc.req)
			require.Equal(t, http.StatusOK, rec.Code)
			var got dto.MeResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
			require.Equal(t, tc.want.Subject, got.Subject)
			require.ElementsMatch(t, tc.want.Roles, got.Roles)
			require.ElementsMatch(t, tc.want.Permissions, got.Permissions)
		})
	}
}

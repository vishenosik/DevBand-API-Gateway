package rest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

func TestKeycloakHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		auth config.AuthConfig
		want dto.KeycloakResponse
	}{
		{
			name: "empty url disables login",
			auth: config.AuthConfig{Keycloak: config.KeycloakAuthConfig{Realm: "devband", ClientID: "devband"}},
			want: dto.KeycloakResponse{},
		},
		{
			name: "public oidc settings",
			auth: config.AuthConfig{
				Keycloak: config.KeycloakAuthConfig{
					URL:      "https://kc.example:8155/",
					Realm:    "devband",
					ClientID: "spa",
				},
			},
			want: dto.KeycloakResponse{
				URL:      "https://kc.example:8155",
				Realm:    "devband",
				ClientID: "spa",
			},
		},
		{
			name: "defaults realm and client when url is set",
			auth: config.AuthConfig{Keycloak: config.KeycloakAuthConfig{URL: " https://kc.example "}},
			want: dto.KeycloakResponse{
				URL:      "https://kc.example",
				Realm:    config.DefaultKeycloakRealm,
				ClientID: config.DefaultKeycloakClientID,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/service/keycloak", nil)
			rec := httptest.NewRecorder()
			KeycloakHandler(tc.auth).ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)

			var got dto.KeycloakResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAuthHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		auth config.AuthConfig
		want dto.AuthResponse
	}{
		{
			name: "empty url disables login",
			auth: config.AuthConfig{Provider: config.AuthProviderKeycloak},
			want: dto.AuthResponse{},
		},
		{
			name: "public oidc settings",
			auth: config.AuthConfig{
				Provider: config.AuthProviderKeycloak,
				Keycloak: config.KeycloakAuthConfig{
					URL:      "http://localhost:8155",
					Realm:    "devband",
					ClientID: "devband",
				},
			},
			want: dto.AuthResponse{
				Provider: "keycloak",
				URL:      "http://localhost:8155",
				Realm:    "devband",
				ClientID: "devband",
			},
		},
		{
			name: "defaults realm and client when url is set",
			auth: config.AuthConfig{
				Keycloak: config.KeycloakAuthConfig{URL: "http://localhost:8155"},
			},
			want: dto.AuthResponse{
				Provider: "keycloak",
				URL:      "http://localhost:8155",
				Realm:    config.DefaultKeycloakRealm,
				ClientID: config.DefaultKeycloakClientID,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/service/auth", nil)
			rec := httptest.NewRecorder()
			AuthHandler(tc.auth).ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)

			var got dto.AuthResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
			require.Equal(t, tc.want, got)
		})
	}
}

package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

type stubHealthUseCase struct {
	check *entities.HealthCheck
	err   error
}

func (s stubHealthUseCase) Check(context.Context) (*entities.HealthCheck, error) {
	return s.check, s.err
}

func TestHealthCheckHandler(t *testing.T) {
	t.Parallel()

	check := &entities.HealthCheck{
		Subsystems: []entities.SubsystemHealth{
			{Name: "postgres", Healthy: true},
			{Name: "keycloak", Healthy: true},
			{Name: "minio", Healthy: false},
		},
	}
	handler := HealthCheckHandler(stubHealthUseCase{check: check})

	t.Run("summary", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodGet, "/api/service/healthz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.JSONEq(t, `{"status":"error"}`, rec.Body.String())
	})

	t.Run("verbose", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequest(http.MethodGet, "/api/service/healthz?v=1", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.JSONEq(t, `{
			"status":"error",
			"subsystems":{"postgres":"ok","keycloak":"ok","minio":"error"}
		}`, rec.Body.String())
	})
}

func TestHealthCheckHandlerError(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/api/service/healthz", nil)
	rec := httptest.NewRecorder()
	HealthCheckHandler(stubHealthUseCase{err: errors.New("boom")}).ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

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

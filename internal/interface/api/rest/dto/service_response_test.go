package dto

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestNewHealthCheckResponse(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(NewHealthCheckResponse(true))
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"ok"}`, string(raw))

	raw, err = json.Marshal(NewHealthCheckResponse(false))
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"error"}`, string(raw))
}

func TestNewHealthCheckResponseVerbose(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(NewHealthCheckResponseVerbose(nil))
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"ok","subsystems":{}}`, string(raw))

	raw, err = json.Marshal(NewHealthCheckResponseVerbose(&entities.HealthCheck{
		Subsystems: []entities.SubsystemHealth{
			{Name: "postgres", Healthy: true},
			{Name: "", Healthy: false},
			{Name: "minio", Healthy: false},
		},
	}))
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"error","subsystems":{"postgres":"ok","minio":"error"}}`, string(raw))
}

func TestNewKeycloakResponse(t *testing.T) {
	t.Parallel()

	got := NewKeycloakResponse(config.AuthConfig{})
	require.Equal(t, &KeycloakResponse{}, got)

	raw, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, `{"url":"","realm":"","client_id":""}`, string(raw))

	got = NewKeycloakResponse(config.AuthConfig{
		Keycloak: config.KeycloakAuthConfig{URL: "http://localhost:8155"},
	})
	require.Equal(t, &KeycloakResponse{
		URL:      "http://localhost:8155",
		Realm:    "devband",
		ClientID: "devband",
	}, got)
}

func TestNewAuthResponse(t *testing.T) {
	t.Parallel()

	got := NewAuthResponse(config.AuthConfig{})
	require.Equal(t, &AuthResponse{}, got)

	raw, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, `{"provider":""}`, string(raw))

	got = NewAuthResponse(config.AuthConfig{
		Provider: config.AuthProviderKeycloak,
		Keycloak: config.KeycloakAuthConfig{
			URL:      "http://localhost:8155",
			Realm:    "devband",
			ClientID: "devband",
		},
	})
	require.Equal(t, &AuthResponse{
		Provider: "keycloak",
		URL:      "http://localhost:8155",
		Realm:    "devband",
		ClientID: "devband",
	}, got)

	raw, err = json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, `{"provider":"keycloak","url":"http://localhost:8155","realm":"devband","client_id":"devband"}`, string(raw))

	got = NewAuthResponse(config.AuthConfig{
		Provider: config.AuthProviderZitadel,
		Zitadel: config.ZitadelAuthConfig{
			URL:      "https://zitadel.example",
			OrgID:    "org-1",
			ClientID: "spa",
		},
	})
	require.Equal(t, &AuthResponse{
		Provider: "zitadel",
		URL:      "https://zitadel.example",
		Realm:    "org-1",
		ClientID: "spa",
	}, got)

	got = NewAuthResponse(config.AuthConfig{Provider: config.AuthProviderDisabled})
	require.Equal(t, &AuthResponse{}, got)
}

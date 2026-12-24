package oidc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

func TestNewVerifierFactory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("disabled empty url", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.AuthConfig{Provider: config.AuthProviderKeycloak})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("disabled default provider", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.AuthConfig{})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("zitadel disabled empty url", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.AuthConfig{Provider: config.AuthProviderZitadel})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("auth provider disabled", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.AuthConfig{
			Provider: config.AuthProviderDisabled,
			Keycloak: config.KeycloakAuthConfig{URL: "http://localhost:8155", Realm: "devband"},
		})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	t.Run("unknown provider", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.AuthConfig{Provider: "ldap"})
		require.Nil(t, got)
		require.ErrorContains(t, err, "unknown auth provider")
		require.ErrorContains(t, err, "ldap")
	})

	t.Run("keycloak selected", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}))
		t.Cleanup(srv.Close)

		got, err := NewVerifier(ctx, config.AuthConfig{
			Provider: config.AuthProviderKeycloak,
			Keycloak: config.KeycloakAuthConfig{
				URL:      srv.URL,
				Realm:    config.DefaultKeycloakRealm,
				ClientID: config.DefaultKeycloakClientID,
			},
		})
		require.Nil(t, got)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "not implemented")
		require.NotContains(t, err.Error(), "unknown auth provider")
		require.ErrorContains(t, err, "discover")
	})

	t.Run("zitadel selected", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}))
		t.Cleanup(srv.Close)

		got, err := NewVerifier(ctx, config.AuthConfig{
			Provider: config.AuthProviderZitadel,
			Zitadel: config.ZitadelAuthConfig{
				URL:      srv.URL,
				ClientID: config.DefaultZitadelClientID,
			},
		})
		require.Nil(t, got)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "not implemented")
		require.ErrorContains(t, err, "discover")
	})
}

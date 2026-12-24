package keycloak

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

func TestNewPinger(t *testing.T) {
	t.Parallel()

	t.Run("nil when url empty", func(t *testing.T) {
		t.Parallel()
		require.Nil(t, NewPinger(config.KeycloakAuthConfig{Realm: "devband"}))
	})

	t.Run("nil when realm empty", func(t *testing.T) {
		t.Parallel()
		require.Nil(t, NewPinger(config.KeycloakAuthConfig{URL: "http://localhost:8155"}))
	})

	t.Run("discovery url", func(t *testing.T) {
		t.Parallel()

		p, ok := NewPinger(config.KeycloakAuthConfig{
			URL:   "http://localhost:8155/",
			Realm: "devband",
		}).(*pinger)
		require.True(t, ok)
		require.Equal(t, "keycloak", p.Name())
		require.Equal(t, "http://localhost:8155/realms/devband/.well-known/openid-configuration", p.url)
	})
}

func TestPingerPing(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.Equal(t, "/realms/devband/.well-known/openid-configuration", r.URL.Path)
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(srv.Close)

		p := NewPinger(config.KeycloakAuthConfig{URL: srv.URL, Realm: "devband"})
		require.NotNil(t, p)
		require.NoError(t, p.Ping(context.Background()))
	})

	t.Run("unexpected status", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		t.Cleanup(srv.Close)

		p := NewPinger(config.KeycloakAuthConfig{URL: srv.URL, Realm: "devband"})
		require.ErrorContains(t, p.Ping(context.Background()), "unexpected status 503")
	})

	t.Run("unreachable", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		srv.Close()

		p := NewPinger(config.KeycloakAuthConfig{URL: srv.URL, Realm: "devband"})
		require.Error(t, p.Ping(context.Background()))
	})
}

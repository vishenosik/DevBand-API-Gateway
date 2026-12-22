package keycloak

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type stubVerifier struct{}

func (stubVerifier) Verify(context.Context, string) (*rbac.OIDCClaims, error) {
	return &rbac.OIDCClaims{Subject: "stub"}, nil
}

func TestNewVerifier(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	stub := stubVerifier{}
	newJWT := func(
		_ context.Context,
		issuerURL, clientID string,
		insecureSkipVerify bool,
		mapRoles func(json.RawMessage, string) []*rbac.Role,
	) (repositories.TokenVerifier, error) {
		require.Equal(t, "http://localhost:8155/realms/devband", issuerURL)
		require.Equal(t, "devband", clientID)
		require.True(t, insecureSkipVerify)
		require.NotNil(t, mapRoles)
		return stub, nil
	}

	t.Run("wraps generic constructor", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.KeycloakAuthConfig{
			URL:                "http://localhost:8155",
			Realm:              "devband",
			ClientID:           "devband",
			InsecureSkipVerify: true,
		}, newJWT)
		require.NoError(t, err)
		require.Equal(t, stub, got)
	})

	t.Run("requires issuer", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.KeycloakAuthConfig{ClientID: "devband"}, newJWT)
		require.Nil(t, got)
		require.ErrorContains(t, err, "issuer URL")
	})

	t.Run("requires client id", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.KeycloakAuthConfig{URL: "http://localhost:8155", Realm: "devband"}, newJWT)
		require.Nil(t, got)
		require.ErrorContains(t, err, "client ID")
	})

	t.Run("requires jwt constructor", func(t *testing.T) {
		t.Parallel()
		got, err := NewVerifier(ctx, config.KeycloakAuthConfig{
			URL:      "http://localhost:8155",
			Realm:    "devband",
			ClientID: "devband",
		}, nil)
		require.Nil(t, got)
		require.ErrorContains(t, err, "JWT constructor")
	})
}

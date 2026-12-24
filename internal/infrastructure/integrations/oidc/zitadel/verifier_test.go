package zitadel

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

func TestNewVerifier(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	newJWT := func(
		_ context.Context,
		issuerURL, clientID string,
		_ bool,
		_ func(json.RawMessage, string) []*rbac.Role,
	) (repositories.TokenVerifier, error) {
		require.Equal(t, "https://zitadel.example", issuerURL)
		require.Equal(t, "devband", clientID)
		return nil, nil
	}

	_, err := NewVerifier(ctx, config.ZitadelAuthConfig{}, newJWT)
	require.ErrorContains(t, err, "issuer URL")

	_, err = NewVerifier(ctx, config.ZitadelAuthConfig{
		URL: "https://zitadel.example",
	}, newJWT)
	require.ErrorContains(t, err, "client ID")

	_, err = NewVerifier(ctx, config.ZitadelAuthConfig{
		URL:      "https://zitadel.example",
		ClientID: "devband",
	}, nil)
	require.ErrorContains(t, err, "JWT constructor")
}

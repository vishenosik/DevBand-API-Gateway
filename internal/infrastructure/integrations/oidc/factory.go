package oidc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/oidc/keycloak"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/integrations/oidc/zitadel"
)

// NewVerifier selects an identity-provider module and returns a TokenVerifier.
// Disabled / empty provider config returns (nil, nil) — authentication is off.
// Unknown AUTH_PROVIDER values return an error.
func NewVerifier(ctx context.Context, auth config.AuthConfig) (repositories.TokenVerifier, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("oidc: %w", err)
	}
	if !auth.Enabled() {
		return nil, nil //nolint:nilnil
	}
	switch auth.ProviderName() {
	case config.AuthProviderKeycloak:
		return keycloak.NewVerifier(ctx, auth.Keycloak, wrapGeneric)
	case config.AuthProviderZitadel:
		return zitadel.NewVerifier(ctx, auth.Zitadel, wrapGeneric)
	default:
		return nil, fmt.Errorf("oidc: auth provider %q is not implemented yet", auth.ProviderName())
	}
}

func wrapGeneric(
	ctx context.Context,
	issuerURL, clientID string,
	insecureSkipVerify bool,
	mapRoles func(json.RawMessage, string) []*rbac.Role,
) (repositories.TokenVerifier, error) {
	return New(ctx, Config{
		IssuerURL:          issuerURL,
		ClientID:           clientID,
		InsecureSkipVerify: insecureSkipVerify,
	}, mapRoles)
}

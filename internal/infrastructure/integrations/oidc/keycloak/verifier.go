package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

// NewJWT constructs a generic OIDC TokenVerifier with a role mapper.
// Passed by the OIDC factory (oidc.New) so this adapter does not import package oidc.
type NewJWT func(
	ctx context.Context,
	issuerURL, clientID string,
	insecureSkipVerify bool,
	mapRoles func(json.RawMessage, string) []*rbac.Role,
) (repositories.TokenVerifier, error)

// NewVerifier wraps generic OIDC JWT verification with Keycloak role mapping.
func NewVerifier(ctx context.Context, cfg config.KeycloakAuthConfig, newJWT NewJWT) (repositories.TokenVerifier, error) {
	issuer := IssuerURL(cfg.URL, cfg.Realm)
	clientID := strings.TrimSpace(cfg.ClientID)
	if issuer == "" {
		return nil, fmt.Errorf("keycloak: issuer URL is required")
	}
	if clientID == "" {
		return nil, fmt.Errorf("keycloak: client ID is required")
	}
	if newJWT == nil {
		return nil, fmt.Errorf("keycloak: JWT constructor is required")
	}
	return newJWT(ctx, issuer, clientID, cfg.InsecureSkipVerify, MapRoles)
}

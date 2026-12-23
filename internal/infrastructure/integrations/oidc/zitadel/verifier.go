package zitadel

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
type NewJWT func(
	ctx context.Context,
	issuerURL, clientID string,
	insecureSkipVerify bool,
	mapRoles func(json.RawMessage, string) []*rbac.Role,
) (repositories.TokenVerifier, error)

// NewVerifier wraps generic OIDC JWT verification with Zitadel role mapping.
func NewVerifier(ctx context.Context, cfg config.ZitadelAuthConfig, newJWT NewJWT) (repositories.TokenVerifier, error) {
	issuer := cfg.IssuerURL()
	clientID := strings.TrimSpace(cfg.ClientID)
	if issuer == "" {
		return nil, fmt.Errorf("zitadel: issuer URL is required")
	}
	if clientID == "" {
		return nil, fmt.Errorf("zitadel: client ID is required")
	}
	if newJWT == nil {
		return nil, fmt.Errorf("zitadel: JWT constructor is required")
	}
	return newJWT(ctx, issuer, clientID, cfg.InsecureSkipVerify, MapRoles)
}

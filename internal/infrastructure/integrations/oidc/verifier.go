// Package oidc validates OIDC JWTs via discovery and JWKS.
// Identity-provider modules (see oidc/keycloak) supply claim-to-role mapping.
package oidc

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	gooidc "github.com/coreos/go-oidc/v3/oidc"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

// RoleMapper extracts domain roles from a verified access-token payload.
// Providers map different claim paths; the generic verifier only checks the signature,
// audience/azp, and subject.
type RoleMapper func(payload json.RawMessage, clientID string) []*rbac.Role

type Config struct {
	// IssuerURL is the full OIDC issuer, e.g. http://localhost:8155/realms/devband.
	IssuerURL string
	// ClientID is the expected audience / authorized party (public SPA client).
	ClientID string
	// InsecureSkipVerify is whether to skip certificate verification.
	InsecureSkipVerify bool
}

type verifier struct {
	clientID string
	inner    *gooidc.IDTokenVerifier
	mapRoles RoleMapper
}

// New discovers the provider JWKS and returns a JWT verifier.
// ctx is used only for the initial discovery request.
// mapRoles is optional; when nil, verified tokens have no roles.
func New(ctx context.Context, cfg Config, mapRoles RoleMapper) (repositories.TokenVerifier, error) {
	issuer := strings.TrimRight(strings.TrimSpace(cfg.IssuerURL), "/")
	clientID := strings.TrimSpace(cfg.ClientID)
	if issuer == "" {
		return nil, fmt.Errorf("oidc: issuer URL is required")
	}
	if clientID == "" {
		return nil, fmt.Errorf("oidc: client ID is required")
	}

	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.InsecureSkipVerify}, //nolint:gosec
		},
	}
	ctx = gooidc.ClientContext(ctx, httpClient)

	provider, err := gooidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc: discover provider %q: %w", issuer, err)
	}

	// SkipClientIDCheck: access tokens often use aud=["account"] and azp=client_id.
	// We enforce client binding ourselves via aud or azp (see verifyAudience).
	inner := provider.Verifier(&gooidc.Config{
		ClientID:          clientID,
		SkipClientIDCheck: true,
	})

	return &verifier{clientID: clientID, inner: inner, mapRoles: mapRoles}, nil
}

func (v *verifier) Verify(ctx context.Context, rawToken string) (*rbac.OIDCClaims, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, fmt.Errorf("oidc: empty token")
	}

	token, err := v.inner.Verify(ctx, rawToken)
	if err != nil {
		return nil, fmt.Errorf("oidc: verify token: %w", err)
	}

	var raw json.RawMessage
	if err := token.Claims(&raw); err != nil {
		return nil, fmt.Errorf("oidc: decode claims: %w", err)
	}

	var payload tokenPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("oidc: decode claims: %w", err)
	}
	if err := verifyAudience(v.clientID, payload.Aud, payload.Azp); err != nil {
		return nil, err
	}

	subject := strings.TrimSpace(token.Subject)
	if subject == "" {
		return nil, fmt.Errorf("oidc: missing subject claim")
	}

	var roles []*rbac.Role
	if v.mapRoles != nil {
		roles = v.mapRoles(raw, v.clientID)
	}
	return &rbac.OIDCClaims{
		Subject: subject,
		Roles:   roles,
	}, nil
}

// tokenPayload is the access-token JSON used after signature verification.
type tokenPayload struct {
	Azp string   `json:"azp"`
	Aud audience `json:"aud"`
}

func verifyAudience(clientID string, aud audience, azp string) error {
	if slices.Contains(aud, clientID) {
		return nil
	}
	if strings.TrimSpace(azp) == clientID {
		return nil
	}
	return fmt.Errorf("oidc: token audience %q (azp %q) does not match client %q", []string(aud), azp, clientID)
}

// audience unmarshals JWT aud as either a string or an array of strings.
type audience []string

func (a *audience) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "null" || raw == "" {
		*a = nil
		return nil
	}
	if len(raw) > 0 && raw[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if s == "" {
			*a = nil
			return nil
		}
		*a = []string{s}
		return nil
	}
	var ss []string
	if err := json.Unmarshal(data, &ss); err != nil {
		return err
	}
	*a = ss
	return nil
}

// Package oidc validates Keycloak OIDC JWTs via discovery and JWKS.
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

type Config struct {
	// IssuerURL is the full realm issuer, e.g. http://localhost:8155/realms/devband.
	IssuerURL string
	// ClientID is the expected audience / authorized party (Keycloak public client).
	ClientID string
	// InsecureSkipVerify is whether to skip certificate verification.
	InsecureSkipVerify bool
}

type verifier struct {
	clientID string
	inner    *gooidc.IDTokenVerifier
}

// NewVerifier discovers the provider JWKS and returns a JWT verifier.
// ctx is used only for the initial discovery request.
func NewVerifier(ctx context.Context, cfg Config) (repositories.TokenVerifier, error) {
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

	// SkipClientIDCheck: Keycloak access tokens often use aud=["account"] and azp=client_id.
	// We enforce client binding ourselves via aud or azp (see verifyAudience).
	inner := provider.Verifier(&gooidc.Config{
		ClientID:          clientID,
		SkipClientIDCheck: true,
	})

	return &verifier{clientID: clientID, inner: inner}, nil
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

	var payload tokenPayload
	if err := token.Claims(&payload); err != nil {
		return nil, fmt.Errorf("oidc: decode claims: %w", err)
	}
	if err := verifyAudience(v.clientID, payload.Aud, payload.Azp); err != nil {
		return nil, err
	}

	subject := strings.TrimSpace(token.Subject)
	if subject == "" {
		return nil, fmt.Errorf("oidc: missing subject claim")
	}
	return &rbac.OIDCClaims{
		Subject: subject,
		Roles:   mapRoles(payload.ResourceAccess, v.clientID, rolesMapper),
	}, nil
}

// Client-role identifiers.
const (
	RoleViewer     = "viewer"
	RoleEditor     = "editor"
	RoleAdmin      = "admin"
	RoleWikiViewer = "wiki-viewer"
	RoleWikiEditor = "wiki-editor"
)

var rolesMapper = map[string]*rbac.Role{
	RoleViewer:     rbac.RoleViewer,
	RoleEditor:     rbac.RoleEditor,
	RoleAdmin:      rbac.RoleAdmin,
	RoleWikiViewer: rbac.RoleWikiViewer,
	RoleWikiEditor: rbac.RoleWikiEditor,
}

// tokenPayload is the access-token JSON used after signature verification.
// Only resource_access.<client_id>.roles is read; realm_access, other clients, and groups are ignored.
type tokenPayload struct {
	Azp            string                  `json:"azp"`
	Aud            audience                `json:"aud"`
	ResourceAccess map[string]clientAccess `json:"resource_access"`
}

type clientAccess struct {
	Roles []string `json:"roles"`
}

func mapRoles(
	resourceAccess map[string]clientAccess,
	clientID string,
	mapper map[string]*rbac.Role,
) []*rbac.Role {
	if len(resourceAccess) == 0 {
		return nil
	}
	raw := resourceAccess[clientID].Roles
	roles := make([]*rbac.Role, 0, len(raw))
	for _, name := range raw {
		role, ok := mapper[name]
		if !ok || role == nil {
			continue
		}
		roles = append(roles, role)
	}
	return roles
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

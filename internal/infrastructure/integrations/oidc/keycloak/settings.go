package keycloak

import (
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

// IssuerURL returns the Keycloak realm issuer: {baseURL}/realms/{realm}.
func IssuerURL(baseURL, realm string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	realm = strings.TrimSpace(realm)
	if base == "" || realm == "" {
		return ""
	}
	return base + "/realms/" + realm
}

// PublicSettings is the public SPA bootstrap for Keycloak (url, realm, client_id).
// Empty URL means login is disabled.
type PublicSettings struct {
	URL      string
	Realm    string
	ClientID string
}

// NewPublicSettings returns SPA settings. Empty URL yields a zero value (login off).
func NewPublicSettings(cfg config.KeycloakAuthConfig) PublicSettings {
	url := strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	if url == "" {
		return PublicSettings{}
	}
	realm := strings.TrimSpace(cfg.Realm)
	if realm == "" {
		realm = config.DefaultKeycloakRealm
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = config.DefaultKeycloakClientID
	}
	return PublicSettings{
		URL:      url,
		Realm:    realm,
		ClientID: clientID,
	}
}

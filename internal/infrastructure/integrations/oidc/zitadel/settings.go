package zitadel

import (
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

// PublicSettings is the public SPA bootstrap for Zitadel (url, optional org id as realm, client_id).
// Empty URL means login is disabled.
type PublicSettings struct {
	URL      string
	OrgID    string
	ClientID string
}

// NewPublicSettings returns SPA settings. Empty URL yields a zero value (login off).
func NewPublicSettings(cfg config.ZitadelAuthConfig) PublicSettings {
	url := strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	if url == "" {
		return PublicSettings{}
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = config.DefaultZitadelClientID
	}
	return PublicSettings{
		URL:      url,
		OrgID:    strings.TrimSpace(cfg.OrgID),
		ClientID: clientID,
	}
}

package keycloak

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

const openIDConfigurationPath = "/.well-known/openid-configuration"

type pinger struct {
	url    string
	client *http.Client
}

func NewPinger(cfg config.KeycloakAuthConfig) repositories.Pinger {
	issuer := IssuerURL(cfg.URL, cfg.Realm)
	if issuer == "" {
		return nil
	}
	return &pinger{
		url: issuer + openIDConfigurationPath,
		client: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.InsecureSkipVerify}, //nolint:gosec
			},
		},
	}
}

func (p *pinger) Name() string {
	return "keycloak"
}

func (p *pinger) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return fmt.Errorf("keycloak ping: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("keycloak ping: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("keycloak ping: unexpected status %d", resp.StatusCode)
	}
	return nil
}

var _ repositories.Pinger = (*pinger)(nil)

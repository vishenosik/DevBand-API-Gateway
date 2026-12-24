package dto

import (
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

const (
	healthStatusOK    = "ok"
	healthStatusError = "error"
)

type HealthCheckResponse struct {
	Status string `json:"status"`
}

func NewHealthCheckResponse(healthy bool) *HealthCheckResponse {
	return &HealthCheckResponse{
		Status: healthStatus(healthy),
	}
}

type HealthCheckResponseVerbose struct {
	Status     string            `json:"status"`
	Subsystems map[string]string `json:"subsystems"`
}

func NewHealthCheckResponseVerbose(response *entities.HealthCheck) *HealthCheckResponseVerbose {
	subsystems := make(map[string]string)
	if response != nil {
		for _, subsystem := range response.Subsystems {
			if subsystem.Name == "" {
				continue
			}
			subsystems[subsystem.Name] = healthStatus(subsystem.Healthy)
		}

		return &HealthCheckResponseVerbose{
			Status:     healthStatus(response.Healthy()),
			Subsystems: subsystems,
		}
	}
	return &HealthCheckResponseVerbose{
		Status:     healthStatusOK,
		Subsystems: subsystems,
	}
}

func healthStatus(healthy bool) string {
	if healthy {
		return healthStatusOK
	}
	return healthStatusError
}

type BuildInfoResponse struct {
	ServiceName string `json:"service_name"`
	BuildDate   string `json:"build_date"`
	GitBranch   string `json:"git_branch,omitempty"`
	GitCommit   string `json:"git_commit,omitempty"`
	GoVersion   string `json:"go_version,omitempty"`
	Env         string `json:"env,omitempty"`
}

func NewBuildInfoResponse(buildInfo config.BuildInfo) *BuildInfoResponse {
	return &BuildInfoResponse{
		ServiceName: buildInfo.ServiceName,
		BuildDate:   buildInfo.BuildDate,
		GitBranch:   buildInfo.GitBranch,
		GitCommit:   buildInfo.GitCommit,
		GoVersion:   buildInfo.GoVersion,
		Env:         buildInfo.Env.String(),
	}
}

// KeycloakResponse is GET /api/service/keycloak — public Keycloak settings for the SPA.
// Empty URL means login is disabled (matches empty KEYCLOAK_URL).
type KeycloakResponse struct {
	URL      string `json:"url"`
	Realm    string `json:"realm"`
	ClientID string `json:"client_id"`
}

func NewKeycloakResponse(auth config.AuthConfig) *KeycloakResponse {
	settings := publicKeycloakSettings(auth.Keycloak)
	if settings.url == "" {
		return &KeycloakResponse{}
	}
	return &KeycloakResponse{
		URL:      settings.url,
		Realm:    settings.realm,
		ClientID: settings.clientID,
	}
}

// AuthResponse is GET /api/service/auth — provider-agnostic public OIDC settings for the SPA.
// Empty provider means login is disabled.
type AuthResponse struct {
	Provider string `json:"provider"`
	URL      string `json:"url,omitempty"`
	Realm    string `json:"realm,omitempty"`
	ClientID string `json:"client_id,omitempty"`
}

func NewAuthResponse(auth config.AuthConfig) *AuthResponse {
	if !auth.Enabled() {
		return &AuthResponse{}
	}
	switch auth.ProviderName() {
	case config.AuthProviderKeycloak:
		settings := publicKeycloakSettings(auth.Keycloak)
		return &AuthResponse{
			Provider: config.AuthProviderKeycloak,
			URL:      settings.url,
			Realm:    settings.realm,
			ClientID: settings.clientID,
		}
	case config.AuthProviderZitadel:
		settings := publicZitadelSettings(auth.Zitadel)
		return &AuthResponse{
			Provider: config.AuthProviderZitadel,
			URL:      settings.url,
			Realm:    settings.orgID,
			ClientID: settings.clientID,
		}
	default:
		return &AuthResponse{}
	}
}

type publicSettings struct {
	url      string
	realm    string
	clientID string
}

func publicKeycloakSettings(cfg config.KeycloakAuthConfig) publicSettings {
	url := strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	if url == "" {
		return publicSettings{}
	}
	realm := strings.TrimSpace(cfg.Realm)
	if realm == "" {
		realm = config.DefaultKeycloakRealm
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = config.DefaultKeycloakClientID
	}
	return publicSettings{
		url:      url,
		realm:    realm,
		clientID: clientID,
	}
}

type zitadelPublicSettings struct {
	url      string
	orgID    string
	clientID string
}

func publicZitadelSettings(cfg config.ZitadelAuthConfig) zitadelPublicSettings {
	url := strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	if url == "" {
		return zitadelPublicSettings{}
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = config.DefaultZitadelClientID
	}
	return zitadelPublicSettings{
		url:      url,
		orgID:    strings.TrimSpace(cfg.OrgID),
		clientID: clientID,
	}
}

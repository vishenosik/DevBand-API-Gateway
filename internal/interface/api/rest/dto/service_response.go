package dto

import (
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

type HealthCheckResponse struct {
	Status string `json:"status"`
}

func NewHealthCheckResponse(healthy bool) *HealthCheckResponse {
	status := "ok"
	if !healthy {
		status = "error"
	}
	return &HealthCheckResponse{
		Status: status,
	}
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

// KeycloakResponse is GET /api/service/keycloak — public OIDC settings for the SPA.
// Empty URL means login is disabled (matches empty KEYCLOAK_URL).
type KeycloakResponse struct {
	URL      string `json:"url"`
	Realm    string `json:"realm"`
	ClientID string `json:"client_id"`
}

func NewKeycloakResponse(auth config.AuthConfig) *KeycloakResponse {
	url := strings.TrimRight(strings.TrimSpace(auth.KeycloakURL), "/")
	if url == "" {
		return &KeycloakResponse{}
	}
	realm := strings.TrimSpace(auth.KeycloakRealm)
	if realm == "" {
		realm = "devband"
	}
	clientID := strings.TrimSpace(auth.KeycloakClientID)
	if clientID == "" {
		clientID = "devband"
	}
	return &KeycloakResponse{
		URL:      url,
		Realm:    realm,
		ClientID: clientID,
	}
}

package dto

import "github.com/vishenosik/devband-api-gateway/internal/config"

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

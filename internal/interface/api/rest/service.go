package rest

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

func healthCheckHandler(w http.ResponseWriter, r *http.Request) error {
	render.JSON(w, r, dto.NewHealthCheckResponse(true))
	return nil
}

func buildInfoHandler(w http.ResponseWriter, r *http.Request) error {
	render.JSON(w, r, dto.NewBuildInfoResponse(config.GetBuildInfo()))
	return nil
}

func keycloakHandler(auth config.AuthConfig) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, dto.NewKeycloakResponse(auth))
		return nil
	}
}

func authHandler(auth config.AuthConfig) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, dto.NewAuthResponse(auth))
		return nil
	}
}

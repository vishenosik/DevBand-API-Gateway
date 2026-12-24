package rest

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

func HealthCheckHandler(healthUC interfaces.HealthUseCase) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		resp, err := healthUC.Check(r.Context())
		if err != nil {
			return err
		}

		if r.URL.Query().Get("v") == "1" {
			render.JSON(w, r, dto.NewHealthCheckResponseVerbose(resp))
			return nil
		}

		render.JSON(w, r, dto.NewHealthCheckResponse(resp.Healthy()))
		return nil
	})
}

func BuildInfoHandler() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, dto.NewBuildInfoResponse(config.GetBuildInfo()))
		return nil
	})
}

func KeycloakHandler(auth config.AuthConfig) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, dto.NewKeycloakResponse(auth))
		return nil
	})
}

func AuthHandler(auth config.AuthConfig) http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, dto.NewAuthResponse(auth))
		return nil
	})
}

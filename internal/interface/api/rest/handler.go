package rest

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		if werr := writeError(w, r, err); werr != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) error {
	status, resp := dto.FromError(r.Context(), err)
	render.Status(r, status)
	render.JSON(w, r, resp)
	return nil
}

func HealthCheckHandler() http.Handler {
	return Handler(healthCheckHandler)
}

func BuildInfoHandler() http.Handler {
	return Handler(buildInfoHandler)
}

func KeycloakHandler(auth config.AuthConfig) http.Handler {
	return keycloakHandler(auth)
}

func AuthHandler(auth config.AuthConfig) http.Handler {
	return authHandler(auth)
}

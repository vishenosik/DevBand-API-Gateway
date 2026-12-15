package rest

import (
	"context"
	"net/http"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

// MeHandler returns GET /api/me — current subject, known roles, and mapped permissions.
func MeHandler() http.Handler {
	return Handler(func(w http.ResponseWriter, r *http.Request) error {
		render.JSON(w, r, meResponse(r.Context()))
		return nil
	})
}

func meResponse(ctx context.Context) dto.MeResponse {
	claims, ok := rbac.ClaimsFromContext(ctx)
	if ok {
		return dto.MeResponseFromClaims(claims)
	}
	permissions := []string{}
	if !rbac.AuthEnabled(ctx) {
		permissions = rbac.Permissions{rbac.PermissionAll}.List()
	}
	return dto.MeResponse{
		Subject:     "",
		Roles:       []string{},
		Permissions: permissions,
	}
}

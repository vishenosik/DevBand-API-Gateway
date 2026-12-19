package middleware

import (
	"net/http"

	"github.com/go-chi/render"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

// RequireAuth is Chi middleware that requires verified claims when auth is enabled.
// Auth disabled (no AuthEnabled flag) passes. AuthEnabled without claims yields plain 401.
// Put this before Require so a missing token is 401 rather than 403.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rbac.AuthEnabled(r.Context()) {
			if _, ok := rbac.ClaimsFromContext(r.Context()); !ok {
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequirePermissions is Chi middleware that allows the request when the context has permission.
// Auth disabled (no claims, not AuthEnabled) passes. Anonymous with AuthEnabled is JSON 403.
// A valid token without the permission yields JSON 403.
func RequirePermissions(permissions ...*rbac.Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rbac.HasPermissions(r.Context(), permissions) {
				next.ServeHTTP(w, r)
				return
			}

			status, resp := dto.FromError(r.Context(), xerrors.ErrPermission)
			render.Status(r, status)
			render.JSON(w, r, resp)
		})
	}
}

// RequireAnyPermission allows the request when the context has any of the given permissions.
func RequireAnyPermission(permissions ...*rbac.Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rbac.HasAnyPermissions(r.Context(), permissions) {
				next.ServeHTTP(w, r)
				return
			}

			status, resp := dto.FromError(r.Context(), xerrors.ErrPermission)
			render.Status(r, status)
			render.JSON(w, r, resp)
		})
	}
}

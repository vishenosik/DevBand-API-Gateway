package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const (
	authorizationHeader = "Authorization"
	bearerPrefix        = "bearer "
	accessTokenQuery    = "access_token"
)

// Auth returns Chi middleware that parses an OIDC JWT when verifier is non-nil.
// When verifier is nil, the middleware is a no-op (auth disabled).
// When verifier is set, the request is marked AuthEnabled; a valid Bearer or
// access_token query is stored as claims. Missing or invalid tokens are logged
// and the request continues without claims — RequireAuth enforces login.
// Public paths (healthz, build, keycloak, auth) are registered outside this middleware.
func Auth(verifier repositories.TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if verifier == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := rbac.WithAuthEnabled(r.Context())
			raw := extractAccessToken(r)
			if raw != "" {
				claims, err := verifier.Verify(r.Context(), raw)
				if err != nil {
					slog.DebugContext(ctx, "auth: token rejected", logs.Error(err))
				} else {
					next.ServeHTTP(w, r.WithContext(rbac.WithClaims(ctx, claims)))
					return
				}
			} else {
				slog.DebugContext(ctx, "auth: token missing")
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractAccessToken(r *http.Request) string {
	if h := r.Header.Get(authorizationHeader); len(h) > len(bearerPrefix) &&
		strings.EqualFold(h[:len(bearerPrefix)], bearerPrefix) {
		return strings.TrimSpace(h[len(bearerPrefix):])
	}
	return strings.TrimSpace(r.URL.Query().Get(accessTokenQuery))
}

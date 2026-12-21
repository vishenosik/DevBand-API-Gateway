//nolint:containedctx
package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/rest/dto"
)

func TestRequire(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		ctx        context.Context
		permission *rbac.Permission
		wantStatus int
		wantJSON   bool
	}{
		{
			name:       "auth off passes",
			ctx:        context.Background(),
			permission: rbac.PermissionTelegramSettings,
			wantStatus: http.StatusOK,
		},
		{
			name: "admin allowed",
			ctx: rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
				Subject: "u",
				Roles:   rbac.Roles{rbac.RoleAdmin},
			}),
			permission: rbac.PermissionTelegramSettings,
			wantStatus: http.StatusOK,
		},
		{
			name: "viewer denied telegram",
			ctx: rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
				Subject: "u",
				Roles:   rbac.Roles{rbac.RoleServicesViewer},
			}),
			permission: rbac.PermissionTelegramSettings,
			wantStatus: http.StatusForbidden,
			wantJSON:   true,
		},
		{
			name: "empty roles fail closed",
			ctx: rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
				Subject: "u",
			}),
			permission: rbac.PermissionServicesView,
			wantStatus: http.StatusForbidden,
			wantJSON:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/telegram/bot", nil).WithContext(tc.ctx)
			rec := httptest.NewRecorder()
			RequirePermissions(tc.permission)(okHandler).ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code)
			if !tc.wantJSON {
				return
			}
			require.Contains(t, rec.Header().Get("Content-Type"), "application/json")
			var body dto.ErrorResponse
			require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
			require.Equal(t, http.StatusForbidden, body.Code)
			require.NotEmpty(t, body.Message)
			require.NotEmpty(t, body.Details)
		})
	}
}

func TestRequireAuth(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		ctx        context.Context
		wantStatus int
	}{
		{
			name:       "auth off passes",
			ctx:        context.Background(),
			wantStatus: http.StatusOK,
		},
		{
			name:       "auth enabled no claims is 401",
			ctx:        rbac.WithAuthEnabled(context.Background()),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "claims present pass",
			ctx: rbac.WithClaims(rbac.WithAuthEnabled(context.Background()), &rbac.OIDCClaims{
				Subject: "u",
			}),
			wantStatus: http.StatusOK,
		},
		{
			name: "claims without auth-enabled flag pass",
			ctx: rbac.WithClaims(context.Background(), &rbac.OIDCClaims{
				Subject: "u",
			}),
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/push/vapid-public-key", nil).WithContext(tc.ctx)
			rec := httptest.NewRecorder()
			RequireAuth(okHandler).ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantStatus == http.StatusUnauthorized {
				require.NotContains(t, rec.Header().Get("Content-Type"), "application/json")
			}
		})
	}
}

func TestRequireAfterAuth_401Vs403(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		verifier   repositories.TokenVerifier
		header     string
		wantStatus int
		wantJSON   bool
	}{
		{
			name:       "auth off passes",
			verifier:   nil,
			wantStatus: http.StatusOK,
		},
		{
			name: "missing token is 401",
			verifier: &stubVerifier{claims: &rbac.OIDCClaims{
				Subject: "u",
				Roles:   rbac.Roles{rbac.RoleAdmin},
			}},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid token is 401",
			verifier:   &stubVerifier{err: errors.New("bad token")},
			header:     "Bearer bad",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name: "valid token without permission is 403",
			verifier: &stubVerifier{claims: &rbac.OIDCClaims{
				Subject: "u",
				Roles:   rbac.Roles{rbac.RoleServicesViewer},
			}},
			header:     "Bearer good",
			wantStatus: http.StatusForbidden,
			wantJSON:   true,
		},
		{
			name: "valid token with permission is 200",
			verifier: &stubVerifier{claims: &rbac.OIDCClaims{
				Subject: "u",
				Roles:   rbac.Roles{rbac.RoleAdmin},
			}},
			header:     "Bearer good",
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/telegram/bot", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			chain := Auth(tc.verifier)(RequireAuth(RequirePermissions(rbac.PermissionTelegramSettings)(okHandler)))
			chain.ServeHTTP(rec, req)
			require.Equal(t, tc.wantStatus, rec.Code)
			if tc.wantJSON {
				require.Contains(t, rec.Header().Get("Content-Type"), "application/json")
			}
			if tc.wantStatus == http.StatusUnauthorized {
				require.NotContains(t, rec.Header().Get("Content-Type"), "application/json")
			}
		})
	}
}

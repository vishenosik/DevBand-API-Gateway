package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/rbac"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type stubVerifier struct {
	claims *rbac.OIDCClaims
	err    error
	seen   string
}

func (s *stubVerifier) Verify(_ context.Context, rawToken string) (*rbac.OIDCClaims, error) {
	s.seen = rawToken
	return s.claims, s.err
}

func TestAuthMiddleware(t *testing.T) {
	t.Parallel()

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sub := rbac.SubjectFromContext(r.Context())
		w.Header().Set("X-Subject", sub)
		if rbac.AuthEnabled(r.Context()) {
			w.Header().Set("X-Auth-Enabled", "1")
		}
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name            string
		verifier        *stubVerifier
		method          string
		path            string
		header          string
		query           string
		wantStatus      int
		wantSub         string
		wantToken       string
		wantAuthEnabled bool
	}{
		{
			name:       "disabled passes through",
			verifier:   nil,
			method:     http.MethodGet,
			path:       "/api/graphql",
			wantStatus: http.StatusOK,
		},
		{
			name:            "missing token continues without claims",
			verifier:        &stubVerifier{claims: &rbac.OIDCClaims{Subject: "u1"}},
			method:          http.MethodGet,
			path:            "/api/graphql",
			wantStatus:      http.StatusOK,
			wantAuthEnabled: true,
		},
		{
			name:            "invalid token continues without claims",
			verifier:        &stubVerifier{err: errors.New("bad token")},
			method:          http.MethodGet,
			path:            "/api/graphql",
			header:          "Bearer bad",
			wantStatus:      http.StatusOK,
			wantToken:       "bad",
			wantAuthEnabled: true,
		},
		{
			name:            "bearer ok",
			verifier:        &stubVerifier{claims: &rbac.OIDCClaims{Subject: "user-42"}},
			method:          http.MethodPost,
			path:            "/api/assistant/ask",
			header:          "Bearer good-token",
			wantStatus:      http.StatusOK,
			wantSub:         "user-42",
			wantToken:       "good-token",
			wantAuthEnabled: true,
		},
		{
			name:            "query token ok",
			verifier:        &stubVerifier{claims: &rbac.OIDCClaims{Subject: "from-query"}},
			method:          http.MethodGet,
			path:            "/api/ws",
			query:           "access_token=query-token",
			wantStatus:      http.StatusOK,
			wantSub:         "from-query",
			wantToken:       "query-token",
			wantAuthEnabled: true,
		},
		{
			name:            "bearer preferred over query",
			verifier:        &stubVerifier{claims: &rbac.OIDCClaims{Subject: "from-header"}},
			method:          http.MethodGet,
			path:            "/api/ws",
			header:          "Bearer header-token",
			query:           "access_token=query-token",
			wantStatus:      http.StatusOK,
			wantSub:         "from-header",
			wantToken:       "header-token",
			wantAuthEnabled: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			url := tc.path
			if tc.query != "" {
				url += "?" + tc.query
			}
			req := httptest.NewRequest(tc.method, url, nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()

			var verifier repositories.TokenVerifier
			if tc.verifier != nil {
				verifier = tc.verifier
			}
			Auth(verifier)(okHandler).ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			require.Equal(t, tc.wantSub, rec.Header().Get("X-Subject"))
			if tc.wantAuthEnabled {
				require.Equal(t, "1", rec.Header().Get("X-Auth-Enabled"))
			} else {
				require.Empty(t, rec.Header().Get("X-Auth-Enabled"))
			}
			if tc.wantToken != "" {
				require.Equal(t, tc.wantToken, tc.verifier.seen)
			}
		})
	}
}

func TestExtractAccessToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		query  string
		want   string
	}{
		{name: "bearer", header: "Bearer abc", want: "abc"},
		{name: "bearer case", header: "bearer xyz", want: "xyz"},
		{name: "empty", want: ""},
		{name: "not bearer", header: "Basic x", want: ""},
		{name: "query", query: "access_token=from-query", want: "from-query"},
		{name: "header preferred", header: "Bearer from-header", query: "access_token=from-query", want: "from-header"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			url := "/api/ws"
			if tc.query != "" {
				url += "?" + tc.query
			}
			req := httptest.NewRequest(http.MethodGet, url, nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			require.Equal(t, tc.want, extractAccessToken(req))
		})
	}
}

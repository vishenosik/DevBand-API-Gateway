package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

func TestProberExpectedHTTPStatusCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		expected       []int32
		responseStatus int
		wantStatus     entities.CheckStatus
	}{
		{
			name:           "empty expects 200 and response 200 is ok",
			expected:       nil,
			responseStatus: http.StatusOK,
			wantStatus:     entities.CheckStatusOK,
		},
		{
			name:           "explicit 200 and response 200 is ok",
			expected:       []int32{200},
			responseStatus: http.StatusOK,
			wantStatus:     entities.CheckStatusOK,
		},
		{
			name:           "empty plus response 403 is error",
			expected:       nil,
			responseStatus: http.StatusForbidden,
			wantStatus:     entities.CheckStatusError,
		},
		{
			name:           "expected 403 and response 403 is ok",
			expected:       []int32{403},
			responseStatus: http.StatusForbidden,
			wantStatus:     entities.CheckStatusOK,
		},
		{
			name:           "expected 403 and response 200 is error",
			expected:       []int32{403},
			responseStatus: http.StatusOK,
			wantStatus:     entities.CheckStatusError,
		},
		{
			name:           "expected 200 and 403 accepts 403",
			expected:       []int32{200, 403},
			responseStatus: http.StatusForbidden,
			wantStatus:     entities.CheckStatusOK,
		},
		{
			name:           "expected 200 and 403 accepts 200",
			expected:       []int32{200, 403},
			responseStatus: http.StatusOK,
			wantStatus:     entities.CheckStatusOK,
		},
		{
			name:           "expected 200 and 403 rejects 401",
			expected:       []int32{200, 403},
			responseStatus: http.StatusUnauthorized,
			wantStatus:     entities.CheckStatusError,
		},
		{
			name:           "expected 204 and response 204 is ok",
			expected:       []int32{204},
			responseStatus: http.StatusNoContent,
			wantStatus:     entities.CheckStatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.responseStatus)
			}))
			t.Cleanup(server.Close)

			got := NewProber().Probe(context.Background(), repositories.ProbeRequest{
				URL:                     server.URL,
				Timeout:                 time.Second,
				ExpectedHTTPStatusCodes: tc.expected,
			})

			require.Equal(t, tc.wantStatus, got.Status)
			require.NotNil(t, got.HTTPStatusCode)
			require.Equal(t, int32(tc.responseStatus), *got.HTTPStatusCode)
			if tc.wantStatus == entities.CheckStatusError {
				require.NotNil(t, got.ErrorMessage)
				require.Contains(t, *got.ErrorMessage, "unexpected status code")
				return
			}
			require.Nil(t, got.ErrorMessage)
		})
	}
}

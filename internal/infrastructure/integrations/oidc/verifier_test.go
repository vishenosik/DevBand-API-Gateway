package oidc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVerifyAudience(t *testing.T) {
	t.Parallel()

	const clientID = "devband"

	tests := []struct {
		name    string
		aud     audience
		azp     string
		wantErr bool
	}{
		{name: "aud matches", aud: audience{clientID}, wantErr: false},
		{name: "aud among many", aud: audience{"account", clientID}, wantErr: false},
		{name: "azp matches", aud: audience{"account"}, azp: clientID, wantErr: false},
		{name: "neither matches", aud: audience{"account"}, azp: "other", wantErr: true},
		{name: "empty", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := verifyAudience(clientID, tc.aud, tc.azp)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAudienceUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want audience
	}{
		{name: "string", raw: `"devband"`, want: audience{"devband"}},
		{name: "array", raw: `["account","devband"]`, want: audience{"account", "devband"}},
		{name: "null", raw: `null`, want: nil},
		{name: "empty string", raw: `""`, want: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got audience
			require.NoError(t, got.UnmarshalJSON([]byte(tc.raw)))
			require.Equal(t, tc.want, got)
		})
	}
}

func TestNewRequiresConfig(t *testing.T) {
	t.Parallel()

	_, err := New(context.Background(), Config{}, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "issuer URL")

	_, err = New(context.Background(), Config{IssuerURL: "http://localhost/realms/x"}, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "client ID")
}

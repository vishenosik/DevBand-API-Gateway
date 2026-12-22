package keycloak

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

func TestIssuerURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		base  string
		realm string
		want  string
	}{
		{name: "basic", base: "http://localhost:8155", realm: "devband", want: "http://localhost:8155/realms/devband"},
		{name: "trailing slash", base: "http://localhost:8155/", realm: "devband", want: "http://localhost:8155/realms/devband"},
		{name: "spaces", base: " http://localhost:8155 ", realm: " devband ", want: "http://localhost:8155/realms/devband"},
		{name: "empty url", base: "", realm: "devband", want: ""},
		{name: "empty realm", base: "http://localhost:8155", realm: "", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, IssuerURL(tc.base, tc.realm))
		})
	}
}

func TestNewPublicSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  config.KeycloakAuthConfig
		want PublicSettings
	}{
		{
			name: "empty url disables login",
			cfg:  config.KeycloakAuthConfig{Realm: "devband", ClientID: "devband"},
			want: PublicSettings{},
		},
		{
			name: "public settings",
			cfg: config.KeycloakAuthConfig{
				URL:      "https://kc.example:8155/",
				Realm:    "devband",
				ClientID: "spa",
			},
			want: PublicSettings{
				URL:      "https://kc.example:8155",
				Realm:    "devband",
				ClientID: "spa",
			},
		},
		{
			name: "defaults realm and client when url is set",
			cfg:  config.KeycloakAuthConfig{URL: " https://kc.example "},
			want: PublicSettings{
				URL:      "https://kc.example",
				Realm:    config.DefaultKeycloakRealm,
				ClientID: config.DefaultKeycloakClientID,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, NewPublicSettings(tc.cfg))
		})
	}
}

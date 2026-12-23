package zitadel

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
)

func TestNewPublicSettings(t *testing.T) {
	t.Parallel()

	require.Equal(t, PublicSettings{}, NewPublicSettings(config.ZitadelAuthConfig{}))

	got := NewPublicSettings(config.ZitadelAuthConfig{
		URL:      " https://zitadel.example ",
		OrgID:    " org-1 ",
		ClientID: "my-spa",
	})
	require.Equal(t, PublicSettings{
		URL:      "https://zitadel.example",
		OrgID:    "org-1",
		ClientID: "my-spa",
	}, got)

	got = NewPublicSettings(config.ZitadelAuthConfig{URL: "https://zitadel.example"})
	require.Equal(t, config.DefaultZitadelClientID, got.ClientID)
}

package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnvironmentIsDev(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  Environment
		want bool
	}{
		{name: "dev", env: "dev", want: true},
		{name: "production", env: "production", want: false},
		{name: "empty", env: "", want: false},
		{name: "uppercase DEV", env: "DEV", want: false},
		{name: "local", env: "local", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.env.IsDev())
		})
	}
}

func TestEnvironmentString(t *testing.T) {
	t.Parallel()

	require.Equal(t, "dev", Environment("dev").String())
	require.Empty(t, Environment("").String())
}

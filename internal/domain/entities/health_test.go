package entities

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHealthCheckHealthy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		h    *HealthCheck
		want bool
	}{
		{name: "no subsystems", h: &HealthCheck{}, want: true},
		{
			name: "all healthy",
			h: &HealthCheck{Subsystems: []SubsystemHealth{
				{Name: "postgres", Healthy: true},
				{Name: "keycloak", Healthy: true},
			}},
			want: true,
		},
		{
			name: "one unhealthy",
			h: &HealthCheck{Subsystems: []SubsystemHealth{
				{Name: "postgres", Healthy: true},
				{Name: "minio", Healthy: false},
			}},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.h.Healthy())
		})
	}
}

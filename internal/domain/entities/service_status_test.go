package entities

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAggregateStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		total      int
		successful int
		want       ServiceStatus
	}{
		{name: "no probes", total: 0, successful: 0, want: ServiceStatusUnknown},
		{name: "no probes ignores successes", total: 0, successful: 3, want: ServiceStatusUnknown},
		{name: "all successful", total: 3, successful: 3, want: ServiceStatusHealthy},
		{name: "single probe ok", total: 1, successful: 1, want: ServiceStatusHealthy},
		{name: "all failed", total: 3, successful: 0, want: ServiceStatusDown},
		{name: "single probe failed", total: 1, successful: 0, want: ServiceStatusDown},
		{name: "partial success", total: 3, successful: 1, want: ServiceStatusDegraded},
		{name: "almost all successful", total: 5, successful: 4, want: ServiceStatusDegraded},
		{name: "successful exceeds total", total: 2, successful: 3, want: ServiceStatusDegraded},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, AggregateStatus(tc.total, tc.successful))
		})
	}
}

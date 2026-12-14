package gqlmapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func TestAvailabilityBucket(t *testing.T) {
	t.Parallel()

	started := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)
	ended := time.Date(2024, 6, 1, 10, 5, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.AvailabilityBucketResult
		want *generated.AvailabilityBucket
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.AvailabilityBucketResult{
				StartedAt:    started,
				EndedAt:      ended,
				Status:       entities.ServiceStatusHealthy,
				RunCount:     10,
				HealthyCount: 9,
				LatencyMsAvg: new(int32(12)),
				LatencyMsMax: new(int32(40)),
			},
			want: &generated.AvailabilityBucket{
				StartedAt:    started,
				EndedAt:      ended,
				Status:       generated.ServiceStatusHealthy,
				RunCount:     10,
				HealthyCount: 9,
				LatencyMsAvg: new(12),
				LatencyMsMax: new(40),
			},
		},
		{
			name: "nil latency",
			in: &common.AvailabilityBucketResult{
				StartedAt: started,
				EndedAt:   ended,
				Status:    entities.ServiceStatusDown,
			},
			want: &generated.AvailabilityBucket{
				StartedAt: started,
				EndedAt:   ended,
				Status:    generated.ServiceStatusDown,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, AvailabilityBucket(tc.in))
		})
	}
}

func TestServiceAvailability(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	from := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 6, 2, 0, 0, 0, 0, time.UTC)
	bucket := &common.AvailabilityBucketResult{
		StartedAt: from,
		EndedAt:   to,
		Status:    entities.ServiceStatusDegraded,
		RunCount:  4,
	}

	tests := []struct {
		name string
		in   *common.ServiceAvailabilityResult
		want *generated.ServiceAvailability
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps buckets",
			in: &common.ServiceAvailabilityResult{
				ServiceID:     serviceID,
				From:          from,
				To:            to,
				BucketSec:     300,
				UptimePercent: 99.5,
				Buckets:       []*common.AvailabilityBucketResult{bucket},
			},
			want: &generated.ServiceAvailability{
				ServiceID:     serviceID.String(),
				From:          from,
				To:            to,
				BucketSec:     300,
				UptimePercent: 99.5,
				Buckets:       []*generated.AvailabilityBucket{AvailabilityBucket(bucket)},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceAvailability(tc.in))
		})
	}
}

func TestAvailabilityCollections(t *testing.T) {
	t.Parallel()

	require.Equal(t, []*generated.AvailabilityBucket{}, AvailabilityBuckets(nil))
	require.Equal(t, []*generated.ServiceAvailability{}, ServicesAvailability(nil))

	item := &common.ServiceAvailabilityResult{ServiceID: uuid.Must(uuid.NewV7())}
	require.Equal(t, []*generated.ServiceAvailability{ServiceAvailability(item)}, ServicesAvailability([]*common.ServiceAvailabilityResult{item}))
}

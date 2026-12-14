package monitoring

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestUseCase_GetServiceState(t *testing.T) {
	t.Parallel()

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
		state := &entities.ServiceState{
			ServiceID:           serviceID,
			Status:              entities.ServiceStatusHealthy,
			LastCheckAt:         now,
			LastSuccessAt:       now,
			ActiveHostID:        uuid.Must(uuid.NewV7()),
			ActiveEndpointID:    uuid.Must(uuid.NewV7()),
			ConsecutiveFailures: 0,
			UpdatedAt:           now,
		}
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		stateRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return(state, nil).Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServiceState(context.Background(), &query.GetServiceStateQuery{ServiceID: serviceID})
		require.NoError(t, err)
		require.Equal(t, state.ServiceID, got.ServiceID)
		require.Equal(t, state.Status, got.Status)
		require.Equal(t, state.LastCheckAt, got.LastCheckAt)
		require.Equal(t, state.ActiveHostID, got.ActiveHostID)
		require.Equal(t, state.ConsecutiveFailures, got.ConsecutiveFailures)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		stateRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServiceState(context.Background(), &query.GetServiceStateQuery{ServiceID: serviceID})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})

	t.Run("other error", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		cause := errors.New("db down")
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		stateRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return(nil, cause).Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServiceState(context.Background(), &query.GetServiceStateQuery{ServiceID: serviceID})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestUseCase_GetLatestCheckResults(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	item := &entities.CheckResult{
		ID:         uuid.Must(uuid.NewV7()),
		ServiceID:  serviceID,
		HostID:     uuid.Must(uuid.NewV7()),
		EndpointID: uuid.Must(uuid.NewV7()),
		CheckRunID: uuid.Must(uuid.NewV7()),
		URL:        "https://example.com/health",
		Status:     entities.CheckStatusOK,
		Latency:    15 * time.Millisecond,
		CheckedAt:  time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
	}

	t.Run("custom limit", func(t *testing.T) {
		t.Parallel()

		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().FindLatestByServiceID(mock.Anything, serviceID, int32(10)).Return([]*entities.CheckResult{item}, nil).Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetLatestCheckResults(context.Background(), &query.GetLatestCheckResultsQuery{
			ServiceID: serviceID,
			Limit:     10,
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, item.ID, got[0].ID)
		require.Equal(t, item.URL, got[0].URL)
		require.Equal(t, item.Status, got[0].Status)
		require.NotNil(t, got[0].LatencyMs)
		require.Equal(t, int32(15), *got[0].LatencyMs)
	})

	tests := []struct {
		name  string
		limit int32
	}{
		{name: "zero uses default 50", limit: 0},
		{name: "negative uses default 50", limit: -1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stateRepo := mocks.NewMockServiceStateRepository(t)
			checkRepo := mocks.NewMockCheckResultRepository(t)
			checkRepo.EXPECT().FindLatestByServiceID(mock.Anything, serviceID, int32(50)).Return([]*entities.CheckResult{item}, nil).Once()

			got, err := NewUseCase(stateRepo, checkRepo).GetLatestCheckResults(context.Background(), &query.GetLatestCheckResultsQuery{
				ServiceID: serviceID,
				Limit:     tc.limit,
			})
			require.NoError(t, err)
			require.Len(t, got, 1)
		})
	}

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("query failed")
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().FindLatestByServiceID(mock.Anything, serviceID, int32(50)).Return(nil, cause).Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetLatestCheckResults(context.Background(), &query.GetLatestCheckResultsQuery{
			ServiceID: serviceID,
			Limit:     0,
		})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestUseCase_GetServicesAvailability(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	from := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)

	t.Run("empty service IDs", func(t *testing.T) {
		t.Parallel()

		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)

		got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
			ServiceIDs: nil,
			From:       from,
			To:         from.Add(2 * time.Hour),
		})
		require.NoError(t, err)
		require.Empty(t, got)
	})

	validationTests := []struct {
		name string
		from time.Time
		to   time.Time
	}{
		{name: "to before from", from: from, to: from.Add(-time.Second)},
		{name: "to equal from", from: from, to: from},
		{name: "window less than 1 minute", from: from, to: from.Add(59 * time.Second)},
		{name: "window greater than 7 days", from: from, to: from.Add(7*24*time.Hour + time.Second)},
	}
	for _, tc := range validationTests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stateRepo := mocks.NewMockServiceStateRepository(t)
			checkRepo := mocks.NewMockCheckResultRepository(t)

			got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
				ServiceIDs: []uuid.UUID{serviceID},
				From:       tc.from,
				To:         tc.to,
			})
			require.Error(t, err)
			require.True(t,
				errors.Is(err, xerrors.AvailabilityToMustBeAfterFromError()) ||
					errors.Is(err, xerrors.AvailabilityWindowTooShortError()) ||
					errors.Is(err, xerrors.AvailabilityWindowTooLongError()),
			)
			require.Nil(t, got)
		})
	}

	bucketTests := []struct {
		name   string
		window time.Duration
		want   int32
	}{
		{name: "2h uses 60s", window: 2 * time.Hour, want: 60},
		{name: "12h uses 300s", window: 12 * time.Hour, want: 300},
		{name: "48h uses 900s", window: 48 * time.Hour, want: 900},
		{name: "7d uses 3600s", window: 7 * 24 * time.Hour, want: 3600},
	}
	for _, tc := range bucketTests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			to := from.Add(tc.window)
			stateRepo := mocks.NewMockServiceStateRepository(t)
			checkRepo := mocks.NewMockCheckResultRepository(t)
			checkRepo.EXPECT().
				FindAvailabilityBuckets(mock.Anything, []uuid.UUID{serviceID}, from, to, tc.want).
				Return(nil, nil).
				Once()

			got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
				ServiceIDs: []uuid.UUID{serviceID},
				From:       from,
				To:         to,
			})
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, tc.want, got[0].BucketSec)
		})
	}

	t.Run("fill gaps covers full window", func(t *testing.T) {
		t.Parallel()

		to := from.Add(2 * time.Hour)
		bucketStart := from.Add(30 * time.Minute)
		latencyAvg := int32(12)
		latencyMax := int32(40)
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().
			FindAvailabilityBuckets(mock.Anything, []uuid.UUID{serviceID}, from, to, int32(60)).
			Return([]repositories.AvailabilityBucketRow{{
				ServiceID:    serviceID,
				BucketStart:  bucketStart,
				RunTotal:     3,
				RunHealthy:   3,
				LatencyAvgMs: &latencyAvg,
				LatencyMaxMs: &latencyMax,
			}}, nil).
			Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
			ServiceIDs: []uuid.UUID{serviceID},
			From:       from,
			To:         to,
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Len(t, got[0].Buckets, 120)

		var filled *common.AvailabilityBucketResult
		unknownCount := 0
		for _, bucket := range got[0].Buckets {
			require.Equal(t, bucket.StartedAt.Add(time.Minute), bucket.EndedAt)
			if bucket.StartedAt.Equal(bucketStart) {
				filled = bucket
				continue
			}
			require.Equal(t, entities.ServiceStatusUnknown, bucket.Status)
			require.Zero(t, bucket.RunCount)
			require.Zero(t, bucket.HealthyCount)
			require.Nil(t, bucket.LatencyMsAvg)
			require.Nil(t, bucket.LatencyMsMax)
			unknownCount++
		}
		require.Equal(t, 119, unknownCount)
		require.NotNil(t, filled)
		require.Equal(t, entities.ServiceStatusHealthy, filled.Status)
		require.Equal(t, int32(3), filled.RunCount)
		require.Equal(t, int32(3), filled.HealthyCount)
		require.Equal(t, latencyAvg, *filled.LatencyMsAvg)
		require.Equal(t, latencyMax, *filled.LatencyMsMax)
		require.Equal(t, 100.0, got[0].UptimePercent)
	})

	t.Run("worst status down wins", func(t *testing.T) {
		t.Parallel()

		to := from.Add(time.Minute)
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().
			FindAvailabilityBuckets(mock.Anything, []uuid.UUID{serviceID}, from, to, int32(60)).
			Return([]repositories.AvailabilityBucketRow{{
				ServiceID:   serviceID,
				BucketStart: from,
				RunTotal:    6,
				RunHealthy:  2,
				RunDegraded: 3,
				RunDown:     1,
			}}, nil).
			Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
			ServiceIDs: []uuid.UUID{serviceID},
			From:       from,
			To:         to,
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Len(t, got[0].Buckets, 1)
		require.Equal(t, entities.ServiceStatusDown, got[0].Buckets[0].Status)
	})

	t.Run("uptime 2 healthy of 4 runs is 50", func(t *testing.T) {
		t.Parallel()

		to := from.Add(time.Minute)
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().
			FindAvailabilityBuckets(mock.Anything, []uuid.UUID{serviceID}, from, to, int32(60)).
			Return([]repositories.AvailabilityBucketRow{{
				ServiceID:   serviceID,
				BucketStart: from,
				RunTotal:    4,
				RunHealthy:  2,
				RunDegraded: 2,
			}}, nil).
			Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
			ServiceIDs: []uuid.UUID{serviceID},
			From:       from,
			To:         to,
		})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, 50.0, got[0].UptimePercent)
		require.Equal(t, entities.ServiceStatusDegraded, got[0].Buckets[0].Status)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("query failed")
		to := from.Add(time.Minute)
		stateRepo := mocks.NewMockServiceStateRepository(t)
		checkRepo := mocks.NewMockCheckResultRepository(t)
		checkRepo.EXPECT().
			FindAvailabilityBuckets(mock.Anything, []uuid.UUID{serviceID}, from, to, int32(60)).
			Return(nil, cause).
			Once()

		got, err := NewUseCase(stateRepo, checkRepo).GetServicesAvailability(context.Background(), &query.GetServicesAvailabilityQuery{
			ServiceIDs: []uuid.UUID{serviceID},
			From:       from,
			To:         to,
		})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

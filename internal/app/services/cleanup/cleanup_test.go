package cleanup

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

func newTestScheduler(t *testing.T) gocron.Scheduler {
	t.Helper()
	scheduler, err := gocron.NewScheduler(gocron.WithLocation(time.UTC))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, scheduler.Shutdown())
	})
	return scheduler
}

func matchCutoff(retention time.Duration) any {
	return mock.MatchedBy(func(olderThan time.Time) bool {
		now := time.Now().UTC()
		earliest := now.Add(-retention - 5*time.Second)
		return !olderThan.After(now) && olderThan.After(earliest)
	})
}

func TestNew_defaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		interval      time.Duration
		retention     time.Duration
		wantInterval  time.Duration
		wantRetention time.Duration
	}{
		{
			name:          "zero values",
			wantInterval:  defaultInterval,
			wantRetention: defaultRetention,
		},
		{
			name:          "negative values",
			interval:      -time.Second,
			retention:     -time.Hour,
			wantInterval:  defaultInterval,
			wantRetention: defaultRetention,
		},
		{
			name:          "positive values kept",
			interval:      2 * time.Minute,
			retention:     24 * time.Hour,
			wantInterval:  2 * time.Minute,
			wantRetention: 24 * time.Hour,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := New(nil, tc.interval, tc.retention, nil).(*worker)
			require.Equal(t, tc.wantInterval, w.interval)
			require.Equal(t, tc.wantRetention, w.retention)
		})
	}
}

func TestClean_deletesOlderThanRetention(t *testing.T) {
	t.Parallel()

	const retention = time.Hour
	repo := mocks.NewMockCheckResultRepository(t)
	repo.EXPECT().
		DeleteStale(mock.Anything, matchCutoff(retention)).
		Return(int64(12), nil).
		Once()

	w := New(repo, time.Hour, retention, nil).(*worker)
	w.clean(context.Background())
}

func TestClean_stopsOnRepositoryError(t *testing.T) {
	t.Parallel()

	const retention = time.Hour
	repo := mocks.NewMockCheckResultRepository(t)
	repo.EXPECT().
		DeleteStale(mock.Anything, matchCutoff(retention)).
		Return(int64(0), errors.New("db down")).
		Once()

	w := New(repo, time.Hour, retention, nil).(*worker)
	require.NotPanics(t, func() {
		w.clean(context.Background())
	})
}

func TestRun_returnsWhenContextAlreadyCancelled(t *testing.T) {
	t.Parallel()

	repo := mocks.NewMockCheckResultRepository(t)
	w := New(repo, time.Hour, time.Hour, newTestScheduler(t))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := w.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

func TestRun_returnsWhenSchedulerNil(t *testing.T) {
	t.Parallel()

	w := New(nil, time.Hour, time.Hour, nil)
	err := w.Run(context.Background())
	require.EqualError(t, err, "cleanup scheduler is nil")
}

func TestRun_schedulesCleanupJob(t *testing.T) {
	t.Parallel()

	const retention = time.Hour
	repo := mocks.NewMockCheckResultRepository(t)
	repo.EXPECT().
		DeleteStale(mock.Anything, matchCutoff(retention)).
		Return(int64(0), nil).
		Once()

	scheduler := newTestScheduler(t)
	w := New(repo, time.Hour, retention, scheduler)

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	done := make(chan error, 1)
	go func() {
		done <- w.Run(ctx)
	}()

	require.Eventually(t, func() bool {
		return len(scheduler.Jobs()) == 1
	}, time.Second, 10*time.Millisecond)

	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
}

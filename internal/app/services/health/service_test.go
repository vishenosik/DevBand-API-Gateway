package health

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type fakePinger struct {
	name string
	ping func(context.Context) error
}

func (p *fakePinger) Name() string {
	return p.name
}

func (p *fakePinger) Ping(ctx context.Context) error {
	return p.ping(ctx)
}

func TestServiceCheck(t *testing.T) {
	t.Parallel()

	t.Run("reports healthy and unhealthy subsystems", func(t *testing.T) {
		t.Parallel()

		healthy := &fakePinger{name: "postgres", ping: func(context.Context) error { return nil }}
		unhealthy := &fakePinger{name: "minio", ping: func(context.Context) error { return errors.New("connection refused") }}

		got, err := New(healthy, nil, unhealthy).Check(context.Background())

		require.NoError(t, err)
		require.NotNil(t, got)
		require.ElementsMatch(t, []entities.SubsystemHealth{
			{Name: "postgres", Healthy: true},
			{Name: "minio", Healthy: false},
		}, got.Subsystems)
		require.False(t, got.Healthy())
	})

	t.Run("all subsystems healthy", func(t *testing.T) {
		t.Parallel()

		postgres := &fakePinger{name: "postgres", ping: func(context.Context) error { return nil }}
		keycloak := &fakePinger{name: "keycloak", ping: func(context.Context) error { return nil }}
		minio := &fakePinger{name: "minio", ping: func(context.Context) error { return nil }}

		got, err := New(postgres, keycloak, minio).Check(context.Background())

		require.NoError(t, err)
		require.True(t, got.Healthy())
		require.ElementsMatch(t, []entities.SubsystemHealth{
			{Name: "postgres", Healthy: true},
			{Name: "keycloak", Healthy: true},
			{Name: "minio", Healthy: true},
		}, got.Subsystems)
	})

	t.Run("nil pingers are skipped", func(t *testing.T) {
		t.Parallel()

		got, err := New(nil, nil).Check(context.Background())

		require.NoError(t, err)
		require.NotNil(t, got)
		require.Empty(t, got.Subsystems)
		require.True(t, got.Healthy())
	})

	t.Run("ping context has health check timeout", func(t *testing.T) {
		t.Parallel()

		deadlineSeen := make(chan time.Time, 1)
		pinger := &fakePinger{
			name: "postgres",
			ping: func(ctx context.Context) error {
				deadline, ok := ctx.Deadline()
				if ok {
					deadlineSeen <- deadline
				}
				return nil
			},
		}

		got, err := New(pinger).Check(context.Background())

		require.NoError(t, err)
		select {
		case deadline := <-deadlineSeen:
			require.WithinDuration(t, time.Now().Add(healthCheckPingTimeout), deadline, 250*time.Millisecond)
		default:
			t.Fatal("ping context has no deadline")
		}
		require.Equal(t, []entities.SubsystemHealth{{Name: "postgres", Healthy: true}}, got.Subsystems)
	})

	t.Run("parent cancellation makes subsystem unhealthy", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		pinger := &fakePinger{
			name: "keycloak",
			ping: func(pingCtx context.Context) error {
				<-pingCtx.Done()
				return pingCtx.Err()
			},
		}

		got, err := New(pinger).Check(ctx)

		require.NoError(t, err)
		require.Equal(t, []entities.SubsystemHealth{{Name: "keycloak", Healthy: false}}, got.Subsystems)
	})
}

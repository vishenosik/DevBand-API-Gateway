package poller

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type pollerDeps struct {
	services  *mocks.MockServiceRepository
	hosts     *mocks.MockHostRepository
	endpoints *mocks.MockEndpointRepository
	states    *mocks.MockServiceStateRepository
	checks    *mocks.MockCheckResultRepository
	prober    *mocks.MockProber
	events    *mocks.MockEventPub
}

type pollFixture struct {
	service  *entities.Service
	host     *entities.Host
	endpoint *entities.Endpoint
}

func newWorker(t *testing.T, tick time.Duration) (*worker, pollerDeps) {
	t.Helper()
	deps := pollerDeps{
		services:  mocks.NewMockServiceRepository(t),
		hosts:     mocks.NewMockHostRepository(t),
		endpoints: mocks.NewMockEndpointRepository(t),
		states:    mocks.NewMockServiceStateRepository(t),
		checks:    mocks.NewMockCheckResultRepository(t),
		prober:    mocks.NewMockProber(t),
		events:    mocks.NewMockEventPub(t),
	}
	scheduler, err := gocron.NewScheduler(gocron.WithLocation(time.UTC))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, scheduler.Shutdown())
	})
	w := New(
		deps.services,
		deps.hosts,
		deps.endpoints,
		deps.states,
		deps.checks,
		deps.prober,
		deps.events,
		tick,
		scheduler,
	).(*worker)
	return w, deps
}

func serviceWithID(id uuid.UUID, interval, pingTimeout time.Duration, name string) *entities.Service {
	now := time.Now().UTC()
	return entities.NewService(entities.ServiceVariants{
		Name:         name,
		Description:  "public API",
		Enabled:      true,
		PingTimeout:  pingTimeout,
		PollInterval: interval,
	}, entities.Created(entities.Base{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
	}))
}

func newPollFixture() pollFixture {
	svc := entities.NewService(entities.ServiceVariants{
		Name:         "api-gateway",
		Description:  "public API",
		Enabled:      true,
		PingTimeout:  time.Second,
		PollInterval: time.Minute,
	})
	return pollFixture{
		service: svc,
		host: entities.NewHost(entities.HostVariants{
			ServiceID: svc.ID(),
			Value:     "https://example.com",
			SortOrder: 1,
			Enabled:   true,
		}),
		endpoint: entities.NewEndpoint(entities.EndpointVariants{
			ServiceID: svc.ID(),
			Name:      "health",
			Path:      "/health",
			Enabled:   true,
		}),
	}
}

func expectServiceTargets(deps pollerDeps, fx pollFixture) {
	deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{fx.host}, nil).Once()
	deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Endpoint{fx.endpoint}, nil).Once()
}

func okProbe() repositories.ProbeResponse {
	return repositories.ProbeResponse{
		Status:  entities.CheckStatusOK,
		Latency: 5 * time.Millisecond,
	}
}

func failProbe() repositories.ProbeResponse {
	msg := "timeout"
	return repositories.ProbeResponse{
		Status:       entities.CheckStatusTimeout,
		Latency:      20 * time.Millisecond,
		ErrorMessage: &msg,
	}
}

func isEvent[T events.DomainEvent]() any {
	return mock.MatchedBy(func(e events.DomainEvent) bool {
		_, ok := e.(T)
		return ok
	})
}

func TestNew_DefaultTick(t *testing.T) {
	t.Parallel()

	w, _ := newWorker(t, 0)
	require.Equal(t, 30*time.Second, w.tick)

	w, _ = newWorker(t, -time.Second)
	require.Equal(t, 30*time.Second, w.tick)

	w, _ = newWorker(t, 5*time.Second)
	require.Equal(t, 5*time.Second, w.tick)
}

func TestBuildURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		host string
		path string
		want string
	}{
		{name: "https prefix", host: "https://example.com", path: "/health", want: "https://example.com/health"},
		{name: "http prefix", host: "http://example.com", path: "/health", want: "http://example.com/health"},
		{name: "trailing slash on host", host: "https://example.com/", path: "/health", want: "https://example.com/health"},
		{name: "no scheme concat", host: "10.0.0.1", path: "/health", want: "10.0.0.1/health"},
		{name: "trim spaces", host: "  https://example.com  ", path: "  /health  ", want: "https://example.com/health"},
		{name: "http trailing slash", host: "http://example.com/", path: "/ready", want: "http://example.com/ready"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, buildURL(tc.host, tc.path))
		})
	}
}

func TestSeverityForStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status entities.ServiceStatus
		want   string
	}{
		{status: entities.ServiceStatusDown, want: "error"},
		{status: entities.ServiceStatusDegraded, want: "warn"},
		{status: entities.ServiceStatusHealthy, want: "info"},
		{status: entities.ServiceStatusUnknown, want: "info"},
	}

	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, severityForStatus(tc.status))
		})
	}
}

func TestFilterEnabledHosts(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	enabled := entities.NewHost(entities.HostVariants{ServiceID: serviceID, Value: "10.0.0.1", Enabled: true})
	disabled := entities.NewHost(entities.HostVariants{ServiceID: serviceID, Value: "10.0.0.2", Enabled: false})

	t.Run("mix", func(t *testing.T) {
		t.Parallel()
		got := filterEnabledHosts([]*entities.Host{enabled, disabled})
		require.Equal(t, []*entities.Host{enabled}, got)
	})

	t.Run("all disabled", func(t *testing.T) {
		t.Parallel()
		require.Empty(t, filterEnabledHosts([]*entities.Host{disabled}))
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		require.Empty(t, filterEnabledHosts(nil))
	})
}

func TestFilterEnabledEndpoints(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	enabled := entities.NewEndpoint(entities.EndpointVariants{ServiceID: serviceID, Name: "health", Path: "/health", Enabled: true})
	disabled := entities.NewEndpoint(entities.EndpointVariants{ServiceID: serviceID, Name: "ready", Path: "/ready", Enabled: false})

	t.Run("mix", func(t *testing.T) {
		t.Parallel()
		got := filterEnabledEndpoints([]*entities.Endpoint{enabled, disabled})
		require.Equal(t, []*entities.Endpoint{enabled}, got)
	})

	t.Run("all disabled", func(t *testing.T) {
		t.Parallel()
		require.Empty(t, filterEnabledEndpoints([]*entities.Endpoint{disabled}))
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		require.Empty(t, filterEnabledEndpoints(nil))
	})
}

func TestStartOffset(t *testing.T) {
	t.Parallel()

	interval := time.Minute
	id := uuid.Must(uuid.NewV7())

	offset := startOffset(id, interval)
	require.GreaterOrEqual(t, offset, time.Duration(0))
	require.Less(t, offset, interval)
	require.Equal(t, offset, startOffset(id, interval))

	other := uuid.Must(uuid.NewV7())
	if startOffset(id, interval) == startOffset(other, interval) {
		found := false
		for range 32 {
			other = uuid.Must(uuid.NewV7())
			if startOffset(id, interval) != startOffset(other, interval) {
				found = true
				break
			}
		}
		require.True(t, found, "expected at least one ID with a different offset")
	}

	require.Zero(t, startOffset(id, 0))
	require.Zero(t, startOffset(id, -time.Second))
}

func TestReconcile_FindAllEnabledError(t *testing.T) {
	t.Parallel()

	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return(nil, errors.New("db down")).Once()

	require.NotPanics(t, func() {
		w.reconcile(context.Background())
	})
	require.Empty(t, w.jobs)
}

func TestReconcile_NoEnabledHostsOrEndpoints(t *testing.T) {
	t.Parallel()

	fx := newPollFixture()
	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{fx.service}, nil).Once()

	require.NotPanics(t, func() {
		w.reconcile(context.Background())
	})
	require.Contains(t, w.jobs, fx.service.ID())
	require.Equal(t, fx.service.PollInterval(), w.jobs[fx.service.ID()].interval)
	deps.hosts.AssertNotCalled(t, "FindByServiceID")
	deps.endpoints.AssertNotCalled(t, "FindByServiceID")
}

func TestReconcile_SpreadsServicesWithSameInterval(t *testing.T) {
	t.Parallel()

	interval := time.Minute
	a := newPollFixture().service
	b := newPollFixture().service
	for i := 0; startOffset(a.ID(), interval) == startOffset(b.ID(), interval); i++ {
		require.Less(t, i, 32, "expected two service IDs with different offsets")
		b = newPollFixture().service
	}

	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{a, b}, nil).Once()

	w.reconcile(context.Background())
	require.Len(t, w.jobs, 2)
	require.Equal(t, interval, w.jobs[a.ID()].interval)
	require.Equal(t, interval, w.jobs[b.ID()].interval)
	require.NotEqual(t, startOffset(a.ID(), interval), startOffset(b.ID(), interval))
}

func TestReconcile_ReplacesJobWhenIntervalChanges(t *testing.T) {
	t.Parallel()

	fx := newPollFixture()
	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{fx.service}, nil).Once()

	w.reconcile(context.Background())
	first := w.jobs[fx.service.ID()]
	require.Equal(t, time.Minute, first.interval)

	updated := serviceWithID(fx.service.ID(), 2*time.Minute, time.Second, fx.service.Name())
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{updated}, nil).Once()

	w.reconcile(context.Background())
	second := w.jobs[fx.service.ID()]
	require.Equal(t, 2*time.Minute, second.interval)
	require.NotEqual(t, first.jobID, second.jobID)
	require.Equal(t, updated, second.service)
}

func TestReconcile_UpdatesCachedServiceWhenIntervalUnchanged(t *testing.T) {
	t.Parallel()

	fx := newPollFixture()
	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{fx.service}, nil).Once()

	w.reconcile(context.Background())
	first := w.jobs[fx.service.ID()]

	updated := serviceWithID(fx.service.ID(), fx.service.PollInterval(), 2*time.Second, "renamed")
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{updated}, nil).Once()

	w.reconcile(context.Background())
	second := w.jobs[fx.service.ID()]
	require.Equal(t, first.jobID, second.jobID)
	require.Equal(t, first.interval, second.interval)
	require.Equal(t, "renamed", second.service.Name())
	require.Equal(t, 2*time.Second, second.service.PingTimeout())
}

func TestReconcile_RemovesDisabledService(t *testing.T) {
	t.Parallel()

	keep := newPollFixture().service
	drop := newPollFixture().service
	w, deps := newWorker(t, time.Second)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{keep, drop}, nil).Once()

	w.reconcile(context.Background())
	require.Len(t, w.jobs, 2)

	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return([]*entities.Service{keep}, nil).Once()
	w.reconcile(context.Background())
	require.Len(t, w.jobs, 1)
	require.Contains(t, w.jobs, keep.ID())
	require.NotContains(t, w.jobs, drop.ID())
}

func TestRunServiceJob_MissingServiceIsNoop(t *testing.T) {
	t.Parallel()

	w, deps := newWorker(t, time.Second)
	w.runServiceJob(context.Background(), uuid.Must(uuid.NewV7()))
	deps.hosts.AssertNotCalled(t, "FindByServiceID")
}

func TestPollService(t *testing.T) {
	t.Parallel()

	t.Run("no enabled hosts skips writes", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		disabled := entities.NewHost(entities.HostVariants{
			ServiceID: fx.service.ID(),
			Value:     "https://example.com",
			Enabled:   false,
		})
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{disabled}, nil).Once()
		deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Endpoint{fx.endpoint}, nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
		deps.checks.AssertNotCalled(t, "CreateBatch")
		deps.states.AssertNotCalled(t, "Upsert")
	})

	t.Run("no enabled endpoints skips writes", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		disabled := entities.NewEndpoint(entities.EndpointVariants{
			ServiceID: fx.service.ID(),
			Name:      "health",
			Path:      "/health",
			Enabled:   false,
		})
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{fx.host}, nil).Once()
		deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Endpoint{disabled}, nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
		deps.checks.AssertNotCalled(t, "CreateBatch")
		deps.states.AssertNotCalled(t, "Upsert")
	})

	t.Run("disabled hosts and endpoints are skipped", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		disabledHost := entities.NewHost(entities.HostVariants{
			ServiceID: fx.service.ID(),
			Value:     "https://other.example",
			Enabled:   false,
		})
		disabledEP := entities.NewEndpoint(entities.EndpointVariants{
			ServiceID: fx.service.ID(),
			Name:      "ready",
			Path:      "/ready",
			Enabled:   false,
		})
		prev := &entities.ServiceState{
			ServiceID:           fx.service.ID(),
			Status:              entities.ServiceStatusHealthy,
			ConsecutiveFailures: 3,
		}
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{disabledHost, fx.host}, nil).Once()
		deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Endpoint{disabledEP, fx.endpoint}, nil).Once()
		deps.prober.EXPECT().Probe(mock.Anything, repositories.ProbeRequest{
			URL:                     "https://example.com/health",
			Timeout:                 fx.service.PingTimeout(),
			ExpectedHTTPStatusCodes: []int32{200},
		}).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.MatchedBy(func(results []*entities.CheckResult) bool {
			return len(results) == 1 && results[0].URL == "https://example.com/health"
		})).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(prev, nil).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.Anything).Return(nil).Once()
		deps.events.EXPECT().Publish(isEvent[events.ServiceStateUpdated]()).Return(nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
	})

	t.Run("all probes ok healthy resets failures no status change", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		prev := &entities.ServiceState{
			ServiceID:           fx.service.ID(),
			Status:              entities.ServiceStatusHealthy,
			ConsecutiveFailures: 4,
		}
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, repositories.ProbeRequest{
			URL:                     "https://example.com/health",
			Timeout:                 time.Second,
			ExpectedHTTPStatusCodes: []int32{200},
		}).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(prev, nil).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.MatchedBy(func(s *entities.ServiceState) bool {
			return s.Status == entities.ServiceStatusHealthy &&
				s.ConsecutiveFailures == 0 &&
				s.ActiveHostID == fx.host.ID() &&
				s.ActiveEndpointID == fx.endpoint.ID()
		})).Return(nil).Once()
		deps.events.EXPECT().Publish(isEvent[events.ServiceStateUpdated]()).Return(nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
		deps.events.AssertNumberOfCalls(t, "Publish", 1)
	})

	t.Run("mixed probes degraded increments failures", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		ready := entities.NewEndpoint(entities.EndpointVariants{
			ServiceID: fx.service.ID(),
			Name:      "ready",
			Path:      "/ready",
			Enabled:   true,
		})
		prev := &entities.ServiceState{
			ServiceID:           fx.service.ID(),
			Status:              entities.ServiceStatusDegraded,
			ConsecutiveFailures: 2,
		}
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{fx.host}, nil).Once()
		deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Endpoint{fx.endpoint, ready}, nil).Once()
		deps.prober.EXPECT().Probe(mock.Anything, repositories.ProbeRequest{
			URL:                     "https://example.com/health",
			Timeout:                 time.Second,
			ExpectedHTTPStatusCodes: []int32{200},
		}).Return(okProbe()).Once()
		deps.prober.EXPECT().Probe(mock.Anything, repositories.ProbeRequest{
			URL:                     "https://example.com/ready",
			Timeout:                 time.Second,
			ExpectedHTTPStatusCodes: []int32{200},
		}).Return(failProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.MatchedBy(func(results []*entities.CheckResult) bool {
			return len(results) == 2
		})).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(prev, nil).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.MatchedBy(func(s *entities.ServiceState) bool {
			return s.Status == entities.ServiceStatusDegraded && s.ConsecutiveFailures == 3
		})).Return(nil).Once()
		deps.events.EXPECT().Publish(isEvent[events.ServiceStateUpdated]()).Return(nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
		deps.events.AssertNumberOfCalls(t, "Publish", 1)
	})

	t.Run("all fail down increments failures", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		prev := &entities.ServiceState{
			ServiceID:           fx.service.ID(),
			Status:              entities.ServiceStatusDown,
			ConsecutiveFailures: 1,
		}
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(failProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(prev, nil).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.MatchedBy(func(s *entities.ServiceState) bool {
			return s.Status == entities.ServiceStatusDown &&
				s.ConsecutiveFailures == 2 &&
				s.ActiveHostID == uuid.Nil
		})).Return(nil).Once()
		deps.events.EXPECT().Publish(isEvent[events.ServiceStateUpdated]()).Return(nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
	})

	t.Run("previous not found publishes status changed", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(nil, xerrors.ErrNotFound).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.MatchedBy(func(s *entities.ServiceState) bool {
			return s.Status == entities.ServiceStatusHealthy && s.ConsecutiveFailures == 0
		})).Return(nil).Once()
		deps.events.EXPECT().Publish(isEvent[events.ServiceStateUpdated]()).Return(nil).Once()
		deps.events.EXPECT().Publish(mock.MatchedBy(func(e events.DomainEvent) bool {
			ev, ok := e.(events.ServiceStatusChanged)
			return ok &&
				ev.Status == entities.ServiceStatusHealthy &&
				ev.PreviousStatus == entities.ServiceStatusUnknown &&
				ev.Severity == "info"
		})).Return(nil).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
	})

	t.Run("previous state other error", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		cause := errors.New("state read failed")
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(nil, cause).Once()

		err := w.pollService(context.Background(), fx.service)
		require.ErrorIs(t, err, cause)
		deps.states.AssertNotCalled(t, "Upsert")
	})

	t.Run("create batch error", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		cause := errors.New("batch failed")
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(cause).Once()

		err := w.pollService(context.Background(), fx.service)
		require.ErrorIs(t, err, cause)
		deps.states.AssertNotCalled(t, "Upsert")
	})

	t.Run("upsert error", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		cause := errors.New("upsert failed")
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(nil, xerrors.ErrNotFound).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.Anything).Return(cause).Once()

		err := w.pollService(context.Background(), fx.service)
		require.ErrorIs(t, err, cause)
		deps.events.AssertNotCalled(t, "Publish")
	})

	t.Run("publish error is logged", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		prev := &entities.ServiceState{
			ServiceID: fx.service.ID(),
			Status:    entities.ServiceStatusHealthy,
		}
		w, deps := newWorker(t, time.Second)
		expectServiceTargets(deps, fx)
		deps.prober.EXPECT().Probe(mock.Anything, mock.Anything).Return(okProbe()).Once()
		deps.checks.EXPECT().CreateBatch(mock.Anything, mock.Anything).Return(nil).Once()
		deps.states.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(prev, nil).Once()
		deps.states.EXPECT().Upsert(mock.Anything, mock.Anything).Return(nil).Once()
		deps.events.EXPECT().Publish(mock.Anything).Return(errors.New("bus down")).Once()

		require.NoError(t, w.pollService(context.Background(), fx.service))
	})

	t.Run("host list error", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		cause := errors.New("hosts failed")
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(nil, cause).Once()

		err := w.pollService(context.Background(), fx.service)
		require.ErrorIs(t, err, cause)
	})

	t.Run("endpoint list error", func(t *testing.T) {
		t.Parallel()

		fx := newPollFixture()
		cause := errors.New("endpoints failed")
		w, deps := newWorker(t, time.Second)
		deps.hosts.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return([]*entities.Host{fx.host}, nil).Once()
		deps.endpoints.EXPECT().FindByServiceID(mock.Anything, fx.service.ID()).Return(nil, cause).Once()

		err := w.pollService(context.Background(), fx.service)
		require.ErrorIs(t, err, cause)
	})
}

func TestRun_CancelledAfterFirstPoll(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	w, deps := newWorker(t, 30*time.Second)

	err := w.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
	deps.services.AssertNotCalled(t, "FindAllEnabled")
}

func TestRun_ShortTimeoutShutsDown(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	w, deps := newWorker(t, time.Hour)
	deps.services.EXPECT().FindAllEnabled(mock.Anything).Return(nil, nil).Once()

	err := w.Run(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

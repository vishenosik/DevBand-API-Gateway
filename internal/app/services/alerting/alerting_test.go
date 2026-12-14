package alerting

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

func newAlerting(
	t *testing.T,
	services *mocks.MockServiceRepository,
	states *mocks.MockServiceStateRepository,
	alerts *mocks.MockAlertStateRepository,
	checks *mocks.MockCheckResultRepository,
	bus *mocks.MockEventPub,
	now time.Time,
) *service {
	t.Helper()
	return &service{
		services: services,
		states:   states,
		alerts:   alerts,
		checks:   checks,
		bus:      bus,
		now:      func() time.Time { return now },
	}
}

func sampleService(t *testing.T, afterFailures int32, muted bool, mutedUntil *time.Time) *entities.Service {
	t.Helper()
	return entities.NewService(entities.ServiceVariants{
		Name:               "api-gateway",
		Enabled:            true,
		PingTimeout:        time.Second,
		PollInterval:       time.Minute,
		AlertsMuted:        muted,
		AlertsMutedUntil:   mutedUntil,
		AlertAfterFailures: afterFailures,
	})
}

func sampleState(serviceID uuid.UUID, status entities.ServiceStatus, failures int32) *entities.ServiceState {
	return &entities.ServiceState{
		ServiceID:           serviceID,
		Status:              status,
		ConsecutiveFailures: failures,
		LastCheckAt:         time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:           time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestEvaluate(t *testing.T) {
	t.Parallel()

	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)

	t.Run("below threshold does not notify", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 3, false, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusDown, 2), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
		bus.AssertNotCalled(t, "Publish", mock.Anything)
		alerts.AssertNotCalled(t, "Upsert", mock.Anything, mock.Anything)
	})

	t.Run("threshold reached publishes incident", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 2, false, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusDown, 2), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)
		checks.EXPECT().FindLatestByServiceID(mock.Anything, svc.ID(), int32(50)).Return([]*entities.CheckResult{
			{CheckRunID: uuid.Must(uuid.NewV7()), URL: "https://a/health", Status: entities.CheckStatusError},
		}, nil)
		bus.EXPECT().Publish(mock.MatchedBy(func(event events.DomainEvent) bool {
			alert, ok := event.(events.ServiceAlert)
			return ok && alert.Kind == events.AlertKindIncident && alert.Status == entities.ServiceStatusDown
		})).Return(nil)
		alerts.EXPECT().Upsert(mock.Anything, mock.MatchedBy(func(state *entities.AlertState) bool {
			return state.ServiceID == svc.ID() && !state.NotifiedAt.IsZero()
		})).Return(nil)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
	})

	t.Run("already notified incident does not repeat", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, false, nil)
		notified := now.Add(-time.Minute)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusDegraded, 4), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(&entities.AlertState{
			ServiceID:      svc.ID(),
			IncidentStatus: entities.ServiceStatusDown,
			NotifiedAt:     notified,
		}, nil)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
		bus.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("recovery after notified incident", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, false, nil)
		notified := now.Add(-time.Minute)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusHealthy, 0), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(&entities.AlertState{
			ServiceID:      svc.ID(),
			IncidentStatus: entities.ServiceStatusDown,
			NotifiedAt:     notified,
		}, nil)
		checks.EXPECT().FindLatestByServiceID(mock.Anything, svc.ID(), int32(50)).Return(nil, nil)
		bus.EXPECT().Publish(mock.MatchedBy(func(event events.DomainEvent) bool {
			alert, ok := event.(events.ServiceAlert)
			return ok && alert.Kind == events.AlertKindRecovery && alert.PreviousStatus == entities.ServiceStatusDown
		})).Return(nil)
		alerts.EXPECT().Delete(mock.Anything, svc.ID()).Return(nil)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
	})

	t.Run("healthy without notified incident just clears", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 2, false, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusHealthy, 0), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
		bus.AssertNotCalled(t, "Publish", mock.Anything)
		alerts.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("muted does not notify or mark notified", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, true, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusDown, 2), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
		bus.AssertNotCalled(t, "Publish", mock.Anything)
		alerts.AssertNotCalled(t, "Upsert", mock.Anything, mock.Anything)
	})

	t.Run("unmute after mute on open incident notifies", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, false, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusDown, 5), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)
		checks.EXPECT().FindLatestByServiceID(mock.Anything, svc.ID(), int32(50)).Return(nil, nil)
		bus.EXPECT().Publish(mock.Anything).Return(nil)
		alerts.EXPECT().Upsert(mock.Anything, mock.Anything).Return(nil)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
	})

	t.Run("unknown to healthy without incident does not notify", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, false, nil)
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)

		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(sampleState(svc.ID(), entities.ServiceStatusUnknown, 0), nil)
		alerts.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, xerrors.ErrNotFound)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.NoError(t, err)
		bus.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("service not found is ignored", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)
		services.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), id)
		require.NoError(t, err)
	})

	t.Run("state lookup error", func(t *testing.T) {
		t.Parallel()

		svc := sampleService(t, 1, false, nil)
		cause := errors.New("db")
		services := mocks.NewMockServiceRepository(t)
		states := mocks.NewMockServiceStateRepository(t)
		alerts := mocks.NewMockAlertStateRepository(t)
		checks := mocks.NewMockCheckResultRepository(t)
		bus := mocks.NewMockEventPub(t)
		services.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil)
		states.EXPECT().FindByServiceID(mock.Anything, svc.ID()).Return(nil, cause)

		err := newAlerting(t, services, states, alerts, checks, bus, now).evaluate(context.Background(), svc.ID())
		require.ErrorIs(t, err, cause)
	})
}

func TestHandleEventIgnoresOtherEvents(t *testing.T) {
	t.Parallel()

	services := mocks.NewMockServiceRepository(t)
	states := mocks.NewMockServiceStateRepository(t)
	alerts := mocks.NewMockAlertStateRepository(t)
	checks := mocks.NewMockCheckResultRepository(t)
	bus := mocks.NewMockEventPub(t)

	newAlerting(t, services, states, alerts, checks, bus, time.Now().UTC()).
		handleEvent(context.Background(), events.NewServiceStatusChanged(
			uuid.Must(uuid.NewV7()),
			"api",
			entities.ServiceStatusDown,
			entities.ServiceStatusHealthy,
			"error",
			nil,
			"",
		))
	services.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
}

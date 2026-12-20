package notifier

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

func TestFanoutReturnsSingleNotifier(t *testing.T) {
	t.Parallel()

	one := mocks.NewMockPushNotifier(t)
	require.Equal(t, one, Fanout(nil, one, nil))
}

func TestFanoutCallsEveryNotifier(t *testing.T) {
	t.Parallel()

	event := events.NewServiceAlert(
		uuid.Must(uuid.NewV7()),
		"api-gateway",
		entities.ServiceStatusDown,
		entities.ServiceStatusHealthy,
		"error",
		nil,
		"",
		1,
		events.AlertKindIncident,
	)

	first := mocks.NewMockPushNotifier(t)
	second := mocks.NewMockPushNotifier(t)
	first.EXPECT().NotifyAlert(mock.Anything, event).Return(nil).Once()
	second.EXPECT().NotifyAlert(mock.Anything, event).Return(nil).Once()

	err := Fanout(first, second).NotifyAlert(context.Background(), event)
	require.NoError(t, err)
}

func TestFanoutJoinsErrorsAndStillCallsLaterNotifiers(t *testing.T) {
	t.Parallel()

	cause := errors.New("webpush failed")
	event := repositories.StatusChangedEvent{
		ServiceID:   uuid.Must(uuid.NewV7()),
		ServiceName: "api-gateway",
		Status:      entities.ServiceStatusDown,
	}

	first := mocks.NewMockPushNotifier(t)
	second := mocks.NewMockPushNotifier(t)
	first.EXPECT().NotifyStatusChanged(mock.Anything, event).Return(cause).Once()
	second.EXPECT().NotifyStatusChanged(mock.Anything, event).Return(nil).Once()

	err := Fanout(first, second).NotifyStatusChanged(context.Background(), event)
	require.ErrorIs(t, err, cause)
}

func TestFanoutDuty(t *testing.T) {
	t.Parallel()

	event := events.NewDutyReminderRequested("20.12.2026", nil)
	first := mocks.NewMockPushNotifier(t)
	second := mocks.NewMockPushNotifier(t)
	first.EXPECT().NotifyDuty(mock.Anything, event).Return(nil).Once()
	second.EXPECT().NotifyDuty(mock.Anything, event).Return(nil).Once()

	require.NoError(t, Fanout(first, second).NotifyDuty(context.Background(), event))
}

func TestFanoutEmptyIsNoop(t *testing.T) {
	t.Parallel()

	require.NoError(t, Fanout().NotifyAlert(context.Background(), events.NewServiceAlert(
		uuid.Must(uuid.NewV7()),
		"api-gateway",
		entities.ServiceStatusDown,
		entities.ServiceStatusHealthy,
		"error",
		nil,
		"",
		1,
		events.AlertKindIncident,
	)))
}

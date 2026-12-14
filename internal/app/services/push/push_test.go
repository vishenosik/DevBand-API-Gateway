package push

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

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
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

func validSubscribeCommand() *command.SubscribePushCommand {
	return &command.SubscribePushCommand{
		Endpoint:  "https://push.example/sub",
		P256dh:    "p256dh-key",
		Auth:      "auth-secret",
		UserAgent: "Mozilla/5.0",
	}
}

func savedSubscription() *entities.PushSubscription {
	return entities.NewPushSubscription(entities.PushSubscriptionVariants{
		Endpoint:  "https://push.example/sub",
		P256dh:    "p256dh-key",
		Auth:      "auth-secret",
		UserAgent: "Mozilla/5.0",
	}, entities.CreatedPushSubscription(entities.Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2024, 7, 2, 0, 0, 0, 0, time.UTC),
	}))
}

func TestService_Subscribe(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		saved := savedSubscription()
		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		repo.EXPECT().Upsert(mock.Anything, mock.Anything).Return(saved, nil).Once()

		got, err := NewService(repo, notifier, "vapid-public").Subscribe(context.Background(), validSubscribeCommand())
		require.NoError(t, err)
		require.Equal(t, saved.ID(), got.ID)
		require.Equal(t, saved.Endpoint(), got.Endpoint)
		require.Equal(t, saved.CreatedAt(), got.CreatedAt)
		require.Equal(t, saved.UpdatedAt(), got.UpdatedAt)
	})

	t.Run("validation fail", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		cmd := validSubscribeCommand()
		cmd.Endpoint = ""

		got, err := NewService(repo, notifier, "vapid-public").Subscribe(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.PushEndpointRequiredError())
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Upsert")
	})

	t.Run("upsert error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("upsert failed")
		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		repo.EXPECT().Upsert(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewService(repo, notifier, "vapid-public").Subscribe(context.Background(), validSubscribeCommand())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestService_Unsubscribe(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		repo.EXPECT().DeleteByEndpoint(mock.Anything, "https://push.example/sub").Return(nil).Once()

		err := NewService(repo, notifier, "vapid-public").Unsubscribe(context.Background(), &command.UnsubscribePushCommand{
			Endpoint: "https://push.example/sub",
		})
		require.NoError(t, err)
	})

	t.Run("empty endpoint", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)

		err := NewService(repo, notifier, "vapid-public").Unsubscribe(context.Background(), &command.UnsubscribePushCommand{})
		require.ErrorIs(t, err, xerrors.PushEndpointRequiredError())
		repo.AssertNotCalled(t, "DeleteByEndpoint")
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("delete failed")
		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		repo.EXPECT().DeleteByEndpoint(mock.Anything, "https://push.example/sub").Return(cause).Once()

		err := NewService(repo, notifier, "vapid-public").Unsubscribe(context.Background(), &command.UnsubscribePushCommand{
			Endpoint: "https://push.example/sub",
		})
		require.ErrorIs(t, err, cause)
	})
}

func TestService_VAPIDPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)

		got, err := NewService(repo, notifier, "vapid-public").VAPIDPublicKey()
		require.NoError(t, err)
		require.Equal(t, "vapid-public", got.PublicKey)
	})

	t.Run("empty key", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)

		got, err := NewService(repo, notifier, "").VAPIDPublicKey()
		require.ErrorIs(t, err, xerrors.VAPIDNotConfiguredError())
		require.Nil(t, got)
	})
}

func TestService_NotifyStatusChanged(t *testing.T) {
	t.Parallel()

	event := repositories.StatusChangedEvent{
		EventID:        uuid.Must(uuid.NewV7()),
		ServiceID:      uuid.Must(uuid.NewV7()),
		ServiceName:    "api-gateway",
		Status:         entities.ServiceStatusDown,
		PreviousStatus: entities.ServiceStatusHealthy,
		Severity:       "error",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		notifier.EXPECT().NotifyStatusChanged(mock.Anything, event).Return(nil).Once()

		err := NewService(repo, notifier, "vapid-public").(*service).NotifyStatusChanged(context.Background(), event)
		require.NoError(t, err)
	})

	t.Run("notifier error wrapped", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("push failed")
		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		notifier.EXPECT().NotifyStatusChanged(mock.Anything, event).Return(cause).Once()

		err := NewService(repo, notifier, "vapid-public").(*service).NotifyStatusChanged(context.Background(), event)
		require.ErrorIs(t, err, cause)
	})
}

func TestService_HandleEvent(t *testing.T) {
	t.Parallel()

	t.Run("service alert notifies", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		domainEvent := events.NewServiceAlert(
			serviceID,
			"api-gateway",
			entities.ServiceStatusDown,
			entities.ServiceStatusHealthy,
			"error",
			[]string{"https://example.com/health"},
			"",
			2,
			events.AlertKindIncident,
		)
		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		notifier.EXPECT().NotifyAlert(mock.Anything, mock.MatchedBy(func(ev events.ServiceAlert) bool {
			return ev.EventID() == domainEvent.EventID() &&
				ev.ServiceID == serviceID &&
				ev.Kind == events.AlertKindIncident
		})).Return(nil).Once()

		NewService(repo, notifier, "vapid-public").(*service).handleEvent(context.Background(), domainEvent)
	})

	t.Run("notifier error is logged", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)
		notifier.EXPECT().NotifyAlert(mock.Anything, mock.Anything).Return(errors.New("push failed")).Once()

		NewService(repo, notifier, "vapid-public").(*service).handleEvent(
			context.Background(),
			events.NewServiceAlert(
				uuid.Must(uuid.NewV7()),
				"api-gateway",
				entities.ServiceStatusDown,
				entities.ServiceStatusHealthy,
				"error",
				nil,
				"",
				1,
				events.AlertKindIncident,
			),
		)
	})

	t.Run("unknown event ignored", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)

		NewService(repo, notifier, "vapid-public").(*service).handleEvent(
			context.Background(),
			events.NewServiceStateUpdated(uuid.Must(uuid.NewV7())),
		)
		notifier.AssertNotCalled(t, "NotifyAlert")
	})

	t.Run("status changed is ignored", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockPushSubscriptionRepository(t)
		notifier := mocks.NewMockPushNotifier(t)

		NewService(repo, notifier, "vapid-public").(*service).handleEvent(
			context.Background(),
			events.NewServiceStatusChanged(
				uuid.Must(uuid.NewV7()),
				"api-gateway",
				entities.ServiceStatusDown,
				entities.ServiceStatusHealthy,
				"error",
				nil,
				"",
			),
		)
		notifier.AssertNotCalled(t, "NotifyAlert")
		notifier.AssertNotCalled(t, "NotifyStatusChanged")
	})
}

func TestService_Run(t *testing.T) {
	t.Parallel()

	handled := make(chan struct{})
	repo := mocks.NewMockPushSubscriptionRepository(t)
	notifier := mocks.NewMockPushNotifier(t)
	sub := mocks.NewMockEventSub(t)
	ch := make(chan events.DomainEvent, 1)

	notifier.EXPECT().NotifyAlert(mock.Anything, mock.Anything).
		Run(func(context.Context, events.ServiceAlert) {
			close(handled)
		}).
		Return(nil).
		Once()
	sub.EXPECT().Listen().Return(ch).Once()

	NewService(repo, notifier, "vapid-public").Run(context.Background(), sub)
	ch <- events.NewServiceAlert(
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
	close(ch)

	require.Eventually(t, func() bool {
		select {
		case <-handled:
			return true
		default:
			return false
		}
	}, time.Second, 10*time.Millisecond)
}

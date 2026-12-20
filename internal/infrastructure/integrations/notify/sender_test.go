package notify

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
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type fakeNotifyClient struct {
	enabled bool
	vapid   string

	subscribeID  string
	subscribeErr error
	subscribeIn  []repositories.NotifySubscribeInput

	sendErr error
	sent    []sentMessage
}

type sentMessage struct {
	subscriptionID string
	msg            repositories.NotifyPushMessage
}

func (f *fakeNotifyClient) Enabled() bool          { return f.enabled }
func (f *fakeNotifyClient) VAPIDPublicKey() string { return f.vapid }
func (f *fakeNotifyClient) Close() error           { return nil }

func (f *fakeNotifyClient) Subscribe(
	_ context.Context,
	in repositories.NotifySubscribeInput,
) (string, error) {
	f.subscribeIn = append(f.subscribeIn, in)
	return f.subscribeID, f.subscribeErr
}

func (f *fakeNotifyClient) Unsubscribe(context.Context, string) error { return nil }

func (f *fakeNotifyClient) Send(
	_ context.Context,
	subscriptionID string,
	msg repositories.NotifyPushMessage,
) error {
	f.sent = append(f.sent, sentMessage{subscriptionID: subscriptionID, msg: msg})
	return f.sendErr
}

func savedSub(notifyID uuid.UUID) *entities.PushSubscription {
	return entities.NewPushSubscription(entities.PushSubscriptionVariants{
		Endpoint:             "https://push.example/sub",
		P256dh:               "p256dh-key",
		Auth:                 "auth-secret",
		UserAgent:            "Mozilla/5.0",
		NotifySubscriptionID: notifyID,
	}, entities.CreatedPushSubscription(entities.Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2024, 7, 2, 0, 0, 0, 0, time.UTC),
	}))
}

func TestSenderSkipsWhenDisabled(t *testing.T) {
	t.Parallel()

	repo := mocks.NewMockPushSubscriptionRepository(t)
	err := NewSender(repo, Noop()).NotifyAlert(context.Background(), events.NewServiceAlert(
		uuid.Must(uuid.NewV7()),
		"api-gateway",
		entities.ServiceStatusDown,
		entities.ServiceStatusHealthy,
		"error",
		nil,
		"",
		1,
		events.AlertKindIncident,
	))
	require.NoError(t, err)
	repo.AssertNotCalled(t, "List")
}

func TestSenderSendsKnownNotifyID(t *testing.T) {
	t.Parallel()

	notifyID := uuid.Must(uuid.NewV7())
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().List(mock.Anything).Return([]*entities.PushSubscription{savedSub(notifyID)}, nil).Once()

	client := &fakeNotifyClient{enabled: true}
	err := NewSender(repo, client).NotifyAlert(context.Background(), events.NewServiceAlert(
		uuid.Must(uuid.NewV7()),
		"api-gateway",
		entities.ServiceStatusDown,
		entities.ServiceStatusHealthy,
		"error",
		nil,
		"",
		1,
		events.AlertKindIncident,
	))
	require.NoError(t, err)
	require.Len(t, client.sent, 1)
	require.Equal(t, notifyID.String(), client.sent[0].subscriptionID)
	require.Equal(t, "Статус сервиса изменён", client.sent[0].msg.Title)
	require.Equal(t, "/services/"+client.sent[0].msg.Data["service_id"], client.sent[0].msg.Data["url"])
	require.Empty(t, client.subscribeIn)
}

func TestSenderLazyRegistersMissingNotifyID(t *testing.T) {
	t.Parallel()

	notifyID := uuid.Must(uuid.NewV7())
	sub := savedSub(uuid.Nil)
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().List(mock.Anything).Return([]*entities.PushSubscription{sub}, nil).Once()
	repo.EXPECT().SetNotifySubscriptionID(mock.Anything, sub.Endpoint(), notifyID).Return(nil).Once()

	client := &fakeNotifyClient{enabled: true, subscribeID: notifyID.String()}
	err := NewSender(repo, client).NotifyStatusChanged(context.Background(), repositories.StatusChangedEvent{
		ServiceID:      uuid.Must(uuid.NewV7()),
		ServiceName:    "api-gateway",
		Status:         entities.ServiceStatusDown,
		PreviousStatus: entities.ServiceStatusHealthy,
	})
	require.NoError(t, err)
	require.Len(t, client.subscribeIn, 1)
	require.Equal(t, sub.Endpoint(), client.subscribeIn[0].Endpoint)
	require.Len(t, client.sent, 1)
	require.Equal(t, notifyID.String(), client.sent[0].subscriptionID)
}

func TestSenderLogsSendErrorAndContinues(t *testing.T) {
	t.Parallel()

	notifyID := uuid.Must(uuid.NewV7())
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().List(mock.Anything).Return([]*entities.PushSubscription{savedSub(notifyID)}, nil).Once()

	client := &fakeNotifyClient{enabled: true, sendErr: errors.New("broker down")}
	err := NewSender(repo, client).NotifyDuty(context.Background(), events.NewDutyReminderRequested("20.12.2026", nil))
	require.NoError(t, err)
	require.Len(t, client.sent, 1)
}

func TestSenderListError(t *testing.T) {
	t.Parallel()

	cause := errors.New("db down")
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().List(mock.Anything).Return(nil, cause).Once()

	err := NewSender(repo, &fakeNotifyClient{enabled: true}).NotifyAlert(context.Background(), events.NewServiceAlert(
		uuid.Must(uuid.NewV7()),
		"api-gateway",
		entities.ServiceStatusHealthy,
		entities.ServiceStatusDown,
		"info",
		nil,
		"",
		0,
		events.AlertKindRecovery,
	))
	require.ErrorIs(t, err, cause)
}

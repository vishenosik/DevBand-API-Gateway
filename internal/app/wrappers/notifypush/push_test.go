package notifypush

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
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type stubPushUseCase struct {
	subscribeResult *common.PushSubscriptionResult
	subscribeErr    error
	unsubscribeErr  error
	vapid           *common.VAPIDPublicKeyResult
	vapidErr        error

	subscribed *command.SubscribePushCommand
	unsub      *command.UnsubscribePushCommand
}

func (s *stubPushUseCase) Run(context.Context, repositories.EventSub) {}

func (s *stubPushUseCase) Subscribe(
	_ context.Context,
	cmd *command.SubscribePushCommand,
) (*common.PushSubscriptionResult, error) {
	s.subscribed = cmd
	return s.subscribeResult, s.subscribeErr
}

func (s *stubPushUseCase) Unsubscribe(_ context.Context, cmd *command.UnsubscribePushCommand) error {
	s.unsub = cmd
	return s.unsubscribeErr
}

func (s *stubPushUseCase) VAPIDPublicKey() (*common.VAPIDPublicKeyResult, error) {
	return s.vapid, s.vapidErr
}

type fakeNotifyClient struct {
	enabled bool
	vapid   string

	subscribeID  string
	subscribeErr error
	subscribeIn  *repositories.NotifySubscribeInput

	unsubIDs []string
	unsubErr error
}

func (f *fakeNotifyClient) Enabled() bool          { return f.enabled }
func (f *fakeNotifyClient) VAPIDPublicKey() string { return f.vapid }
func (f *fakeNotifyClient) Close() error           { return nil }

func (f *fakeNotifyClient) Subscribe(
	_ context.Context,
	in repositories.NotifySubscribeInput,
) (string, error) {
	copied := in
	f.subscribeIn = &copied
	return f.subscribeID, f.subscribeErr
}

func (f *fakeNotifyClient) Unsubscribe(_ context.Context, subscriptionID string) error {
	f.unsubIDs = append(f.unsubIDs, subscriptionID)
	return f.unsubErr
}

func (f *fakeNotifyClient) Send(context.Context, string, repositories.NotifyPushMessage) error {
	return nil
}

func TestWrapReturnsInnerWhenNotifyDisabled(t *testing.T) {
	t.Parallel()

	inner := &stubPushUseCase{}
	require.Equal(t, inner, Wrap(inner, nil, nil))
	require.Equal(t, inner, Wrap(inner, nil, &fakeNotifyClient{}))
}

func TestWrapSubscribeDualWrites(t *testing.T) {
	t.Parallel()

	notifyID := uuid.Must(uuid.NewV7())
	inner := &stubPushUseCase{
		subscribeResult: &common.PushSubscriptionResult{
			ID:        uuid.Must(uuid.NewV7()),
			Endpoint:  "https://push.example/sub",
			CreatedAt: time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
			UpdatedAt: time.Date(2024, 7, 2, 0, 0, 0, 0, time.UTC),
		},
	}
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().SetNotifySubscriptionID(mock.Anything, "https://push.example/sub", notifyID).Return(nil).Once()

	got, err := Wrap(inner, repo, &fakeNotifyClient{
		enabled:     true,
		subscribeID: notifyID.String(),
	}).Subscribe(context.Background(), &command.SubscribePushCommand{
		Endpoint:  "https://push.example/sub",
		P256dh:    "p256dh-key",
		Auth:      "auth-secret",
		UserAgent: "Mozilla/5.0",
	})
	require.NoError(t, err)
	require.Equal(t, inner.subscribeResult, got)
}

func TestWrapSubscribeKeepsLocalResultWhenNotifyFails(t *testing.T) {
	t.Parallel()

	inner := &stubPushUseCase{
		subscribeResult: &common.PushSubscriptionResult{Endpoint: "https://push.example/sub"},
	}
	repo := mocks.NewMockPushSubscriptionRepository(t)

	got, err := Wrap(inner, repo, &fakeNotifyClient{
		enabled:      true,
		subscribeErr: errors.New("notify down"),
	}).Subscribe(context.Background(), &command.SubscribePushCommand{
		Endpoint: "https://push.example/sub",
		P256dh:   "p256dh-key",
		Auth:     "auth-secret",
	})
	require.NoError(t, err)
	require.Equal(t, inner.subscribeResult, got)
	repo.AssertNotCalled(t, "SetNotifySubscriptionID")
}

func TestWrapUnsubscribeCallsNotifyThenInner(t *testing.T) {
	t.Parallel()

	notifyID := uuid.Must(uuid.NewV7())
	inner := &stubPushUseCase{}
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().FindByEndpoint(mock.Anything, "https://push.example/sub").Return(
		entities.NewPushSubscription(entities.PushSubscriptionVariants{
			Endpoint:             "https://push.example/sub",
			P256dh:               "p256dh-key",
			Auth:                 "auth-secret",
			NotifySubscriptionID: notifyID,
		}), nil,
	).Once()

	client := &fakeNotifyClient{enabled: true}
	err := Wrap(inner, repo, client).Unsubscribe(context.Background(), &command.UnsubscribePushCommand{
		Endpoint: "https://push.example/sub",
	})
	require.NoError(t, err)
	require.Equal(t, []string{notifyID.String()}, client.unsubIDs)
	require.Equal(t, "https://push.example/sub", inner.unsub.Endpoint)
}

func TestWrapUnsubscribeIgnoresMissingLocalRow(t *testing.T) {
	t.Parallel()

	inner := &stubPushUseCase{}
	repo := mocks.NewMockPushSubscriptionRepository(t)
	repo.EXPECT().FindByEndpoint(mock.Anything, "https://push.example/sub").Return(nil, xerrors.ErrNotFound).Once()

	client := &fakeNotifyClient{enabled: true}
	err := Wrap(inner, repo, client).Unsubscribe(context.Background(), &command.UnsubscribePushCommand{
		Endpoint: "https://push.example/sub",
	})
	require.NoError(t, err)
	require.Empty(t, client.unsubIDs)
}

func TestWrapPrefersNotifyVAPID(t *testing.T) {
	t.Parallel()

	inner := &stubPushUseCase{
		vapid: &common.VAPIDPublicKeyResult{PublicKey: "local-key"},
	}
	got, err := Wrap(inner, nil, &fakeNotifyClient{enabled: true, vapid: "notify-key"}).VAPIDPublicKey()
	require.NoError(t, err)
	require.Equal(t, "notify-key", got.PublicKey)
}

func TestWrapFallsBackToInnerVAPID(t *testing.T) {
	t.Parallel()

	inner := &stubPushUseCase{
		vapid: &common.VAPIDPublicKeyResult{PublicKey: "local-key"},
	}
	got, err := Wrap(inner, nil, &fakeNotifyClient{enabled: true}).VAPIDPublicKey()
	require.NoError(t, err)
	require.Equal(t, "local-key", got.PublicKey)
}

var _ interfaces.PushUseCase = (*stubPushUseCase)(nil)

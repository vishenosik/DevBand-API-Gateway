package notifypush

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type useCase struct {
	inner  interfaces.PushUseCase
	repo   repositories.PushSubscriptionRepository
	notify repositories.NotifyClient
}

// Wrap dual-writes browser push subscriptions to notify when the client is enabled.
// The inner (local web-push) use case remains the source of REST results.
func Wrap(
	inner interfaces.PushUseCase,
	repo repositories.PushSubscriptionRepository,
	notify repositories.NotifyClient,
) interfaces.PushUseCase {
	if inner == nil {
		return inner
	}
	if notify == nil || !notify.Enabled() {
		return inner
	}
	return &useCase{inner: inner, repo: repo, notify: notify}
}

func (u *useCase) Run(ctx context.Context, eventSub repositories.EventSub) {
	u.inner.Run(ctx, eventSub)
}

func (u *useCase) Subscribe(
	ctx context.Context,
	cmd *command.SubscribePushCommand,
) (*common.PushSubscriptionResult, error) {
	result, err := u.inner.Subscribe(ctx, cmd)
	if err != nil {
		return nil, err
	}

	id, err := u.notify.Subscribe(ctx, repositories.NotifySubscribeInput{
		Endpoint:  cmd.Endpoint,
		P256dh:    cmd.P256dh,
		Auth:      cmd.Auth,
		UserAgent: cmd.UserAgent,
	})
	if err != nil {
		slog.WarnContext(ctx, "notify subscribe failed", logs.Error(err))
		return result, nil
	}

	parsed, err := uuid.Parse(id)
	if err != nil {
		slog.WarnContext(ctx, "notify subscription id is invalid",
			slog.String("id", id),
			logs.Error(err),
		)
		return result, nil
	}

	if err := u.repo.SetNotifySubscriptionID(ctx, cmd.Endpoint, parsed); err != nil {
		slog.WarnContext(ctx, "persist notify subscription id failed", logs.Error(err))
	}
	return result, nil
}

func (u *useCase) Unsubscribe(ctx context.Context, cmd *command.UnsubscribePushCommand) error {
	if cmd != nil && cmd.Endpoint != "" {
		u.unsubscribeNotify(ctx, cmd.Endpoint)
	}
	return u.inner.Unsubscribe(ctx, cmd)
}

func (u *useCase) unsubscribeNotify(ctx context.Context, endpoint string) {
	sub, err := u.repo.FindByEndpoint(ctx, endpoint)
	if err != nil {
		if !errors.Is(err, xerrors.ErrNotFound) {
			slog.WarnContext(ctx, "load push subscription for notify unsubscribe", logs.Error(err))
		}
		return
	}
	id := sub.NotifySubscriptionID()
	if id == uuid.Nil {
		return
	}
	if err := u.notify.Unsubscribe(ctx, id.String()); err != nil {
		slog.WarnContext(ctx, "notify unsubscribe failed", logs.Error(err))
	}
}

func (u *useCase) VAPIDPublicKey() (*common.VAPIDPublicKeyResult, error) {
	if key := u.notify.VAPIDPublicKey(); key != "" {
		return &common.VAPIDPublicKeyResult{PublicKey: key}, nil
	}
	return u.inner.VAPIDPublicKey()
}

var _ interfaces.PushUseCase = (*useCase)(nil)

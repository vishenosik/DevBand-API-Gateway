package push

import (
	"context"
	"fmt"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type service struct {
	repo      repositories.PushSubscriptionRepository
	notifier  repositories.PushNotifier
	publicKey string
}

func NewService(
	repo repositories.PushSubscriptionRepository,
	notifier repositories.PushNotifier,
	publicKey string,
) interfaces.PushUseCase {
	return &service{
		repo:      repo,
		notifier:  notifier,
		publicKey: publicKey,
	}
}

func (svc *service) Subscribe(
	ctx context.Context,
	cmd *command.SubscribePushCommand,
) (*common.PushSubscriptionResult, error) {
	entity := entities.NewPushSubscription(entities.PushSubscriptionVariants{
		Endpoint:  cmd.Endpoint,
		P256dh:    cmd.P256dh,
		Auth:      cmd.Auth,
		UserAgent: cmd.UserAgent,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate push subscription: %w", err)
	}

	saved, err := svc.repo.Upsert(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("upsert push subscription: %w", err)
	}

	return &common.PushSubscriptionResult{
		ID:        saved.ID(),
		Endpoint:  saved.Endpoint(),
		CreatedAt: saved.CreatedAt(),
		UpdatedAt: saved.UpdatedAt(),
	}, nil
}

func (svc *service) Unsubscribe(ctx context.Context, cmd *command.UnsubscribePushCommand) error {
	if cmd.Endpoint == "" {
		return xerrors.PushEndpointRequiredError()
	}
	if err := svc.repo.DeleteByEndpoint(ctx, cmd.Endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (svc *service) VAPIDPublicKey() (*common.VAPIDPublicKeyResult, error) {
	if svc.publicKey == "" {
		return nil, xerrors.VAPIDNotConfiguredError()
	}
	return &common.VAPIDPublicKeyResult{PublicKey: svc.publicKey}, nil
}

func (svc *service) NotifyStatusChanged(ctx context.Context, event repositories.StatusChangedEvent) error {
	if err := svc.notifier.NotifyStatusChanged(ctx, event); err != nil {
		return fmt.Errorf("notify status changed: %w", err)
	}
	return nil
}

func (svc *service) NotifyAlert(ctx context.Context, event events.ServiceAlert) error {
	if err := svc.notifier.NotifyAlert(ctx, event); err != nil {
		return fmt.Errorf("notify alert: %w", err)
	}
	return nil
}

var _ interfaces.PushUseCase = (*service)(nil)

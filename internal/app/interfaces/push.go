package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type PushUseCase interface {
	Run(ctx context.Context, eventSub repositories.EventSub)
	Subscribe(ctx context.Context, cmd *command.SubscribePushCommand) (*common.PushSubscriptionResult, error)
	Unsubscribe(ctx context.Context, cmd *command.UnsubscribePushCommand) error
	VAPIDPublicKey() (*common.VAPIDPublicKeyResult, error)
}

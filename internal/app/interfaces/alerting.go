package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type AlertingUseCase interface {
	Run(ctx context.Context, eventSub repositories.EventSub)
}

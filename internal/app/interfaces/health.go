package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type HealthUseCase interface {
	Check(ctx context.Context) (*entities.HealthCheck, error)
}

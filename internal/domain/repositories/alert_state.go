package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type AlertStateRepository interface {
	Upsert(ctx context.Context, state *entities.AlertState) error
	FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.AlertState, error)
	Delete(ctx context.Context, serviceID uuid.UUID) error
}

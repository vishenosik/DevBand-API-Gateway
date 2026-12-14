package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type HostRepository interface {
	Create(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Host, error)
	FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Host, error)
	FindAll(ctx context.Context) ([]*entities.Host, error)
	Update(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

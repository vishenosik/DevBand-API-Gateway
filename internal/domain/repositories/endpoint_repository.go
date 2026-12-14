package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type EndpointRepository interface {
	Create(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Endpoint, error)
	FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Endpoint, error)
	FindAll(ctx context.Context) ([]*entities.Endpoint, error)
	Update(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

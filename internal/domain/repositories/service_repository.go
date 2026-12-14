package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type ServiceRepository interface {
	Create(ctx context.Context, service entities.ValidatedService) (*entities.Service, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Service, error)
	FindByName(ctx context.Context, name string) (*entities.Service, error)
	FindAll(ctx context.Context) ([]*entities.Service, error)
	FindAllByGroupID(ctx context.Context, groupID uuid.UUID) ([]*entities.Service, error)
	FindAllEnabled(ctx context.Context) ([]*entities.Service, error)
	Update(ctx context.Context, service entities.ValidatedService) (*entities.Service, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ClearGroupID(ctx context.Context, groupID uuid.UUID) error
	CountAlive(ctx context.Context) (int64, error)
}

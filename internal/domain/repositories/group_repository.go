package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type GroupRepository interface {
	Create(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Group, error)
	FindByName(ctx context.Context, name string) (*entities.Group, error)
	FindAll(ctx context.Context) ([]*entities.Group, error)
	Update(ctx context.Context, group entities.ValidatedGroup) (*entities.Group, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

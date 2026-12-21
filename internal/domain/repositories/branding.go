package repositories

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type BrandingRepository interface {
	Get(ctx context.Context) (*entities.InstanceBranding, error)
	Save(ctx context.Context, branding entities.ValidatedInstanceBranding) (*entities.InstanceBranding, error)
}

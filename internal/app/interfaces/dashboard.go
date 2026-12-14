package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type DashboardQueryUseCase interface {
	ListServicesSnapshot(ctx context.Context) ([]*common.DashboardServiceResult, error)
	GetServiceSnapshot(ctx context.Context, q *query.GetServiceByIDQuery) (*common.DashboardServiceResult, error)
}

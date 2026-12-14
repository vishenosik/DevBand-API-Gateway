package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type MonitoringQueryUseCase interface {
	GetServiceState(ctx context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error)
	GetLatestCheckResults(ctx context.Context, q *query.GetLatestCheckResultsQuery) ([]*common.CheckResultItem, error)
	GetServicesAvailability(ctx context.Context, q *query.GetServicesAvailabilityQuery) ([]*common.ServiceAvailabilityResult, error)
}

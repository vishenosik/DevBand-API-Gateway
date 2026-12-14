package dashboard

import (
	"context"
	"errors"
	"fmt"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type useCase struct {
	services   interfaces.ServiceUseCase
	hosts      interfaces.HostUseCase
	endpoints  interfaces.EndpointUseCase
	monitoring interfaces.MonitoringQueryUseCase
}

func NewUseCase(
	services interfaces.ServiceUseCase,
	hosts interfaces.HostUseCase,
	endpoints interfaces.EndpointUseCase,
	monitoring interfaces.MonitoringQueryUseCase,
) interfaces.DashboardQueryUseCase {
	return &useCase{
		services:   services,
		hosts:      hosts,
		endpoints:  endpoints,
		monitoring: monitoring,
	}
}

func (uc *useCase) ListServicesSnapshot(ctx context.Context) ([]*common.DashboardServiceResult, error) {
	services, err := uc.services.List(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}

	out := make([]*common.DashboardServiceResult, len(services))
	for i, svc := range services {
		item, err := uc.buildServiceSnapshot(ctx, svc)
		if err != nil {
			return nil, err
		}
		out[i] = item
	}
	return out, nil
}

func (uc *useCase) GetServiceSnapshot(ctx context.Context, q *query.GetServiceByIDQuery) (*common.DashboardServiceResult, error) {
	svc, err := uc.services.GetByID(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get service: %w", err)
	}
	return uc.buildServiceSnapshot(ctx, svc)
}

func (uc *useCase) buildServiceSnapshot(ctx context.Context, svc *common.ServiceResult) (*common.DashboardServiceResult, error) {
	hosts, err := uc.hosts.ListByServiceID(ctx, &query.GetHostsByServiceIDQuery{ServiceID: svc.ID})
	if err != nil {
		return nil, fmt.Errorf("list hosts for service %s: %w", svc.ID, err)
	}

	endpoints, err := uc.endpoints.ListByServiceID(ctx, &query.GetEndpointsByServiceIDQuery{ServiceID: svc.ID})
	if err != nil {
		return nil, fmt.Errorf("list endpoints for service %s: %w", svc.ID, err)
	}

	var state *common.ServiceStateResult
	stateResult, err := uc.monitoring.GetServiceState(ctx, &query.GetServiceStateQuery{ServiceID: svc.ID})
	if err != nil {
		if !errors.Is(err, xerrors.ErrNotFound) {
			return nil, fmt.Errorf("get state for service %s: %w", svc.ID, err)
		}
	} else {
		state = stateResult
	}

	return &common.DashboardServiceResult{
		Service:   svc,
		Hosts:     hosts,
		Endpoints: endpoints,
		State:     state,
	}, nil
}

var _ interfaces.DashboardQueryUseCase = (*useCase)(nil)

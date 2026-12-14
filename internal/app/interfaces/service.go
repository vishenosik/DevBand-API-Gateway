package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type ServiceUseCase interface {
	Create(ctx context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error)
	Update(ctx context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error)
	Delete(ctx context.Context, cmd *command.DeleteServiceCommand) (*common.DeleteResult, error)
	GetByID(ctx context.Context, q *query.GetServiceByIDQuery) (*common.ServiceResult, error)
	GetByName(ctx context.Context, q *query.GetServiceByNameQuery) (*common.ServiceResult, error)
	List(ctx context.Context, q *query.ListServicesQuery) ([]*common.ServiceResult, error)
	ListHosts(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error)
	ListEndpoints(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error)
}

type EndpointUseCase interface {
	Create(ctx context.Context, cmd *command.CreateEndpointCommand) (*common.EndpointResult, error)
	Update(ctx context.Context, cmd *command.UpdateEndpointCommand) (*common.EndpointResult, error)
	Delete(ctx context.Context, cmd *command.DeleteEndpointCommand) (*common.DeleteResult, error)
	GetByID(ctx context.Context, q *query.GetEndpointByIDQuery) (*common.EndpointResult, error)
	ListByServiceID(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error)
	List(ctx context.Context) ([]*common.EndpointResult, error)
}

type HostUseCase interface {
	Create(ctx context.Context, cmd *command.CreateHostCommand) (*common.HostResult, error)
	Update(ctx context.Context, cmd *command.UpdateHostCommand) (*common.HostResult, error)
	Delete(ctx context.Context, cmd *command.DeleteHostCommand) (*common.DeleteResult, error)
	GetByID(ctx context.Context, q *query.GetHostByIDQuery) (*common.HostResult, error)
	ListByServiceID(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error)
	List(ctx context.Context) ([]*common.HostResult, error)
}

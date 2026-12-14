package service

import (
	"context"
	"fmt"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type endpointUseCase struct {
	endpointRepo repositories.EndpointRepository
	serviceRepo  repositories.ServiceRepository
}

func NewEndpointUseCase(endpointRepo repositories.EndpointRepository, serviceRepo repositories.ServiceRepository) interfaces.EndpointUseCase {
	return &endpointUseCase{endpointRepo: endpointRepo, serviceRepo: serviceRepo}
}

func (uc *endpointUseCase) Create(ctx context.Context, cmd *command.CreateEndpointCommand) (*common.EndpointResult, error) {
	if _, err := uc.serviceRepo.FindByID(ctx, cmd.ServiceID); err != nil {
		return nil, err
	}
	entity := entities.NewEndpoint(entities.EndpointVariants{
		ServiceID:               cmd.ServiceID,
		Name:                    cmd.Name,
		Path:                    cmd.Path,
		Enabled:                 cmd.Enabled,
		ExpectedHTTPStatusCodes: cmd.ExpectedHTTPStatusCodes,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate endpoint: %w", xerrors.ErrValidation)
	}
	created, err := uc.endpointRepo.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create endpoint: %w", err)
	}
	return mapper.EndpointFromEntity(created), nil
}

func (uc *endpointUseCase) Update(ctx context.Context, cmd *command.UpdateEndpointCommand) (*common.EndpointResult, error) {
	current, err := uc.endpointRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := current.Update(entities.EndpointVariants{
		ServiceID:               current.ServiceID(),
		Name:                    cmd.Name,
		Path:                    cmd.Path,
		Enabled:                 cmd.Enabled,
		ExpectedHTTPStatusCodes: cmd.ExpectedHTTPStatusCodes,
	}); err != nil {
		return nil, fmt.Errorf("validate endpoint: %w", xerrors.ErrValidation)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate endpoint: %w", xerrors.ErrValidation)
	}
	updated, err := uc.endpointRepo.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update endpoint: %w", err)
	}
	return mapper.EndpointFromEntity(updated), nil
}

func (uc *endpointUseCase) Delete(ctx context.Context, cmd *command.DeleteEndpointCommand) (*common.DeleteResult, error) {
	if _, err := uc.endpointRepo.FindByID(ctx, cmd.ID); err != nil {
		return nil, err
	}
	if err := uc.endpointRepo.Delete(ctx, cmd.ID); err != nil {
		return nil, fmt.Errorf("delete endpoint: %w", err)
	}
	return &common.DeleteResult{Success: true}, nil
}

func (uc *endpointUseCase) GetByID(ctx context.Context, q *query.GetEndpointByIDQuery) (*common.EndpointResult, error) {
	item, err := uc.endpointRepo.FindByID(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	return mapper.EndpointFromEntity(item), nil
}

func (uc *endpointUseCase) ListByServiceID(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error) {
	items, err := uc.endpointRepo.FindByServiceID(ctx, q.ServiceID)
	if err != nil {
		return nil, fmt.Errorf("list endpoints: %w", err)
	}
	out := make([]*common.EndpointResult, len(items))
	for i, item := range items {
		out[i] = mapper.EndpointFromEntity(item)
	}
	return out, nil
}

func (uc *endpointUseCase) List(ctx context.Context) ([]*common.EndpointResult, error) {
	items, err := uc.endpointRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list endpoints: %w", err)
	}
	out := make([]*common.EndpointResult, len(items))
	for i, item := range items {
		out[i] = mapper.EndpointFromEntity(item)
	}
	return out, nil
}

var _ interfaces.EndpointUseCase = (*endpointUseCase)(nil)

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

type hostUseCase struct {
	hostRepo    repositories.HostRepository
	serviceRepo repositories.ServiceRepository
}

func NewHostUseCase(hostRepo repositories.HostRepository, serviceRepo repositories.ServiceRepository) interfaces.HostUseCase {
	return &hostUseCase{hostRepo: hostRepo, serviceRepo: serviceRepo}
}

func (uc *hostUseCase) Create(ctx context.Context, cmd *command.CreateHostCommand) (*common.HostResult, error) {
	if _, err := uc.serviceRepo.FindByID(ctx, cmd.ServiceID); err != nil {
		return nil, err
	}
	entity := entities.NewHost(entities.HostVariants{
		ServiceID: cmd.ServiceID,
		Value:     cmd.Value,
		SortOrder: cmd.SortOrder,
		Enabled:   cmd.Enabled,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate host: %w", xerrors.ErrValidation)
	}
	created, err := uc.hostRepo.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create host: %w", err)
	}
	return mapper.HostFromEntity(created), nil
}

func (uc *hostUseCase) Update(ctx context.Context, cmd *command.UpdateHostCommand) (*common.HostResult, error) {
	current, err := uc.hostRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := current.Update(entities.HostVariants{
		ServiceID: current.ServiceID(),
		Value:     cmd.Value,
		SortOrder: cmd.SortOrder,
		Enabled:   cmd.Enabled,
	}); err != nil {
		return nil, fmt.Errorf("validate host: %w", xerrors.ErrValidation)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate host: %w", xerrors.ErrValidation)
	}
	updated, err := uc.hostRepo.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update host: %w", err)
	}
	return mapper.HostFromEntity(updated), nil
}

func (uc *hostUseCase) Delete(ctx context.Context, cmd *command.DeleteHostCommand) (*common.DeleteResult, error) {
	if _, err := uc.hostRepo.FindByID(ctx, cmd.ID); err != nil {
		return nil, err
	}
	if err := uc.hostRepo.Delete(ctx, cmd.ID); err != nil {
		return nil, fmt.Errorf("delete host: %w", err)
	}
	return &common.DeleteResult{Success: true}, nil
}

func (uc *hostUseCase) GetByID(ctx context.Context, q *query.GetHostByIDQuery) (*common.HostResult, error) {
	item, err := uc.hostRepo.FindByID(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	return mapper.HostFromEntity(item), nil
}

func (uc *hostUseCase) ListByServiceID(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error) {
	items, err := uc.hostRepo.FindByServiceID(ctx, q.ServiceID)
	if err != nil {
		return nil, fmt.Errorf("list hosts: %w", err)
	}
	out := make([]*common.HostResult, len(items))
	for i, item := range items {
		out[i] = mapper.HostFromEntity(item)
	}
	return out, nil
}

func (uc *hostUseCase) List(ctx context.Context) ([]*common.HostResult, error) {
	items, err := uc.hostRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list hosts: %w", err)
	}
	out := make([]*common.HostResult, len(items))
	for i, item := range items {
		out[i] = mapper.HostFromEntity(item)
	}
	return out, nil
}

var _ interfaces.HostUseCase = (*hostUseCase)(nil)

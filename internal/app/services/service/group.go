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

type groupUseCase struct {
	groups   repositories.GroupRepository
	services repositories.ServiceRepository
	tx       repositories.TxManager
}

func NewGroupUseCase(
	groups repositories.GroupRepository,
	services repositories.ServiceRepository,
	tx repositories.TxManager,
) interfaces.GroupUseCase {
	return &groupUseCase{
		groups:   groups,
		services: services,
		tx:       tx,
	}
}

func (uc *groupUseCase) Create(ctx context.Context, cmd *command.CreateGroupCommand) (*common.GroupResult, error) {
	entity := entities.NewGroup(entities.GroupVariants{
		Name:        cmd.Name,
		Description: cmd.Description,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate group: %w", xerrors.ErrValidation)
	}

	created, err := uc.groups.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create group: %w", err)
	}
	return mapper.GroupFromEntity(created), nil
}

func (uc *groupUseCase) Update(ctx context.Context, cmd *command.UpdateGroupCommand) (*common.GroupResult, error) {
	current, err := uc.groups.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := current.Update(mergeGroupVariants(current, cmd)); err != nil {
		return nil, fmt.Errorf("validate group: %w", xerrors.ErrValidation)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate group: %w", xerrors.ErrValidation)
	}
	updated, err := uc.groups.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update group: %w", err)
	}
	return mapper.GroupFromEntity(updated), nil
}

func (uc *groupUseCase) Delete(ctx context.Context, cmd *command.DeleteGroupCommand) (*common.DeleteResult, error) {
	var result *common.DeleteResult
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.groups.FindByID(ctx, cmd.ID); err != nil {
			return err
		}
		if err := uc.services.ClearGroupID(ctx, cmd.ID); err != nil {
			return fmt.Errorf("unassign services: %w", err)
		}
		if err := uc.groups.Delete(ctx, cmd.ID); err != nil {
			return fmt.Errorf("delete group: %w", err)
		}
		result = &common.DeleteResult{Success: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *groupUseCase) GetByID(ctx context.Context, q *query.GetGroupByIDQuery) (*common.GroupResult, error) {
	item, err := uc.groups.FindByID(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	return mapper.GroupFromEntity(item), nil
}

func (uc *groupUseCase) List(ctx context.Context) ([]*common.GroupResult, error) {
	items, err := uc.groups.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	out := make([]*common.GroupResult, len(items))
	for i, item := range items {
		out[i] = mapper.GroupFromEntity(item)
	}
	return out, nil
}

func mergeGroupVariants(current *entities.Group, cmd *command.UpdateGroupCommand) entities.GroupVariants {
	v := entities.GroupVariants{
		Name:        current.Name(),
		Description: current.Description(),
	}
	if cmd.Name != nil {
		v.Name = *cmd.Name
	}
	if cmd.Description != nil {
		v.Description = *cmd.Description
	}
	return v
}

var _ interfaces.GroupUseCase = (*groupUseCase)(nil)

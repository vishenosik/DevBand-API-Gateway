package publisher

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type serviceUseCase struct {
	interfaces.ServiceUseCase
	pub repositories.EventPub
}

func NewServiceUseCase(inner interfaces.ServiceUseCase, pub repositories.EventPub) interfaces.ServiceUseCase {
	return &serviceUseCase{
		ServiceUseCase: inner,
		pub:            pub,
	}
}

func (uc *serviceUseCase) Create(ctx context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error) {
	result, err := uc.ServiceUseCase.Create(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishUpdated(result.ID); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *serviceUseCase) Update(ctx context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error) {
	result, err := uc.ServiceUseCase.Update(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishUpdated(result.ID); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *serviceUseCase) Delete(ctx context.Context, cmd *command.DeleteServiceCommand) (*common.DeleteResult, error) {
	result, err := uc.ServiceUseCase.Delete(ctx, cmd)
	if err != nil {
		return result, err
	}
	if err := uc.publishUpdated(cmd.ID); err != nil {
		return result, err
	}
	return result, nil
}

func (uc *serviceUseCase) publishUpdated(id uuid.UUID) error {
	if err := uc.pub.Publish(events.NewServiceUpdated(id)); err != nil {
		return fmt.Errorf("publish service.updated: %w", err)
	}
	return nil
}

var _ interfaces.ServiceUseCase = (*serviceUseCase)(nil)

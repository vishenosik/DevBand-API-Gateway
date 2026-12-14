package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type serviceUseCase struct {
	repo        repositories.ServiceRepository
	groups      repositories.GroupRepository
	hosts       interfaces.HostUseCase
	endpoints   interfaces.EndpointUseCase
	tx          repositories.TxManager
	maxServices int
}

func NewServiceUseCase(
	repo repositories.ServiceRepository,
	groups repositories.GroupRepository,
	hosts interfaces.HostUseCase,
	endpoints interfaces.EndpointUseCase,
	tx repositories.TxManager,
	maxServices int,
) interfaces.ServiceUseCase {
	return &serviceUseCase{
		repo:        repo,
		groups:      groups,
		hosts:       hosts,
		endpoints:   endpoints,
		tx:          tx,
		maxServices: maxServices,
	}
}

func (uc *serviceUseCase) Create(ctx context.Context, cmd *command.CreateServiceCommand) (*common.ServiceResult, error) {
	if err := validateChildren(cmd.Hosts, cmd.Endpoints); err != nil {
		return nil, err
	}

	entity := entities.NewService(entities.ServiceVariants{
		Name:               cmd.Name,
		Description:        cmd.Description,
		Enabled:            cmd.Enabled,
		PingTimeout:        time.Duration(cmd.PingTimeoutMs) * time.Millisecond,
		PollInterval:       time.Duration(cmd.PollIntervalSec) * time.Second,
		GroupID:            cmd.GroupID,
		AlertsMuted:        cmd.AlertsMuted,
		AlertsMutedUntil:   cmd.AlertsMutedUntil,
		AlertAfterFailures: cmd.AlertAfterFailures,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate service: %w", xerrors.ErrValidation)
	}

	var result *common.ServiceResult
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.ensureGroupExists(ctx, cmd.GroupID); err != nil {
			return err
		}
		count, err := uc.repo.CountAlive(ctx)
		if err != nil {
			return fmt.Errorf("count alive services: %w", err)
		}
		if count >= int64(uc.maxServices) {
			return fmt.Errorf("service limit reached (%d): %w", uc.maxServices, xerrors.ServiceLimitReachedError(uc.maxServices))
		}
		created, err := uc.repo.Create(ctx, validated)
		if err != nil {
			return fmt.Errorf("create service: %w", err)
		}
		if err := uc.createHosts(ctx, created.ID(), cmd.Hosts); err != nil {
			return err
		}
		if err := uc.createEndpoints(ctx, created.ID(), cmd.Endpoints); err != nil {
			return err
		}
		result = mapper.ServiceFromEntity(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *serviceUseCase) Update(ctx context.Context, cmd *command.UpdateServiceCommand) (*common.ServiceResult, error) {
	if cmd.Hosts != nil {
		if err := validateHosts(cmd.Hosts); err != nil {
			return nil, err
		}
	}
	if cmd.Endpoints != nil {
		if err := validateEndpoints(cmd.Endpoints); err != nil {
			return nil, err
		}
	}

	var result *common.ServiceResult
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		current, err := uc.repo.FindByID(ctx, cmd.ID)
		if err != nil {
			return err
		}
		if cmd.GroupID.Set {
			if err := uc.ensureGroupExists(ctx, cmd.GroupID.Value); err != nil {
				return err
			}
		}
		if err := current.Update(mergeServiceVariants(current, cmd)); err != nil {
			return fmt.Errorf("validate service: %w", xerrors.ErrValidation)
		}
		validated, err := entities.NewValidated(current)
		if err != nil {
			return fmt.Errorf("validate service: %w", xerrors.ErrValidation)
		}
		updated, err := uc.repo.Update(ctx, validated)
		if err != nil {
			return fmt.Errorf("update service: %w", err)
		}
		if cmd.Hosts != nil {
			if err := uc.replaceHosts(ctx, cmd.ID, cmd.Hosts); err != nil {
				return err
			}
		}
		if cmd.Endpoints != nil {
			if err := uc.replaceEndpoints(ctx, cmd.ID, cmd.Endpoints); err != nil {
				return err
			}
		}
		result = mapper.ServiceFromEntity(updated)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *serviceUseCase) Delete(ctx context.Context, cmd *command.DeleteServiceCommand) (*common.DeleteResult, error) {
	var result *common.DeleteResult
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.repo.FindByID(ctx, cmd.ID); err != nil {
			return err
		}
		if err := uc.deleteHosts(ctx, cmd.ID); err != nil {
			return err
		}
		if err := uc.deleteEndpoints(ctx, cmd.ID); err != nil {
			return err
		}
		if err := uc.repo.Delete(ctx, cmd.ID); err != nil {
			return fmt.Errorf("delete service: %w", err)
		}
		result = &common.DeleteResult{Success: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *serviceUseCase) GetByID(ctx context.Context, q *query.GetServiceByIDQuery) (*common.ServiceResult, error) {
	item, err := uc.repo.FindByID(ctx, q.ID)
	if err != nil {
		return nil, err
	}
	return mapper.ServiceFromEntity(item), nil
}

func (uc *serviceUseCase) GetByName(ctx context.Context, q *query.GetServiceByNameQuery) (*common.ServiceResult, error) {
	item, err := uc.repo.FindByName(ctx, q.Name)
	if err != nil {
		return nil, err
	}
	return mapper.ServiceFromEntity(item), nil
}

func (uc *serviceUseCase) List(ctx context.Context, q *query.ListServicesQuery) ([]*common.ServiceResult, error) {
	var (
		items []*entities.Service
		err   error
	)
	if q != nil && q.GroupID != nil {
		items, err = uc.repo.FindAllByGroupID(ctx, *q.GroupID)
	} else {
		items, err = uc.repo.FindAll(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	out := make([]*common.ServiceResult, len(items))
	for i, item := range items {
		out[i] = mapper.ServiceFromEntity(item)
	}
	return out, nil
}

func (uc *serviceUseCase) ListHosts(ctx context.Context, q *query.GetHostsByServiceIDQuery) ([]*common.HostResult, error) {
	return uc.hosts.ListByServiceID(ctx, q)
}

func (uc *serviceUseCase) ListEndpoints(ctx context.Context, q *query.GetEndpointsByServiceIDQuery) ([]*common.EndpointResult, error) {
	return uc.endpoints.ListByServiceID(ctx, q)
}

func (uc *serviceUseCase) createHosts(ctx context.Context, serviceID uuid.UUID, inputs []command.ServiceHostInput) error {
	for _, in := range inputs {
		if _, err := uc.hosts.Create(ctx, &command.CreateHostCommand{
			ServiceID: serviceID,
			Value:     in.Value,
			SortOrder: in.SortOrder,
			Enabled:   in.Enabled,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (uc *serviceUseCase) createEndpoints(ctx context.Context, serviceID uuid.UUID, inputs []command.ServiceEndpointInput) error {
	for _, in := range inputs {
		if _, err := uc.endpoints.Create(ctx, &command.CreateEndpointCommand{
			ServiceID:               serviceID,
			Name:                    in.Name,
			Path:                    in.Path,
			Enabled:                 in.Enabled,
			ExpectedHTTPStatusCodes: in.ExpectedHTTPStatusCodes,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (uc *serviceUseCase) replaceHosts(ctx context.Context, serviceID uuid.UUID, inputs []command.ServiceHostInput) error {
	existing, err := uc.hosts.ListByServiceID(ctx, &query.GetHostsByServiceIDQuery{ServiceID: serviceID})
	if err != nil {
		return err
	}
	existingByID := make(map[uuid.UUID]struct{}, len(existing))
	for _, item := range existing {
		existingByID[item.ID] = struct{}{}
	}

	seen := make(map[uuid.UUID]struct{}, len(inputs))
	for _, in := range inputs {
		if in.ID == nil {
			if _, err := uc.hosts.Create(ctx, &command.CreateHostCommand{
				ServiceID: serviceID,
				Value:     in.Value,
				SortOrder: in.SortOrder,
				Enabled:   in.Enabled,
			}); err != nil {
				return err
			}
			continue
		}
		if _, ok := existingByID[*in.ID]; !ok {
			return fmt.Errorf("host %s does not belong to service: %w", in.ID, xerrors.ErrNotFound)
		}
		seen[*in.ID] = struct{}{}
		if _, err := uc.hosts.Update(ctx, &command.UpdateHostCommand{
			ID:        *in.ID,
			Value:     in.Value,
			SortOrder: in.SortOrder,
			Enabled:   in.Enabled,
		}); err != nil {
			return err
		}
	}

	for id := range existingByID {
		if _, ok := seen[id]; ok {
			continue
		}
		if _, err := uc.hosts.Delete(ctx, &command.DeleteHostCommand{ID: id}); err != nil {
			return err
		}
	}
	return nil
}

func (uc *serviceUseCase) replaceEndpoints(ctx context.Context, serviceID uuid.UUID, inputs []command.ServiceEndpointInput) error {
	existing, err := uc.endpoints.ListByServiceID(ctx, &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID})
	if err != nil {
		return err
	}
	existingByID := make(map[uuid.UUID]struct{}, len(existing))
	for _, item := range existing {
		existingByID[item.ID] = struct{}{}
	}

	seen := make(map[uuid.UUID]struct{}, len(inputs))
	for _, in := range inputs {
		if in.ID == nil {
			if _, err := uc.endpoints.Create(ctx, &command.CreateEndpointCommand{
				ServiceID:               serviceID,
				Name:                    in.Name,
				Path:                    in.Path,
				Enabled:                 in.Enabled,
				ExpectedHTTPStatusCodes: in.ExpectedHTTPStatusCodes,
			}); err != nil {
				return err
			}
			continue
		}
		if _, ok := existingByID[*in.ID]; !ok {
			return fmt.Errorf("endpoint %s does not belong to service: %w", in.ID, xerrors.ErrNotFound)
		}
		seen[*in.ID] = struct{}{}
		if _, err := uc.endpoints.Update(ctx, &command.UpdateEndpointCommand{
			ID:                      *in.ID,
			Name:                    in.Name,
			Path:                    in.Path,
			Enabled:                 in.Enabled,
			ExpectedHTTPStatusCodes: in.ExpectedHTTPStatusCodes,
		}); err != nil {
			return err
		}
	}

	for id := range existingByID {
		if _, ok := seen[id]; ok {
			continue
		}
		if _, err := uc.endpoints.Delete(ctx, &command.DeleteEndpointCommand{ID: id}); err != nil {
			return err
		}
	}
	return nil
}

func (uc *serviceUseCase) deleteHosts(ctx context.Context, serviceID uuid.UUID) error {
	items, err := uc.hosts.ListByServiceID(ctx, &query.GetHostsByServiceIDQuery{ServiceID: serviceID})
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := uc.hosts.Delete(ctx, &command.DeleteHostCommand{ID: item.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (uc *serviceUseCase) deleteEndpoints(ctx context.Context, serviceID uuid.UUID) error {
	items, err := uc.endpoints.ListByServiceID(ctx, &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID})
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := uc.endpoints.Delete(ctx, &command.DeleteEndpointCommand{ID: item.ID}); err != nil {
			return err
		}
	}
	return nil
}

func mergeServiceVariants(current *entities.Service, cmd *command.UpdateServiceCommand) entities.ServiceVariants {
	v := entities.ServiceVariants{
		Name:               current.Name(),
		Description:        current.Description(),
		Enabled:            current.Enabled(),
		PingTimeout:        current.PingTimeout(),
		PollInterval:       current.PollInterval(),
		GroupID:            current.GroupID(),
		AlertsMuted:        current.AlertsMuted(),
		AlertsMutedUntil:   current.AlertsMutedUntil(),
		AlertAfterFailures: current.AlertAfterFailures(),
	}
	if cmd.Name != nil {
		v.Name = *cmd.Name
	}
	if cmd.Description != nil {
		v.Description = *cmd.Description
	}
	if cmd.Enabled != nil {
		v.Enabled = *cmd.Enabled
	}
	if cmd.PingTimeoutMs != nil {
		v.PingTimeout = time.Duration(*cmd.PingTimeoutMs) * time.Millisecond
	}
	if cmd.PollIntervalSec != nil {
		v.PollInterval = time.Duration(*cmd.PollIntervalSec) * time.Second
	}
	if cmd.GroupID.Set {
		v.GroupID = cmd.GroupID.Value
	}
	if cmd.AlertsMuted != nil {
		v.AlertsMuted = *cmd.AlertsMuted
		if !*cmd.AlertsMuted && !cmd.AlertsMutedUntil.Set {
			v.AlertsMutedUntil = nil
		}
	}
	if cmd.AlertsMutedUntil.Set {
		v.AlertsMutedUntil = cmd.AlertsMutedUntil.Value
	}
	if cmd.AlertAfterFailures != nil {
		v.AlertAfterFailures = *cmd.AlertAfterFailures
	}
	return v
}

func (uc *serviceUseCase) ensureGroupExists(ctx context.Context, groupID *uuid.UUID) error {
	if groupID == nil {
		return nil
	}
	if _, err := uc.groups.FindByID(ctx, *groupID); err != nil {
		return fmt.Errorf("assign group: %w", err)
	}
	return nil
}

func validateChildren(hosts []command.ServiceHostInput, endpoints []command.ServiceEndpointInput) error {
	if err := validateHosts(hosts); err != nil {
		return err
	}
	return validateEndpoints(endpoints)
}

func validateHosts(hosts []command.ServiceHostInput) error {
	if len(hosts) == 0 {
		return xerrors.ServiceMustHaveHostAndEndpointError()
	}
	return nil
}

func validateEndpoints(endpoints []command.ServiceEndpointInput) error {
	if len(endpoints) == 0 {
		return xerrors.ServiceMustHaveHostAndEndpointError()
	}
	names := make(map[string]struct{}, len(endpoints))
	for _, ep := range endpoints {
		if _, exists := names[ep.Name]; exists {
			return xerrors.DuplicateEndpointNameError(ep.Name)
		}
		names[ep.Name] = struct{}{}
	}
	return nil
}

var _ interfaces.ServiceUseCase = (*serviceUseCase)(nil)

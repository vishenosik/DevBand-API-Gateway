package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type serviceRepository struct {
	pool *Pool
}

func (p *Pool) ServiceRepository() repositories.ServiceRepository {
	return &serviceRepository{pool: p}
}

func (r *serviceRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *serviceRepository) Create(ctx context.Context, service entities.ValidatedService) (*entities.Service, error) {
	_, err := r.q(ctx).CreateService(ctx, dto.ToDbCreateServiceParams(service))
	if err != nil {
		return nil, fmt.Errorf("create service: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, service.Value.ID())
}

func (r *serviceRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Service, error) {
	row, err := r.q(ctx).GetServiceById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get service by id: %w", err)
	}
	return dto.FromDbService(row), nil
}

func (r *serviceRepository) FindByName(ctx context.Context, name string) (*entities.Service, error) {
	row, err := r.q(ctx).GetServiceByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get service by name: %w", err)
	}
	return dto.FromDbService(row), nil
}

func (r *serviceRepository) FindAll(ctx context.Context) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetAllServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}
	return dto.FromDbServiceList(rows), nil
}

func (r *serviceRepository) FindAllByGroupID(ctx context.Context, groupID uuid.UUID) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetServicesByGroupId(ctx, dto.ToDbServiceGroupID(groupID))
	if err != nil {
		return nil, fmt.Errorf("list services by group: %w", err)
	}
	return dto.FromDbServiceList(rows), nil
}

func (r *serviceRepository) FindAllEnabled(ctx context.Context) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetAllEnabledServices(ctx)
	if err != nil {
		return nil, fmt.Errorf("list enabled services: %w", err)
	}
	return dto.FromDbServiceList(rows), nil
}

func (r *serviceRepository) Update(ctx context.Context, service entities.ValidatedService) (*entities.Service, error) {
	if err := r.q(ctx).UpdateService(ctx, dto.ToDbUpdateServiceParams(service)); err != nil {
		return nil, fmt.Errorf("update service: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, service.Value.ID())
}

func (r *serviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteService(ctx, id); err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	return nil
}

func (r *serviceRepository) ClearGroupID(ctx context.Context, groupID uuid.UUID) error {
	if err := r.q(ctx).ClearServiceGroupID(ctx, dto.ToDbServiceGroupID(groupID)); err != nil {
		return fmt.Errorf("clear service group id: %w", err)
	}
	return nil
}

func (r *serviceRepository) CountAlive(ctx context.Context) (int64, error) {
	n, err := r.q(ctx).CountAliveServices(ctx)
	if err != nil {
		return 0, fmt.Errorf("count alive services: %w", err)
	}
	return n, nil
}

var _ repositories.ServiceRepository = (*serviceRepository)(nil)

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

type endpointRepository struct {
	pool *Pool
}

func (p *Pool) EndpointRepository() repositories.EndpointRepository {
	return &endpointRepository{pool: p}
}

func (r *endpointRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *endpointRepository) Create(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error) {
	_, err := r.q(ctx).CreateEndpoint(ctx, dto.ToDbCreateEndpointParams(endpoint))
	if err != nil {
		return nil, fmt.Errorf("create endpoint: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, endpoint.Value.ID())
}

func (r *endpointRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Endpoint, error) {
	row, err := r.q(ctx).GetEndpointById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get endpoint by id: %w", err)
	}
	return dto.FromDbEndpointById(row), nil
}

func (r *endpointRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Endpoint, error) {
	rows, err := r.q(ctx).GetEndpointsByServiceId(ctx, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list endpoints by service: %w", err)
	}
	return dto.FromDbEndpointList(rows), nil
}

func (r *endpointRepository) FindAll(ctx context.Context) ([]*entities.Endpoint, error) {
	rows, err := r.q(ctx).GetAllEndpoints(ctx)
	if err != nil {
		return nil, fmt.Errorf("list endpoints: %w", err)
	}
	return dto.FromDbEndpointAllList(rows), nil
}

func (r *endpointRepository) Update(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error) {
	if err := r.q(ctx).UpdateEndpoint(ctx, dto.ToDbUpdateEndpointParams(endpoint)); err != nil {
		return nil, fmt.Errorf("update endpoint: %w", dto.PgError(err))
	}
	return r.FindByID(ctx, endpoint.Value.ID())
}

func (r *endpointRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteEndpoint(ctx, id); err != nil {
		return fmt.Errorf("delete endpoint: %w", err)
	}
	return nil
}

var _ repositories.EndpointRepository = (*endpointRepository)(nil)

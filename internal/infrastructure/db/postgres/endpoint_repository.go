package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type endpointRepository struct {
	queries *db.Queries
}

func NewEndpointRepository(queries *db.Queries) repositories.EndpointRepository {
	return &endpointRepository{queries: queries}
}

func (r *endpointRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *endpointRepository) Create(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error) {
	e := endpoint.Value
	_, err := r.q(ctx).CreateEndpoint(ctx, db.CreateEndpointParams{
		ID:                      e.ID(),
		ServiceID:               e.ServiceID(),
		Name:                    e.Name(),
		Path:                    e.Path(),
		Enabled:                 e.Enabled(),
		ExpectedHttpStatusCodes: e.ExpectedHTTPStatusCodes(),
		CreatedAt:               timestamptzFromTime(e.CreatedAt()),
		UpdatedAt:               timestamptzFromTime(e.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, e.ID())
}

func (r *endpointRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Endpoint, error) {
	row, err := r.q(ctx).GetEndpointById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBEndpointRow(row), nil
}

func (r *endpointRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Endpoint, error) {
	rows, err := r.q(ctx).GetEndpointsByServiceId(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	return mapEndpoints(rows), nil
}

func (r *endpointRepository) FindAll(ctx context.Context) ([]*entities.Endpoint, error) {
	rows, err := r.q(ctx).GetAllEndpoints(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.Endpoint, len(rows))
	for i, row := range rows {
		out[i] = fromDBEndpointAllRow(row)
	}
	return out, nil
}

func (r *endpointRepository) Update(ctx context.Context, endpoint entities.ValidatedEndpoint) (*entities.Endpoint, error) {
	e := endpoint.Value
	err := r.q(ctx).UpdateEndpoint(ctx, db.UpdateEndpointParams{
		ID:                      e.ID(),
		Name:                    e.Name(),
		Path:                    e.Path(),
		Enabled:                 e.Enabled(),
		ExpectedHttpStatusCodes: e.ExpectedHTTPStatusCodes(),
		UpdatedAt:               timestamptzFromTime(e.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, e.ID())
}

func (r *endpointRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteEndpoint(ctx, id)
}

func fromDBEndpoint(row db.Endpoint) *entities.Endpoint {
	return entities.NewEndpoint(
		entities.EndpointVariants{
			ServiceID:               row.ServiceID,
			Name:                    row.Name,
			Path:                    row.Path,
			Enabled:                 row.Enabled,
			ExpectedHTTPStatusCodes: row.ExpectedHttpStatusCodes,
		},
		entities.CreatedEndpoint(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func fromDBEndpointRow(row db.GetEndpointByIdRow) *entities.Endpoint {
	return entities.NewEndpoint(
		entities.EndpointVariants{
			ServiceID:               row.ServiceID,
			Name:                    row.Name,
			Path:                    row.Path,
			Enabled:                 row.Enabled,
			ExpectedHTTPStatusCodes: row.ExpectedHttpStatusCodes,
		},
		entities.CreatedEndpoint(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func fromDBEndpointAllRow(row db.GetAllEndpointsRow) *entities.Endpoint {
	return entities.NewEndpoint(
		entities.EndpointVariants{
			ServiceID:               row.ServiceID,
			Name:                    row.Name,
			Path:                    row.Path,
			Enabled:                 row.Enabled,
			ExpectedHTTPStatusCodes: row.ExpectedHttpStatusCodes,
		},
		entities.CreatedEndpoint(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func mapEndpoints(rows []db.Endpoint) []*entities.Endpoint {
	out := make([]*entities.Endpoint, len(rows))
	for i, row := range rows {
		out[i] = fromDBEndpoint(row)
	}
	return out
}

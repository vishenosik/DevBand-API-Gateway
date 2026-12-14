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

type hostRepository struct {
	queries *db.Queries
}

func NewHostRepository(queries *db.Queries) repositories.HostRepository {
	return &hostRepository{queries: queries}
}

func (r *hostRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *hostRepository) Create(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error) {
	h := host.Value
	_, err := r.q(ctx).CreateHost(ctx, db.CreateHostParams{
		ID:        h.ID(),
		ServiceID: h.ServiceID(),
		Value:     h.Value(),
		SortOrder: h.SortOrder(),
		Enabled:   h.Enabled(),
		CreatedAt: timestamptzFromTime(h.CreatedAt()),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, h.ID())
}

func (r *hostRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Host, error) {
	row, err := r.q(ctx).GetHostById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBHostRow(row), nil
}

func (r *hostRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*entities.Host, error) {
	rows, err := r.q(ctx).GetHostsByServiceId(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	return mapHosts(rows), nil
}

func (r *hostRepository) FindAll(ctx context.Context) ([]*entities.Host, error) {
	rows, err := r.q(ctx).GetAllHosts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.Host, len(rows))
	for i, row := range rows {
		out[i] = fromDBHostAllRow(row)
	}
	return out, nil
}

func (r *hostRepository) Update(ctx context.Context, host entities.ValidatedHost) (*entities.Host, error) {
	h := host.Value
	err := r.q(ctx).UpdateHost(ctx, db.UpdateHostParams{
		ID:        h.ID(),
		Value:     h.Value(),
		SortOrder: h.SortOrder(),
		Enabled:   h.Enabled(),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, h.ID())
}

func (r *hostRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteHost(ctx, id)
}

func fromDBHost(row db.Host) *entities.Host {
	return entities.NewHost(
		entities.HostVariants{
			ServiceID: row.ServiceID,
			Value:     row.Value,
			SortOrder: row.SortOrder,
			Enabled:   row.Enabled,
		},
		entities.CreatedHost(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func fromDBHostRow(row db.GetHostByIdRow) *entities.Host {
	return entities.NewHost(
		entities.HostVariants{
			ServiceID: row.ServiceID,
			Value:     row.Value,
			SortOrder: row.SortOrder,
			Enabled:   row.Enabled,
		},
		entities.CreatedHost(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func fromDBHostAllRow(row db.GetAllHostsRow) *entities.Host {
	return entities.NewHost(
		entities.HostVariants{
			ServiceID: row.ServiceID,
			Value:     row.Value,
			SortOrder: row.SortOrder,
			Enabled:   row.Enabled,
		},
		entities.CreatedHost(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func mapHosts(rows []db.Host) []*entities.Host {
	out := make([]*entities.Host, len(rows))
	for i, row := range rows {
		out[i] = fromDBHost(row)
	}
	return out
}

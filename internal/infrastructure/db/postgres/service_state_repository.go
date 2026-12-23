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

type serviceStateRepository struct {
	pool *Pool
}

func (p *Pool) ServiceStateRepository() repositories.ServiceStateRepository {
	return &serviceStateRepository{pool: p}
}

func (r *serviceStateRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *serviceStateRepository) Upsert(ctx context.Context, state *entities.ServiceState) error {
	if err := r.q(ctx).UpsertServiceState(ctx, dto.ToDbUpsertServiceStateParams(state)); err != nil {
		return fmt.Errorf("upsert service state: %w", dto.PgError(err))
	}
	return nil
}

func (r *serviceStateRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.ServiceState, error) {
	row, err := r.q(ctx).GetServiceStateByServiceId(ctx, serviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get service state: %w", err)
	}
	return dto.FromDbServiceState(row), nil
}

var _ repositories.ServiceStateRepository = (*serviceStateRepository)(nil)

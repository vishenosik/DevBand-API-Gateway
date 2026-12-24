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

type alertStateRepository struct {
	pool *Pool
}

func (p *Pool) AlertStateRepository() repositories.AlertStateRepository {
	return &alertStateRepository{pool: p}
}

func (r *alertStateRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *alertStateRepository) Upsert(ctx context.Context, state *entities.AlertState) error {
	if _, err := r.q(ctx).UpsertAlertState(ctx, dto.ToDbUpsertAlertStateParams(state)); err != nil {
		return fmt.Errorf("upsert alert state: %w", dto.PgError(err))
	}
	return nil
}

func (r *alertStateRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.AlertState, error) {
	row, err := r.q(ctx).GetAlertStateByServiceId(ctx, serviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get alert state: %w", err)
	}
	return dto.FromDbAlertState(row), nil
}

func (r *alertStateRepository) Delete(ctx context.Context, serviceID uuid.UUID) error {
	if err := r.q(ctx).DeleteAlertState(ctx, serviceID); err != nil {
		return fmt.Errorf("delete alert state: %w", err)
	}
	return nil
}

var _ repositories.AlertStateRepository = (*alertStateRepository)(nil)

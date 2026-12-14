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

type alertStateRepository struct {
	queries *db.Queries
}

func NewAlertStateRepository(queries *db.Queries) repositories.AlertStateRepository {
	return &alertStateRepository{queries: queries}
}

func (r *alertStateRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *alertStateRepository) Upsert(ctx context.Context, state *entities.AlertState) error {
	_, err := r.q(ctx).UpsertAlertState(ctx, db.UpsertAlertStateParams{
		ServiceID:      state.ServiceID,
		IncidentStatus: textFromString(string(state.IncidentStatus)),
		NotifiedAt:     timestamptzFromTime(state.NotifiedAt),
		UpdatedAt:      timestamptzFromTime(state.UpdatedAt),
	})
	return err
}

func (r *alertStateRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.AlertState, error) {
	row, err := r.q(ctx).GetAlertStateByServiceId(ctx, serviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBAlertState(row), nil
}

func (r *alertStateRepository) Delete(ctx context.Context, serviceID uuid.UUID) error {
	return r.q(ctx).DeleteAlertState(ctx, serviceID)
}

func fromDBAlertState(row db.AlertState) *entities.AlertState {
	return &entities.AlertState{
		ServiceID:      row.ServiceID,
		IncidentStatus: entities.ServiceStatus(stringFromText(row.IncidentStatus)),
		NotifiedAt:     timeFromTimestamptz(row.NotifiedAt),
		UpdatedAt:      timeFromTimestamptz(row.UpdatedAt),
	}
}

var _ repositories.AlertStateRepository = (*alertStateRepository)(nil)

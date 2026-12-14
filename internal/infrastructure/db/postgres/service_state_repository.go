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

type serviceStateRepository struct {
	queries *db.Queries
}

func NewServiceStateRepository(queries *db.Queries) repositories.ServiceStateRepository {
	return &serviceStateRepository{queries: queries}
}

func (r *serviceStateRepository) Upsert(ctx context.Context, state *entities.ServiceState) error {
	return r.queries.UpsertServiceState(ctx, db.UpsertServiceStateParams{
		ServiceID:           state.ServiceID,
		Status:              db.ServiceStatus(state.Status),
		LastCheckAt:         timestamptzFromTime(state.LastCheckAt),
		LastSuccessAt:       timestamptzFromTime(state.LastSuccessAt),
		LastFailureAt:       timestamptzFromTime(state.LastFailureAt),
		ActiveHostID:        pgUUIDFromUUID(state.ActiveHostID),
		ActiveEndpointID:    pgUUIDFromUUID(state.ActiveEndpointID),
		ConsecutiveFailures: state.ConsecutiveFailures,
		UpdatedAt:           timestamptzFromTime(state.UpdatedAt),
	})
}

func (r *serviceStateRepository) FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.ServiceState, error) {
	row, err := r.queries.GetServiceStateByServiceId(ctx, serviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBServiceState(row), nil
}

func fromDBServiceState(row db.ServiceState) *entities.ServiceState {
	return &entities.ServiceState{
		ServiceID:           row.ServiceID,
		Status:              entities.ServiceStatus(row.Status),
		LastCheckAt:         timeFromTimestamptz(row.LastCheckAt),
		LastSuccessAt:       timeFromTimestamptz(row.LastSuccessAt),
		LastFailureAt:       timeFromTimestamptz(row.LastFailureAt),
		ActiveHostID:        uuidFromPgUUID(row.ActiveHostID),
		ActiveEndpointID:    uuidFromPgUUID(row.ActiveEndpointID),
		ConsecutiveFailures: row.ConsecutiveFailures,
		UpdatedAt:           timeFromTimestamptz(row.UpdatedAt),
	}
}

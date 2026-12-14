package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type serviceRepository struct {
	queries *db.Queries
}

func NewServiceRepository(queries *db.Queries) repositories.ServiceRepository {
	return &serviceRepository{queries: queries}
}

func (r *serviceRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *serviceRepository) Create(ctx context.Context, service entities.ValidatedService) (*entities.Service, error) {
	s := service.Value
	_, err := r.q(ctx).CreateService(ctx, db.CreateServiceParams{
		ID:                 s.ID(),
		Name:               s.Name(),
		Description:        textFromString(s.Description()),
		Enabled:            s.Enabled(),
		PingTimeoutMs:      int32(s.PingTimeout().Milliseconds()),
		PollIntervalSec:    int32(s.PollInterval().Seconds()),
		GroupID:            pgUUIDFromUUIDPtr(s.GroupID()),
		AlertsMuted:        s.AlertsMuted(),
		AlertsMutedUntil:   timestamptzFromTimePtr(s.AlertsMutedUntil()),
		AlertAfterFailures: s.AlertAfterFailures(),
		CreatedAt:          timestamptzFromTime(s.CreatedAt()),
		UpdatedAt:          timestamptzFromTime(s.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, s.ID())
}

func (r *serviceRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Service, error) {
	row, err := r.q(ctx).GetServiceById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBService(row), nil
}

func (r *serviceRepository) FindByName(ctx context.Context, name string) (*entities.Service, error) {
	row, err := r.q(ctx).GetServiceByName(ctx, name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBService(row), nil
}

func (r *serviceRepository) FindAll(ctx context.Context) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetAllServices(ctx)
	if err != nil {
		return nil, err
	}
	return mapServices(rows), nil
}

func (r *serviceRepository) FindAllByGroupID(ctx context.Context, groupID uuid.UUID) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetServicesByGroupId(ctx, pgUUIDFromUUID(groupID))
	if err != nil {
		return nil, err
	}
	return mapServices(rows), nil
}

func (r *serviceRepository) FindAllEnabled(ctx context.Context) ([]*entities.Service, error) {
	rows, err := r.q(ctx).GetAllEnabledServices(ctx)
	if err != nil {
		return nil, err
	}
	return mapServices(rows), nil
}

func (r *serviceRepository) Update(ctx context.Context, service entities.ValidatedService) (*entities.Service, error) {
	s := service.Value
	err := r.q(ctx).UpdateService(ctx, db.UpdateServiceParams{
		ID:                 s.ID(),
		Name:               s.Name(),
		Description:        textFromString(s.Description()),
		Enabled:            s.Enabled(),
		PingTimeoutMs:      int32(s.PingTimeout().Milliseconds()),
		PollIntervalSec:    int32(s.PollInterval().Seconds()),
		GroupID:            pgUUIDFromUUIDPtr(s.GroupID()),
		AlertsMuted:        s.AlertsMuted(),
		AlertsMutedUntil:   timestamptzFromTimePtr(s.AlertsMutedUntil()),
		AlertAfterFailures: s.AlertAfterFailures(),
		UpdatedAt:          timestamptzFromTime(s.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return r.FindByID(ctx, s.ID())
}

func (r *serviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteService(ctx, id)
}

func (r *serviceRepository) ClearGroupID(ctx context.Context, groupID uuid.UUID) error {
	return r.q(ctx).ClearServiceGroupID(ctx, pgUUIDFromUUID(groupID))
}

func (r *serviceRepository) CountAlive(ctx context.Context) (int64, error) {
	return r.q(ctx).CountAliveServices(ctx)
}

func fromDBService(row db.Service) *entities.Service {
	return entities.NewService(
		entities.ServiceVariants{
			Name:               row.Name,
			Description:        stringFromText(row.Description),
			Enabled:            row.Enabled,
			PingTimeout:        time.Duration(row.PingTimeoutMs) * time.Millisecond,
			PollInterval:       time.Duration(row.PollIntervalSec) * time.Second,
			GroupID:            uuidPtrFromPgUUID(row.GroupID),
			AlertsMuted:        row.AlertsMuted,
			AlertsMutedUntil:   timePtrFromTimestamptz(row.AlertsMutedUntil),
			AlertAfterFailures: row.AlertAfterFailures,
		},
		entities.Created(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func mapServices(rows []db.Service) []*entities.Service {
	out := make([]*entities.Service, len(rows))
	for i, row := range rows {
		out[i] = fromDBService(row)
	}
	return out
}

var _ repositories.ServiceRepository = (*serviceRepository)(nil)

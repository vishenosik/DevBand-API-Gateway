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

type pushSubscriptionRepository struct {
	queries *db.Queries
}

func NewPushSubscriptionRepository(queries *db.Queries) repositories.PushSubscriptionRepository {
	return &pushSubscriptionRepository{queries: queries}
}

func (r *pushSubscriptionRepository) Upsert(
	ctx context.Context,
	sub entities.ValidatedPushSubscription,
) (*entities.PushSubscription, error) {
	s := sub.Value
	row, err := r.queries.UpsertPushSubscription(ctx, db.UpsertPushSubscriptionParams{
		ID:                   s.ID(),
		Endpoint:             s.Endpoint(),
		P256dh:               s.P256dh(),
		Auth:                 s.Auth(),
		UserAgent:            textFromString(s.UserAgent()),
		NotifySubscriptionID: pgUUIDFromUUID(s.NotifySubscriptionID()),
		CreatedAt:            timestamptzFromTime(s.CreatedAt()),
		UpdatedAt:            timestamptzFromTime(s.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return fromDBPushSubscription(row), nil
}

func (r *pushSubscriptionRepository) FindByEndpoint(
	ctx context.Context,
	endpoint string,
) (*entities.PushSubscription, error) {
	row, err := r.queries.GetPushSubscriptionByEndpoint(ctx, endpoint)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBPushSubscription(row), nil
}

func (r *pushSubscriptionRepository) SetNotifySubscriptionID(
	ctx context.Context,
	endpoint string,
	notifySubscriptionID uuid.UUID,
) error {
	return r.queries.SetPushNotifySubscriptionID(ctx, db.SetPushNotifySubscriptionIDParams{
		Endpoint:             endpoint,
		NotifySubscriptionID: pgUUIDFromUUID(notifySubscriptionID),
	})
}

func (r *pushSubscriptionRepository) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	return r.queries.DeletePushSubscriptionByEndpoint(ctx, endpoint)
}

func (r *pushSubscriptionRepository) List(ctx context.Context) ([]*entities.PushSubscription, error) {
	rows, err := r.queries.ListPushSubscriptions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.PushSubscription, len(rows))
	for i, row := range rows {
		out[i] = fromDBPushSubscription(row)
	}
	return out, nil
}

func fromDBPushSubscription(row db.PushSubscription) *entities.PushSubscription {
	return entities.NewPushSubscription(
		entities.PushSubscriptionVariants{
			Endpoint:             row.Endpoint,
			P256dh:               row.P256dh,
			Auth:                 row.Auth,
			UserAgent:            stringFromText(row.UserAgent),
			NotifySubscriptionID: uuidFromPgUUID(row.NotifySubscriptionID),
		},
		entities.CreatedPushSubscription(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

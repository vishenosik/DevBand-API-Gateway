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

type pushSubscriptionRepository struct {
	pool *Pool
}

func (p *Pool) PushSubscriptionRepository() repositories.PushSubscriptionRepository {
	return &pushSubscriptionRepository{pool: p}
}

func (r *pushSubscriptionRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *pushSubscriptionRepository) Upsert(
	ctx context.Context,
	sub entities.ValidatedPushSubscription,
) (*entities.PushSubscription, error) {
	row, err := r.q(ctx).UpsertPushSubscription(ctx, dto.ToDbUpsertPushSubscriptionParams(sub))
	if err != nil {
		return nil, fmt.Errorf("upsert push subscription: %w", dto.PgError(err))
	}
	return dto.FromDbPushSubscription(row), nil
}

func (r *pushSubscriptionRepository) FindByEndpoint(
	ctx context.Context,
	endpoint string,
) (*entities.PushSubscription, error) {
	row, err := r.q(ctx).GetPushSubscriptionByEndpoint(ctx, endpoint)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get push subscription by endpoint: %w", err)
	}
	return dto.FromDbPushSubscription(row), nil
}

func (r *pushSubscriptionRepository) SetNotifySubscriptionID(
	ctx context.Context,
	endpoint string,
	notifySubscriptionID uuid.UUID,
) error {
	if err := r.q(ctx).SetPushNotifySubscriptionID(
		ctx,
		dto.ToDbSetPushNotifySubscriptionIDParams(endpoint, notifySubscriptionID),
	); err != nil {
		return fmt.Errorf("set notify subscription id: %w", err)
	}
	return nil
}

func (r *pushSubscriptionRepository) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	if err := r.q(ctx).DeletePushSubscriptionByEndpoint(ctx, endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (r *pushSubscriptionRepository) List(ctx context.Context) ([]*entities.PushSubscription, error) {
	rows, err := r.q(ctx).ListPushSubscriptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions: %w", err)
	}
	return dto.FromDbPushSubscriptionList(rows), nil
}

var _ repositories.PushSubscriptionRepository = (*pushSubscriptionRepository)(nil)

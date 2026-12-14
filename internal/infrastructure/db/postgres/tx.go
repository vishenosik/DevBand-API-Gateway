package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type queriesCtxKey struct{}

func WithQueries(ctx context.Context, q *db.Queries) context.Context {
	return context.WithValue(ctx, queriesCtxKey{}, q)
}

func QueriesFromContext(ctx context.Context) *db.Queries {
	q, _ := ctx.Value(queriesCtxKey{}).(*db.Queries)
	return q
}

func queriesOr(ctx context.Context, fallback *db.Queries) *db.Queries {
	if q := QueriesFromContext(ctx); q != nil {
		return q
	}
	return fallback
}

type txManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) repositories.TxManager {
	return &txManager{pool: pool}
}

func (m *txManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(WithQueries(ctx, db.New(tx))); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

var _ repositories.TxManager = (*txManager)(nil)

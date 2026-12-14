package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func TestQueriesFromContext(t *testing.T) {
	t.Parallel()

	t.Run("missing key returns nil", func(t *testing.T) {
		t.Parallel()
		require.Nil(t, QueriesFromContext(context.Background()))
	})

	t.Run("round-trip", func(t *testing.T) {
		t.Parallel()
		q := &db.Queries{}
		got := QueriesFromContext(WithQueries(context.Background(), q))
		require.Same(t, q, got)
	})
}

func TestQueriesOr(t *testing.T) {
	t.Parallel()

	fallback := &db.Queries{}
	txQueries := &db.Queries{}

	t.Run("falls back when context has no queries", func(t *testing.T) {
		t.Parallel()
		require.Same(t, fallback, queriesOr(context.Background(), fallback))
	})

	t.Run("prefers context queries", func(t *testing.T) {
		t.Parallel()
		ctx := WithQueries(context.Background(), txQueries)
		require.Same(t, txQueries, queriesOr(ctx, fallback))
	})
}

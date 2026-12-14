package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func TestInt4FromInt32(t *testing.T) {
	t.Parallel()

	got := int4FromInt32(42)
	require.True(t, got.Valid)
	require.Equal(t, int32(42), got.Int32)

	zero := int4FromInt32(0)
	require.True(t, zero.Valid)
	require.Equal(t, int32(0), zero.Int32)
}

func TestInt4FromInt32Ptr(t *testing.T) {
	t.Parallel()

	t.Run("nil stays invalid", func(t *testing.T) {
		t.Parallel()
		got := int4FromInt32Ptr(nil)
		require.False(t, got.Valid)
	})

	t.Run("value is valid including zero", func(t *testing.T) {
		t.Parallel()
		v := int32(0)
		got := int4FromInt32Ptr(&v)
		require.True(t, got.Valid)
		require.Equal(t, int32(0), got.Int32)
	})
}

func TestInt4ScanRejectsInt32(t *testing.T) {
	t.Parallel()

	var i pgtype.Int4
	err := i.Scan(int32(42))
	require.Error(t, err)
	require.False(t, i.Valid)
}

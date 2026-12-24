package dto

import (
	"testing"
	"time"

	"github.com/google/uuid"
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

func TestTextFromString(t *testing.T) {
	t.Parallel()

	empty := textFromString("")
	require.False(t, empty.Valid)

	got := textFromString("hello")
	require.True(t, got.Valid)
	require.Equal(t, "hello", got.String)
	require.Equal(t, "hello", stringFromText(got))
	require.Empty(t, stringFromText(pgtype.Text{}))
}

func TestTimestamptzFromTime(t *testing.T) {
	t.Parallel()

	ts := time.Date(2024, 7, 1, 12, 0, 0, 0, time.UTC)
	got := timestamptzFromTime(ts)
	require.True(t, got.Valid)
	require.Equal(t, ts, timeFromTimestamptz(got))
	require.True(t, timeFromTimestamptz(pgtype.Timestamptz{}).IsZero())
}

func TestPgUUIDFromUUID(t *testing.T) {
	t.Parallel()

	require.False(t, pgUUIDFromUUID(uuid.Nil).Valid)

	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	got := pgUUIDFromUUID(id)
	require.True(t, got.Valid)
	require.Equal(t, id, uuidFromPgUUID(got))
	require.Equal(t, uuid.Nil, uuidFromPgUUID(pgtype.UUID{}))
}

func TestCivilDateUTC(t *testing.T) {
	t.Parallel()

	require.True(t, civilDateUTC(time.Time{}).IsZero())

	ts := time.Date(2024, 7, 1, 15, 30, 0, 0, time.UTC)
	got := civilDateUTC(ts)
	require.Equal(t, time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC), got)
}

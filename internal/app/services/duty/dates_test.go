package duty

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestParseDate(t *testing.T) {
	t.Parallel()

	validWant := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		raw       string
		want      time.Time
		wantValid bool
	}{
		{name: "valid", raw: "2026-01-15", want: validWant, wantValid: true},
		{name: "empty", raw: ""},
		{name: "garbage", raw: "not-a-date"},
		{name: "wrong separators", raw: "2026/01/15"},
		{name: "partial", raw: "2026-1-5"},
		{name: "timestamp", raw: "2026-01-15T00:00:00Z"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseDate(tc.raw)
			if !tc.wantValid {
				require.ErrorIs(t, err, xerrors.DutyInvalidDateError(tc.raw))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.raw, formatDate(got))
		})
	}
}

func TestInclusiveDays(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	days, err := inclusiveDays(from, to)
	require.NoError(t, err)
	require.Equal(t, 1, days)

	_, err = inclusiveDays(to.AddDate(0, 0, 1), from)
	require.ErrorIs(t, err, xerrors.DutyDateRangeInvertedError())

	_, err = inclusiveDays(from, from.AddDate(0, 0, 366))
	require.ErrorIs(t, err, xerrors.DutyDateRangeTooLongError(maxCalendarDays))
}

func TestISOWeekdayAndWeekend(t *testing.T) {
	t.Parallel()

	saturday := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	sunday := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	monday := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

	require.Equal(t, 6, isoWeekday(saturday))
	require.Equal(t, 7, isoWeekday(sunday))
	require.Equal(t, 1, isoWeekday(monday))
	require.True(t, isWeekend(saturday))
	require.True(t, isWeekend(sunday))
	require.False(t, isWeekend(monday))
}

func TestISOWeekHelpers(t *testing.T) {
	t.Parallel()

	wednesday := time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)
	monday, sunday := isoWeekBounds(wednesday)
	require.Equal(t, time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC), monday)
	require.Equal(t, time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC), sunday)

	fromSunday, toSunday := isoWeekBounds(time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC))
	require.Equal(t, time.Date(2025, 12, 29, 0, 0, 0, 0, time.UTC), fromSunday)
	require.Equal(t, time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC), toSunday)

	days := workWeekDays(wednesday)
	require.Equal(t, []time.Time{
		time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
	}, days)
}

func TestNotifyAtUTCMoscow(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)
	hour, minute, err := notifyAtUTC(loc, "09:00")
	require.NoError(t, err)
	require.Equal(t, 6, hour)
	require.Equal(t, 0, minute)
}

package duty

import (
	"time"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	dateLayout      = "2006-01-02"
	dateLabelLayout = "02.01.2006"
	maxCalendarDays = 366
	notifyAtLayout  = "15:04"
)

func parseDate(raw string) (time.Time, error) {
	t, err := time.Parse(dateLayout, raw)
	if err != nil || t.Format(dateLayout) != raw {
		return time.Time{}, xerrors.DutyInvalidDateError(raw)
	}
	return civilDateUTC(t), nil
}

func formatDate(t time.Time) string {
	return civilDateUTC(t).Format(dateLayout)
}

func formatDateLabel(t time.Time) string {
	return civilDateUTC(t).Format(dateLabelLayout)
}

func civilDateUTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func civilToday(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func isoWeekday(t time.Time) int {
	wd := int(civilDateUTC(t).Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

func isWeekend(t time.Time) bool {
	wd := isoWeekday(t)
	return wd == 6 || wd == 7
}

func startOfISOWeek(t time.Time) time.Time {
	t = civilDateUTC(t)
	return t.AddDate(0, 0, 1-isoWeekday(t))
}

func isoWeekBounds(t time.Time) (monday, sunday time.Time) {
	monday = startOfISOWeek(t)
	sunday = monday.AddDate(0, 0, 6)
	return monday, sunday
}

func workWeekDays(t time.Time) []time.Time {
	monday := startOfISOWeek(t)
	friday := monday.AddDate(0, 0, 4)
	days := make([]time.Time, 0, 5)
	_ = eachDate(monday, friday, func(day time.Time) error {
		if !isWeekend(day) {
			days = append(days, day)
		}
		return nil
	})
	return days
}

func inclusiveDays(from, to time.Time) (int, error) {
	from = civilDateUTC(from)
	to = civilDateUTC(to)
	if to.Before(from) {
		return 0, xerrors.DutyDateRangeInvertedError()
	}
	days := int(to.Sub(from).Hours()/24) + 1
	if days > maxCalendarDays {
		return 0, xerrors.DutyDateRangeTooLongError(maxCalendarDays)
	}
	return days, nil
}

func eachDate(from, to time.Time, fn func(time.Time) error) error {
	days, err := inclusiveDays(from, to)
	if err != nil {
		return err
	}
	for i := 0; i < days; i++ {
		day := from.AddDate(0, 0, i)
		if err := fn(civilDateUTC(day)); err != nil {
			return err
		}
	}
	return nil
}

func parseNotifyAt(raw string) (hour, minute int, err error) {
	t, err := time.Parse(notifyAtLayout, raw)
	if err != nil || t.Format(notifyAtLayout) != raw {
		return 0, 0, xerrors.DutyInvalidNotifyTimeError(raw)
	}
	return t.Hour(), t.Minute(), nil
}

func notifyAtUTC(loc *time.Location, notifyAt string) (hour, minute int, err error) {
	h, m, err := parseNotifyAt(notifyAt)
	if err != nil {
		return 0, 0, err
	}
	now := time.Now().In(loc)
	local := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, loc)
	utc := local.UTC()
	return utc.Hour(), utc.Minute(), nil
}

package duty

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func (uc *useCase) Calendar(ctx context.Context, q *query.DutyCalendarQuery) (*common.DutyCalendarResult, error) {
	from, to, err := parseDateRange(q.From, q.To)
	if err != nil {
		return nil, err
	}
	return uc.calendar(ctx, from, to)
}

func (uc *useCase) Today(ctx context.Context) (*common.DutyTodayResult, error) {
	day, err := uc.day(ctx, civilToday(uc.now(), uc.loc))
	if err != nil {
		return nil, err
	}
	return &common.DutyTodayResult{
		Date:        day.Date,
		Assignments: day.Assignments,
	}, nil
}

func (uc *useCase) calendar(ctx context.Context, from, to time.Time) (*common.DutyCalendarResult, error) {
	if _, err := inclusiveDays(from, to); err != nil {
		return nil, err
	}

	members, err := uc.members.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list duty members: %w", err)
	}
	memberByID := make(map[uuid.UUID]*entities.DutyMember, len(members))
	for _, m := range members {
		memberByID[m.ID()] = m
	}

	entries, err := uc.entries.ListByDateRange(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("list duty entries: %w", err)
	}
	holidays, err := uc.holidays.ListByDateRange(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("list duty holidays: %w", err)
	}

	entriesByDate := make(map[string][]*entities.DutyEntry)
	for _, e := range entries {
		key := formatDate(e.Date())
		entriesByDate[key] = append(entriesByDate[key], e)
	}
	holidayByDate := make(map[string]*entities.DutyHoliday, len(holidays))
	for _, h := range holidays {
		holidayByDate[formatDate(h.Date())] = h
	}

	days := make([]*common.DutyDayResult, 0)
	err = eachDate(from, to, func(day time.Time) error {
		days = append(days, buildDay(day, entriesByDate[formatDate(day)], holidayByDate[formatDate(day)], memberByID))
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &common.DutyCalendarResult{
		From:    formatDate(from),
		To:      formatDate(to),
		Days:    days,
		Members: mapper.DutyMembersFromEntities(members),
	}, nil
}

func (uc *useCase) day(ctx context.Context, date time.Time) (*common.DutyDayResult, error) {
	cal, err := uc.calendar(ctx, date, date)
	if err != nil {
		return nil, err
	}
	if len(cal.Days) == 0 {
		return nil, fmt.Errorf("duty day missing: %w", xerrors.ErrNotFound)
	}
	return cal.Days[0], nil
}

func buildDay(
	date time.Time,
	entries []*entities.DutyEntry,
	holiday *entities.DutyHoliday,
	members map[uuid.UUID]*entities.DutyMember,
) *common.DutyDayResult {
	weekday := isoWeekday(date)
	day := &common.DutyDayResult{
		Date:        formatDate(date),
		Weekday:     weekday,
		IsWeekend:   isWeekend(date),
		Assignments: make([]*common.DutyAssignmentResult, 0),
		Vacations:   make([]*common.DutyMemberResult, 0),
	}
	if holiday != nil {
		name := holiday.Name()
		day.IsHoliday = true
		day.HolidayName = &name
	}
	for _, e := range entries {
		member := members[e.MemberID()]
		if member == nil {
			continue
		}
		result := mapper.DutyMemberFromEntity(member)
		switch e.Kind() {
		case entities.DutyEntryKindDuty:
			day.Assignments = append(day.Assignments, &common.DutyAssignmentResult{
				Member: result,
				Role:   member.Role(),
			})
		case entities.DutyEntryKindVacation:
			day.Vacations = append(day.Vacations, result)
		}
	}
	return day
}

func parseDateRange(fromRaw, toRaw string) (time.Time, time.Time, error) {
	from, err := parseDate(fromRaw)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to, err := parseDate(toRaw)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if _, err := inclusiveDays(from, to); err != nil {
		return time.Time{}, time.Time{}, err
	}
	return from, to, nil
}

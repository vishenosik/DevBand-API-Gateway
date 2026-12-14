package duty

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func (uc *useCase) SetDuty(ctx context.Context, cmd *command.SetDutyCommand) (*common.DutyDayResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	member, err := uc.enabledMember(ctx, cmd.MemberID)
	if err != nil {
		return nil, err
	}

	onVacation, err := uc.memberHasKindOnDate(ctx, member.ID(), date, entities.DutyEntryKindVacation)
	if err != nil {
		return nil, err
	}
	if onVacation {
		return nil, xerrors.DutyMemberOnVacationError()
	}

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		return uc.assignDutyOnDate(ctx, member, date)
	})
	if err != nil {
		return nil, err
	}
	return uc.day(ctx, date)
}

func (uc *useCase) SetDutyWeek(ctx context.Context, cmd *command.SetDutyWeekCommand) (*common.DutyCalendarResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	member, err := uc.enabledMember(ctx, cmd.MemberID)
	if err != nil {
		return nil, err
	}

	monday, sunday := isoWeekBounds(date)
	days, err := uc.assignableWorkdays(ctx, member.ID(), date)
	if err != nil {
		return nil, err
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("no workdays available in the week: %w", xerrors.ErrValidation)
	}

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		for _, day := range days {
			if err := uc.assignDutyOnDate(ctx, member, day); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return uc.calendar(ctx, monday, sunday)
}

func (uc *useCase) ClearDuty(ctx context.Context, cmd *command.ClearDutyCommand) (*common.DutyDayResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	if !validDutyRole(cmd.Role) {
		return nil, fmt.Errorf("invalid duty role: %w", xerrors.ErrValidation)
	}
	if err := uc.entries.DeleteDutyByDateAndRole(ctx, date, cmd.Role); err != nil {
		return nil, fmt.Errorf("clear duty: %w", err)
	}
	return uc.day(ctx, date)
}

func (uc *useCase) ClearDutyWeek(ctx context.Context, cmd *command.ClearDutyWeekCommand) (*common.DutyCalendarResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	if !validDutyRole(cmd.Role) {
		return nil, fmt.Errorf("invalid duty role: %w", xerrors.ErrValidation)
	}
	monday, sunday := isoWeekBounds(date)
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		for _, day := range workWeekDays(date) {
			if err := uc.entries.DeleteDutyByDateAndRole(ctx, day, cmd.Role); err != nil {
				return fmt.Errorf("clear duty: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return uc.calendar(ctx, monday, sunday)
}

func (uc *useCase) SwapDuties(ctx context.Context, cmd *command.SwapDutiesCommand) (*common.DutyCalendarResult, error) {
	dateA, err := parseDate(cmd.DateA)
	if err != nil {
		return nil, err
	}
	dateB, err := parseDate(cmd.DateB)
	if err != nil {
		return nil, err
	}
	if dateA.Equal(dateB) {
		return uc.calendar(ctx, dateA, dateB)
	}

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		entriesA, err := uc.dutyEntriesOnDate(ctx, dateA)
		if err != nil {
			return err
		}
		entriesB, err := uc.dutyEntriesOnDate(ctx, dateB)
		if err != nil {
			return err
		}
		if err := uc.rejectVacationLanding(ctx, entriesA, dateB); err != nil {
			return err
		}
		if err := uc.rejectVacationLanding(ctx, entriesB, dateA); err != nil {
			return err
		}

		for _, role := range []entities.DutyMemberRole{entities.DutyMemberRoleDev, entities.DutyMemberRoleQA} {
			if err := uc.entries.DeleteDutyByDateAndRole(ctx, dateA, role); err != nil {
				return fmt.Errorf("clear duty on date a: %w", err)
			}
			if err := uc.entries.DeleteDutyByDateAndRole(ctx, dateB, role); err != nil {
				return fmt.Errorf("clear duty on date b: %w", err)
			}
		}

		if err := uc.upsertDutyEntriesOnDate(ctx, entriesA, dateB); err != nil {
			return err
		}
		return uc.upsertDutyEntriesOnDate(ctx, entriesB, dateA)
	})
	if err != nil {
		return nil, err
	}
	from, to := orderedDates(dateA, dateB)
	return uc.calendar(ctx, from, to)
}

func (uc *useCase) SetVacation(ctx context.Context, cmd *command.SetVacationCommand) (*common.DutyCalendarResult, error) {
	from, to, err := parseDateRange(cmd.From, cmd.To)
	if err != nil {
		return nil, err
	}
	if _, err := uc.members.FindByID(ctx, cmd.MemberID); err != nil {
		return nil, err
	}

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.entries.DeleteByMemberKindAndDateRange(ctx, cmd.MemberID, entities.DutyEntryKindDuty, from, to); err != nil {
			return fmt.Errorf("clear duties during vacation: %w", err)
		}
		return eachDate(from, to, func(day time.Time) error {
			entry := entities.NewDutyEntry(entities.DutyEntryVariants{
				MemberID: cmd.MemberID,
				Date:     day,
				Kind:     entities.DutyEntryKindVacation,
			})
			validated, err := entities.NewValidated(entry)
			if err != nil {
				return fmt.Errorf("validate vacation: %w", xerrors.ErrValidation)
			}
			if _, err := uc.entries.Upsert(ctx, validated); err != nil {
				return fmt.Errorf("upsert vacation: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return uc.calendar(ctx, from, to)
}

func (uc *useCase) ClearVacation(ctx context.Context, cmd *command.ClearVacationCommand) (*common.DutyCalendarResult, error) {
	from, to, err := parseDateRange(cmd.From, cmd.To)
	if err != nil {
		return nil, err
	}
	if _, err := uc.members.FindByID(ctx, cmd.MemberID); err != nil {
		return nil, err
	}
	if err := uc.entries.DeleteByMemberKindAndDateRange(ctx, cmd.MemberID, entities.DutyEntryKindVacation, from, to); err != nil {
		return nil, fmt.Errorf("clear vacation: %w", err)
	}
	return uc.calendar(ctx, from, to)
}

func (uc *useCase) SetHoliday(ctx context.Context, cmd *command.SetHolidayCommand) (*common.DutyDayResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	holiday := entities.NewDutyHoliday(entities.DutyHolidayVariants{
		Date: date,
		Name: stringOrEmpty(cmd.Name),
	})
	validated, err := entities.NewValidated(holiday)
	if err != nil {
		return nil, fmt.Errorf("validate holiday: %w", xerrors.ErrValidation)
	}
	if _, err := uc.holidays.Upsert(ctx, validated); err != nil {
		return nil, fmt.Errorf("upsert holiday: %w", err)
	}
	return uc.day(ctx, date)
}

func (uc *useCase) ClearHoliday(ctx context.Context, cmd *command.ClearHolidayCommand) (*common.DutyDayResult, error) {
	date, err := parseDate(cmd.Date)
	if err != nil {
		return nil, err
	}
	if err := uc.holidays.Delete(ctx, date); err != nil {
		return nil, fmt.Errorf("clear holiday: %w", err)
	}
	return uc.day(ctx, date)
}

func (uc *useCase) enabledMember(ctx context.Context, id uuid.UUID) (*entities.DutyMember, error) {
	member, err := uc.members.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !member.Enabled() {
		return nil, fmt.Errorf("duty member is disabled: %w", xerrors.ErrValidation)
	}
	return member, nil
}

func (uc *useCase) assignableWorkdays(ctx context.Context, memberID uuid.UUID, date time.Time) ([]time.Time, error) {
	days := workWeekDays(date)
	if len(days) == 0 {
		return nil, nil
	}
	entries, err := uc.entries.ListByMemberAndDateRange(ctx, memberID, days[0], days[len(days)-1])
	if err != nil {
		return nil, fmt.Errorf("list member duty entries: %w", err)
	}
	vacation := make(map[string]struct{}, len(entries))
	for _, item := range entries {
		if item.Kind() == entities.DutyEntryKindVacation {
			vacation[formatDate(item.Date())] = struct{}{}
		}
	}
	out := make([]time.Time, 0, len(days))
	for _, day := range days {
		if _, onVacation := vacation[formatDate(day)]; onVacation {
			continue
		}
		out = append(out, day)
	}
	return out, nil
}

func (uc *useCase) assignDutyOnDate(ctx context.Context, member *entities.DutyMember, date time.Time) error {
	if err := uc.entries.DeleteDutyByDateAndRole(ctx, date, member.Role()); err != nil {
		return fmt.Errorf("replace duty for role: %w", err)
	}
	entry := entities.NewDutyEntry(entities.DutyEntryVariants{
		MemberID: member.ID(),
		Date:     date,
		Kind:     entities.DutyEntryKindDuty,
	})
	validated, err := entities.NewValidated(entry)
	if err != nil {
		return fmt.Errorf("validate duty entry: %w", xerrors.ErrValidation)
	}
	if _, err := uc.entries.Upsert(ctx, validated); err != nil {
		return fmt.Errorf("upsert duty entry: %w", err)
	}
	return nil
}

func (uc *useCase) memberHasKindOnDate(
	ctx context.Context,
	memberID uuid.UUID,
	date time.Time,
	kind entities.DutyEntryKind,
) (bool, error) {
	items, err := uc.entries.ListByMemberAndDateRange(ctx, memberID, date, date)
	if err != nil {
		return false, fmt.Errorf("list member duty entries: %w", err)
	}
	for _, item := range items {
		if item.Kind() == kind {
			return true, nil
		}
	}
	return false, nil
}

func (uc *useCase) dutyEntriesOnDate(ctx context.Context, date time.Time) ([]*entities.DutyEntry, error) {
	items, err := uc.entries.ListByDateRange(ctx, date, date)
	if err != nil {
		return nil, fmt.Errorf("list duty entries: %w", err)
	}
	out := make([]*entities.DutyEntry, 0, len(items))
	for _, item := range items {
		if item.Kind() == entities.DutyEntryKindDuty {
			out = append(out, item)
		}
	}
	return out, nil
}

func (uc *useCase) rejectVacationLanding(ctx context.Context, entries []*entities.DutyEntry, landing time.Time) error {
	for _, entry := range entries {
		onVacation, err := uc.memberHasKindOnDate(ctx, entry.MemberID(), landing, entities.DutyEntryKindVacation)
		if err != nil {
			return err
		}
		if onVacation {
			return fmt.Errorf("swap lands on vacation: %w", xerrors.ErrValidation)
		}
	}
	return nil
}

func (uc *useCase) upsertDutyEntriesOnDate(ctx context.Context, entries []*entities.DutyEntry, date time.Time) error {
	for _, entry := range entries {
		next := entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: entry.MemberID(),
			Date:     date,
			Kind:     entities.DutyEntryKindDuty,
		})
		validated, err := entities.NewValidated(next)
		if err != nil {
			return fmt.Errorf("validate swapped duty: %w", xerrors.ErrValidation)
		}
		if _, err := uc.entries.Upsert(ctx, validated); err != nil {
			return fmt.Errorf("upsert swapped duty: %w", err)
		}
	}
	return nil
}

func orderedDates(a, b time.Time) (time.Time, time.Time) {
	if b.Before(a) {
		return b, a
	}
	return a, b
}

func validDutyRole(r entities.DutyMemberRole) bool {
	return r == entities.DutyMemberRoleDev || r == entities.DutyMemberRoleQA
}

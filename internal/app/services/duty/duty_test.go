package duty

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type recordingEventPub struct {
	published []events.DomainEvent
}

func (r *recordingEventPub) Publish(event events.DomainEvent) error {
	r.published = append(r.published, event)
	return nil
}

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func newMember(role entities.DutyMemberRole, enabled bool) *entities.DutyMember {
	return entities.NewDutyMember(entities.DutyMemberVariants{
		DisplayName: "Test Member",
		Role:        role,
		Enabled:     enabled,
	})
}

func newUC(
	t *testing.T,
	members repositories.DutyMemberRepository,
	entries repositories.DutyEntryRepository,
	holidays repositories.DutyHolidayRepository,
) *useCase {
	t.Helper()
	if members == nil {
		members = mocks.NewMockDutyMemberRepository(t)
	}
	if entries == nil {
		entries = mocks.NewMockDutyEntryRepository(t)
	}
	if holidays == nil {
		holidays = mocks.NewMockDutyHolidayRepository(t)
	}
	uc := New(members, entries, holidays, nopTxManager{}, nil, nil, Config{
		Timezone: time.UTC,
		NotifyAt: "09:00",
	}).(*useCase)
	return uc
}

func stubCalendarReads(
	members *mocks.MockDutyMemberRepository,
	entries *mocks.MockDutyEntryRepository,
	holidays *mocks.MockDutyHolidayRepository,
	people []*entities.DutyMember,
	dutyEntries []*entities.DutyEntry,
	holidayItems []*entities.DutyHoliday,
) {
	members.EXPECT().FindAll(mock.Anything).Return(people, nil)
	entries.EXPECT().ListByDateRange(mock.Anything, mock.Anything, mock.Anything).Return(dutyEntries, nil)
	holidays.EXPECT().ListByDateRange(mock.Anything, mock.Anything, mock.Anything).Return(holidayItems, nil)
}

func TestUseCase_SetDutyReplacesSameRole(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, true)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, member.ID(), mock.Anything, mock.Anything).
		Return([]*entities.DutyEntry{}, nil).Once()
	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, mock.Anything, entities.DutyMemberRoleDev).
		Return(nil).Once()
	entries.EXPECT().Upsert(mock.Anything, mock.Anything).Return(
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindDuty,
		}),
		nil,
	).Once()
	stubCalendarReads(members, entries, holidays, []*entities.DutyMember{member}, []*entities.DutyEntry{
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindDuty,
		}),
	}, nil)

	got, err := newUC(t, members, entries, holidays).SetDuty(context.Background(), &command.SetDutyCommand{
		Date:     "2026-01-05",
		MemberID: member.ID(),
	})
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.Date)
	require.Len(t, got.Assignments, 1)
	require.Equal(t, member.ID(), got.Assignments[0].Member.ID)
}

func TestUseCase_VacationBlocksSetDuty(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, true)
	date := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, member.ID(), date, date).Return([]*entities.DutyEntry{
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     date,
			Kind:     entities.DutyEntryKindVacation,
		}),
	}, nil).Once()

	got, err := newUC(t, members, entries, nil).SetDuty(context.Background(), &command.SetDutyCommand{
		Date:     "2026-01-05",
		MemberID: member.ID(),
	})
	require.ErrorIs(t, err, xerrors.DutyMemberOnVacationError())
	require.Nil(t, got)
}

func TestUseCase_SetDutyWeekAssignsWorkdays(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, true)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, member.ID(), mock.Anything, mock.Anything).
		Return([]*entities.DutyEntry{}, nil).Once()
	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, mock.Anything, entities.DutyMemberRoleDev).
		Return(nil).Times(5)
	entries.EXPECT().Upsert(mock.Anything, mock.Anything).Return(
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindDuty,
		}),
		nil,
	).Times(5)
	stubCalendarReads(members, entries, holidays, []*entities.DutyMember{member}, nil, nil)

	got, err := newUC(t, members, entries, holidays).SetDutyWeek(context.Background(), &command.SetDutyWeekCommand{
		Date:     "2026-01-07",
		MemberID: member.ID(),
	})
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.From)
	require.Equal(t, "2026-01-11", got.To)
	require.Len(t, got.Days, 7)
}

func TestUseCase_SetDutyWeekSkipsVacationDays(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, true)
	vacationDay := time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, member.ID(), mock.Anything, mock.Anything).
		Return([]*entities.DutyEntry{
			entities.NewDutyEntry(entities.DutyEntryVariants{
				MemberID: member.ID(),
				Date:     vacationDay,
				Kind:     entities.DutyEntryKindVacation,
			}),
		}, nil).Once()
	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, mock.Anything, entities.DutyMemberRoleDev).
		Return(nil).Times(4)
	entries.EXPECT().Upsert(mock.Anything, mock.Anything).Return(
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindDuty,
		}),
		nil,
	).Times(4)
	stubCalendarReads(members, entries, holidays, []*entities.DutyMember{member}, nil, nil)

	got, err := newUC(t, members, entries, holidays).SetDutyWeek(context.Background(), &command.SetDutyWeekCommand{
		Date:     "2026-01-07",
		MemberID: member.ID(),
	})
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.From)
}

func TestUseCase_SetDutyWeekFailsWhenNoWorkdays(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleQA, true)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)

	vacations := make([]*entities.DutyEntry, 0, 5)
	for _, day := range workWeekDays(time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)) {
		vacations = append(vacations, entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     day,
			Kind:     entities.DutyEntryKindVacation,
		}))
	}

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, member.ID(), mock.Anything, mock.Anything).
		Return(vacations, nil).Once()

	got, err := newUC(t, members, entries, nil).SetDutyWeek(context.Background(), &command.SetDutyWeekCommand{
		Date:     "2026-01-07",
		MemberID: member.ID(),
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Nil(t, got)
}

func TestUseCase_ClearDutyWeek(t *testing.T) {
	t.Parallel()

	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, mock.Anything, entities.DutyMemberRoleDev).
		Return(nil).Times(5)
	stubCalendarReads(members, entries, holidays, nil, nil, nil)

	got, err := newUC(t, members, entries, holidays).ClearDutyWeek(context.Background(), &command.ClearDutyWeekCommand{
		Date: "2026-01-07",
		Role: entities.DutyMemberRoleDev,
	})
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.From)
	require.Equal(t, "2026-01-11", got.To)
}

func TestUseCase_SetVacationClearsMemberDuties(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleQA, true)
	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()
	entries.EXPECT().DeleteByMemberKindAndDateRange(
		mock.Anything,
		member.ID(),
		entities.DutyEntryKindDuty,
		mock.Anything,
		mock.Anything,
	).Return(nil).Once()
	entries.EXPECT().Upsert(mock.Anything, mock.Anything).Return(
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindVacation,
		}),
		nil,
	).Times(2)
	stubCalendarReads(members, entries, holidays, []*entities.DutyMember{member}, []*entities.DutyEntry{
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindVacation,
		}),
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: member.ID(),
			Date:     time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC),
			Kind:     entities.DutyEntryKindVacation,
		}),
	}, nil)

	got, err := newUC(t, members, entries, holidays).SetVacation(context.Background(), &command.SetVacationCommand{
		MemberID: member.ID(),
		From:     "2026-01-05",
		To:       "2026-01-06",
	})
	require.NoError(t, err)
	require.Len(t, got.Days, 2)
	require.Empty(t, got.Days[0].Assignments)
	require.Len(t, got.Days[0].Vacations, 1)
}

func TestUseCase_SwapDuties(t *testing.T) {
	t.Parallel()

	dev := newMember(entities.DutyMemberRoleDev, true)
	dateA := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	dateB := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)
	entryA := entities.NewDutyEntry(entities.DutyEntryVariants{
		MemberID: dev.ID(),
		Date:     dateA,
		Kind:     entities.DutyEntryKindDuty,
	})

	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)

	entries.EXPECT().ListByDateRange(mock.Anything, dateA, dateA).Return([]*entities.DutyEntry{entryA}, nil).Once()
	entries.EXPECT().ListByDateRange(mock.Anything, dateB, dateB).Return([]*entities.DutyEntry{}, nil).Once()
	entries.EXPECT().ListByMemberAndDateRange(mock.Anything, dev.ID(), dateB, dateB).
		Return([]*entities.DutyEntry{}, nil).Once()
	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, dateA, mock.Anything).Return(nil).Twice()
	entries.EXPECT().DeleteDutyByDateAndRole(mock.Anything, dateB, mock.Anything).Return(nil).Twice()
	entries.EXPECT().Upsert(mock.Anything, mock.Anything).Return(
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: dev.ID(),
			Date:     dateB,
			Kind:     entities.DutyEntryKindDuty,
		}),
		nil,
	).Once()
	stubCalendarReads(members, entries, holidays, []*entities.DutyMember{dev}, []*entities.DutyEntry{
		entities.NewDutyEntry(entities.DutyEntryVariants{
			MemberID: dev.ID(),
			Date:     dateB,
			Kind:     entities.DutyEntryKindDuty,
		}),
	}, nil)

	got, err := newUC(t, members, entries, holidays).SwapDuties(context.Background(), &command.SwapDutiesCommand{
		DateA: "2026-01-05",
		DateB: "2026-01-06",
	})
	require.NoError(t, err)
	require.Equal(t, "2026-01-05", got.From)
	require.Equal(t, "2026-01-06", got.To)
}

func TestUseCase_InvalidDate(t *testing.T) {
	t.Parallel()

	uc := newUC(t, mocks.NewMockDutyMemberRepository(t), mocks.NewMockDutyEntryRepository(t), mocks.NewMockDutyHolidayRepository(t))
	got, err := uc.Calendar(context.Background(), &query.DutyCalendarQuery{From: "nope", To: "2026-01-01"})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Nil(t, got)
}

func TestUseCase_CalendarWeekendAndHoliday(t *testing.T) {
	t.Parallel()

	members := mocks.NewMockDutyMemberRepository(t)
	entries := mocks.NewMockDutyEntryRepository(t)
	holidays := mocks.NewMockDutyHolidayRepository(t)
	holiday := entities.NewDutyHoliday(entities.DutyHolidayVariants{
		Date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Name: "Новый год",
	})
	stubCalendarReads(members, entries, holidays, nil, nil, []*entities.DutyHoliday{holiday})

	got, err := newUC(t, members, entries, holidays).Calendar(context.Background(), &query.DutyCalendarQuery{
		From: "2026-01-01",
		To:   "2026-01-04",
	})
	require.NoError(t, err)
	require.Len(t, got.Days, 4)

	require.True(t, got.Days[0].IsHoliday)
	require.Equal(t, "Новый год", *got.Days[0].HolidayName)
	require.Equal(t, 4, got.Days[0].Weekday) // Thursday
	require.False(t, got.Days[0].IsWeekend)

	require.True(t, got.Days[2].IsWeekend) // Saturday 2026-01-03
	require.Equal(t, 6, got.Days[2].Weekday)
	require.True(t, got.Days[3].IsWeekend) // Sunday
	require.Equal(t, 7, got.Days[3].Weekday)
}

func TestUseCase_DisabledMemberCannotBeAssigned(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, false)
	members := mocks.NewMockDutyMemberRepository(t)
	members.EXPECT().FindByID(mock.Anything, member.ID()).Return(member, nil).Once()

	got, err := newUC(t, members, nil, nil).SetDuty(context.Background(), &command.SetDutyCommand{
		Date:     "2026-01-05",
		MemberID: member.ID(),
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Nil(t, got)
}

func TestUseCase_NotifyWorkdayOnly(t *testing.T) {
	t.Parallel()

	member := newMember(entities.DutyMemberRoleDev, true)
	newYear := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		now      time.Time
		holidays []*entities.DutyHoliday
		wantPub  bool
	}{
		{
			name: "skip weekend",
			now:  time.Date(2026, 1, 3, 9, 0, 0, 0, time.UTC),
		},
		{
			name: "skip holiday",
			now:  time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
			holidays: []*entities.DutyHoliday{
				entities.NewDutyHoliday(entities.DutyHolidayVariants{
					Date: newYear,
					Name: "Новый год",
				}),
			},
		},
		{
			name:    "send on weekday with assignments",
			now:     time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC),
			wantPub: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			date := civilToday(tc.now, time.UTC)
			members := mocks.NewMockDutyMemberRepository(t)
			entries := mocks.NewMockDutyEntryRepository(t)
			holidays := mocks.NewMockDutyHolidayRepository(t)
			bus := &recordingEventPub{}
			stubCalendarReads(members, entries, holidays, []*entities.DutyMember{member}, []*entities.DutyEntry{
				entities.NewDutyEntry(entities.DutyEntryVariants{
					MemberID: member.ID(),
					Date:     date,
					Kind:     entities.DutyEntryKindDuty,
				}),
			}, tc.holidays)

			uc := newUC(t, members, entries, holidays)
			uc.bus = bus
			uc.now = func() time.Time { return tc.now }

			uc.notify(context.Background())
			if !tc.wantPub {
				require.Empty(t, bus.published)
				return
			}
			require.Len(t, bus.published, 1)
			got, ok := bus.published[0].(events.DutyReminderRequested)
			require.True(t, ok)
			require.Equal(t, formatDateLabel(date), got.DateLabel)
			require.Len(t, got.Assignments, 1)
			require.Equal(t, member.ID(), got.Assignments[0].MemberID)
		})
	}
}

package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type DutyUseCase interface {
	ListMembers(ctx context.Context) ([]*common.DutyMemberResult, error)
	Calendar(ctx context.Context, q *query.DutyCalendarQuery) (*common.DutyCalendarResult, error)
	Today(ctx context.Context) (*common.DutyTodayResult, error)

	CreateMember(ctx context.Context, cmd *command.CreateDutyMemberCommand) (*common.DutyMemberResult, error)
	UpdateMember(ctx context.Context, cmd *command.UpdateDutyMemberCommand) (*common.DutyMemberResult, error)
	DeleteMember(ctx context.Context, cmd *command.DeleteDutyMemberCommand) (*common.DeleteResult, error)

	SetDuty(ctx context.Context, cmd *command.SetDutyCommand) (*common.DutyDayResult, error)
	SetDutyWeek(ctx context.Context, cmd *command.SetDutyWeekCommand) (*common.DutyCalendarResult, error)
	ClearDuty(ctx context.Context, cmd *command.ClearDutyCommand) (*common.DutyDayResult, error)
	ClearDutyWeek(ctx context.Context, cmd *command.ClearDutyWeekCommand) (*common.DutyCalendarResult, error)
	SwapDuties(ctx context.Context, cmd *command.SwapDutiesCommand) (*common.DutyCalendarResult, error)
	SetVacation(ctx context.Context, cmd *command.SetVacationCommand) (*common.DutyCalendarResult, error)
	ClearVacation(ctx context.Context, cmd *command.ClearVacationCommand) (*common.DutyCalendarResult, error)
	SetHoliday(ctx context.Context, cmd *command.SetHolidayCommand) (*common.DutyDayResult, error)
	ClearHoliday(ctx context.Context, cmd *command.ClearHolidayCommand) (*common.DutyDayResult, error)

	Run(ctx context.Context) error
}

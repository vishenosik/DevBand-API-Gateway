package command

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type CreateDutyMemberCommand struct {
	DisplayName      string
	TelegramUsername *string
	Role             entities.DutyMemberRole
	Enabled          bool
}

type UpdateDutyMemberCommand struct {
	ID               uuid.UUID
	DisplayName      *string
	TelegramUsername *string
	Role             *entities.DutyMemberRole
	Enabled          *bool
}

type DeleteDutyMemberCommand struct {
	ID uuid.UUID
}

type SetDutyCommand struct {
	Date     string
	MemberID uuid.UUID
}

type SetDutyWeekCommand struct {
	Date     string
	MemberID uuid.UUID
}

type ClearDutyCommand struct {
	Date string
	Role entities.DutyMemberRole
}

type ClearDutyWeekCommand struct {
	Date string
	Role entities.DutyMemberRole
}

type SwapDutiesCommand struct {
	DateA string
	DateB string
}

type SetVacationCommand struct {
	MemberID uuid.UUID
	From     string
	To       string
}

type ClearVacationCommand struct {
	MemberID uuid.UUID
	From     string
	To       string
}

type SetHolidayCommand struct {
	Date string
	Name *string
}

type ClearHolidayCommand struct {
	Date string
}

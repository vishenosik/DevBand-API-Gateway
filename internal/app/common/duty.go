package common

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type DutyMemberResult struct {
	ID               uuid.UUID
	DisplayName      string
	TelegramUsername *string
	Role             entities.DutyMemberRole
	Enabled          bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type DutyAssignmentResult struct {
	Member *DutyMemberResult
	Role   entities.DutyMemberRole
}

type DutyDayResult struct {
	Date        string
	Weekday     int
	IsWeekend   bool
	IsHoliday   bool
	HolidayName *string
	Assignments []*DutyAssignmentResult
	Vacations   []*DutyMemberResult
}

type DutyCalendarResult struct {
	From    string
	To      string
	Days    []*DutyDayResult
	Members []*DutyMemberResult
}

type DutyTodayResult struct {
	Date        string
	Assignments []*DutyAssignmentResult
}

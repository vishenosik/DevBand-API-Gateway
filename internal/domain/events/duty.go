package events

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type DutyReminderAssignment struct {
	MemberID         uuid.UUID
	DisplayName      string
	TelegramUsername string
	Role             entities.DutyMemberRole
}

type DutyReminderRequested struct {
	base
	DateLabel   string
	Assignments []DutyReminderAssignment
}

func NewDutyReminderRequested(dateLabel string, assignments []DutyReminderAssignment) DutyReminderRequested {
	copied := make([]DutyReminderAssignment, len(assignments))
	copy(copied, assignments)
	return DutyReminderRequested{
		base:        newBase(uuid.Nil),
		DateLabel:   dateLabel,
		Assignments: copied,
	}
}

func (e DutyReminderRequested) EventName() string { return "duty.reminder.requested" }

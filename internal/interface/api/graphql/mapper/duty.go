package gqlmapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func DutyMember(m *common.DutyMemberResult) *generated.DutyMember {
	if m == nil {
		return nil
	}
	return &generated.DutyMember{
		ID:               m.ID.String(),
		DisplayName:      m.DisplayName,
		TelegramUsername: m.TelegramUsername,
		Role:             DutyMemberRole(m.Role),
		Enabled:          m.Enabled,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

func DutyMembers(items []*common.DutyMemberResult) []*generated.DutyMember {
	out := make([]*generated.DutyMember, len(items))
	for i, item := range items {
		out[i] = DutyMember(item)
	}
	return out
}

func DutyAssignment(a *common.DutyAssignmentResult) *generated.DutyAssignment {
	if a == nil {
		return nil
	}
	return &generated.DutyAssignment{
		Member: DutyMember(a.Member),
		Role:   DutyMemberRole(a.Role),
	}
}

func DutyAssignments(items []*common.DutyAssignmentResult) []*generated.DutyAssignment {
	out := make([]*generated.DutyAssignment, len(items))
	for i, item := range items {
		out[i] = DutyAssignment(item)
	}
	return out
}

func DutyDay(d *common.DutyDayResult) *generated.DutyDay {
	if d == nil {
		return nil
	}
	return &generated.DutyDay{
		Date:        d.Date,
		Weekday:     d.Weekday,
		IsWeekend:   d.IsWeekend,
		IsHoliday:   d.IsHoliday,
		HolidayName: d.HolidayName,
		Assignments: DutyAssignments(d.Assignments),
		Vacations:   DutyMembers(d.Vacations),
	}
}

func DutyCalendar(c *common.DutyCalendarResult) *generated.DutyCalendar {
	if c == nil {
		return nil
	}
	days := make([]*generated.DutyDay, len(c.Days))
	for i, day := range c.Days {
		days[i] = DutyDay(day)
	}
	return &generated.DutyCalendar{
		From:    c.From,
		To:      c.To,
		Days:    days,
		Members: DutyMembers(c.Members),
	}
}

func DutyToday(t *common.DutyTodayResult) *generated.DutyToday {
	if t == nil {
		return nil
	}
	return &generated.DutyToday{
		Date:        t.Date,
		Assignments: DutyAssignments(t.Assignments),
	}
}

func DutyMemberRole(role entities.DutyMemberRole) generated.DutyMemberRole {
	switch role {
	case entities.DutyMemberRoleQA:
		return generated.DutyMemberRoleQa
	default:
		return generated.DutyMemberRoleDev
	}
}

func DutyMemberRoleFromGraphQL(role generated.DutyMemberRole) entities.DutyMemberRole {
	switch role {
	case generated.DutyMemberRoleQa:
		return entities.DutyMemberRoleQA
	default:
		return entities.DutyMemberRoleDev
	}
}

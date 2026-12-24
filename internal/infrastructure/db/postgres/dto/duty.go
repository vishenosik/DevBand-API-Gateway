package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbCreateDutyMemberParams(member entities.ValidatedDutyMember) db.CreateDutyMemberParams {
	m := member.Value
	return db.CreateDutyMemberParams{
		ID:               m.ID(),
		DisplayName:      m.DisplayName(),
		TelegramUsername: textFromString(m.TelegramUsername()),
		Role:             db.DutyMemberRole(m.Role()),
		Enabled:          m.Enabled(),
		CreatedAt:        timestamptzFromTime(m.CreatedAt()),
		UpdatedAt:        timestamptzFromTime(m.UpdatedAt()),
	}
}

func ToDbUpdateDutyMemberParams(member entities.ValidatedDutyMember) db.UpdateDutyMemberParams {
	m := member.Value
	return db.UpdateDutyMemberParams{
		ID:               m.ID(),
		DisplayName:      m.DisplayName(),
		TelegramUsername: textFromString(m.TelegramUsername()),
		Role:             db.DutyMemberRole(m.Role()),
		Enabled:          m.Enabled(),
		UpdatedAt:        timestamptzFromTime(m.UpdatedAt()),
	}
}

func FromDbDutyMember(row db.DutyMember) *entities.DutyMember {
	return entities.NewDutyMember(
		entities.DutyMemberVariants{
			DisplayName:      row.DisplayName,
			TelegramUsername: stringFromText(row.TelegramUsername),
			Role:             entities.DutyMemberRole(row.Role),
			Enabled:          row.Enabled,
		},
		entities.CreatedDutyMember(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbDutyMemberList(rows []db.DutyMember) []*entities.DutyMember {
	out := make([]*entities.DutyMember, len(rows))
	for i, row := range rows {
		out[i] = FromDbDutyMember(row)
	}
	return out
}

func ToDbUpsertDutyEntryParams(entry entities.ValidatedDutyEntry) db.UpsertDutyEntryParams {
	e := entry.Value
	return db.UpsertDutyEntryParams{
		ID:        e.ID(),
		MemberID:  e.MemberID(),
		OnDate:    civilDateUTC(e.Date()),
		Kind:      db.DutyEntryKind(e.Kind()),
		CreatedAt: timestamptzFromTime(e.CreatedAt()),
		UpdatedAt: timestamptzFromTime(e.UpdatedAt()),
	}
}

func ToDbListDutyEntriesByDateRangeParams(from, to time.Time) db.ListDutyEntriesByDateRangeParams {
	return db.ListDutyEntriesByDateRangeParams{
		FromDate: civilDateUTC(from),
		ToDate:   civilDateUTC(to),
	}
}

func ToDbListDutyEntriesByMemberAndDateRangeParams(
	memberID uuid.UUID,
	from, to time.Time,
) db.ListDutyEntriesByMemberAndDateRangeParams {
	return db.ListDutyEntriesByMemberAndDateRangeParams{
		MemberID: memberID,
		FromDate: civilDateUTC(from),
		ToDate:   civilDateUTC(to),
	}
}

func ToDbGetDutyEntryByDateAndRoleParams(
	date time.Time,
	role entities.DutyMemberRole,
) db.GetDutyEntryByDateAndRoleParams {
	return db.GetDutyEntryByDateAndRoleParams{
		OnDate: civilDateUTC(date),
		Role:   db.DutyMemberRole(role),
	}
}

func ToDbDeleteDutyByDateAndRoleParams(
	date time.Time,
	role entities.DutyMemberRole,
) db.DeleteDutyByDateAndRoleParams {
	return db.DeleteDutyByDateAndRoleParams{
		OnDate: civilDateUTC(date),
		Role:   db.DutyMemberRole(role),
	}
}

func ToDbDeleteDutyEntriesByMemberKindAndDateRangeParams(
	memberID uuid.UUID,
	kind entities.DutyEntryKind,
	from, to time.Time,
) db.DeleteDutyEntriesByMemberKindAndDateRangeParams {
	return db.DeleteDutyEntriesByMemberKindAndDateRangeParams{
		MemberID: memberID,
		Kind:     db.DutyEntryKind(kind),
		FromDate: civilDateUTC(from),
		ToDate:   civilDateUTC(to),
	}
}

func FromDbDutyEntry(row db.DutyEntry) *entities.DutyEntry {
	return entities.NewDutyEntry(
		entities.DutyEntryVariants{
			MemberID: row.MemberID,
			Date:     civilDateUTC(row.OnDate),
			Kind:     entities.DutyEntryKind(row.Kind),
		},
		entities.CreatedDutyEntry(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbDutyEntryList(rows []db.DutyEntry) []*entities.DutyEntry {
	out := make([]*entities.DutyEntry, len(rows))
	for i, row := range rows {
		out[i] = FromDbDutyEntry(row)
	}
	return out
}

func ToDbUpsertDutyHolidayParams(holiday entities.ValidatedDutyHoliday) db.UpsertDutyHolidayParams {
	h := holiday.Value
	return db.UpsertDutyHolidayParams{
		OnDate:    civilDateUTC(h.Date()),
		Name:      h.Name(),
		CreatedAt: timestamptzFromTime(h.CreatedAt()),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	}
}

func ToDbDutyHolidayDate(date time.Time) time.Time {
	return civilDateUTC(date)
}

func ToDbListDutyHolidaysByDateRangeParams(from, to time.Time) db.ListDutyHolidaysByDateRangeParams {
	return db.ListDutyHolidaysByDateRangeParams{
		FromDate: civilDateUTC(from),
		ToDate:   civilDateUTC(to),
	}
}

func FromDbDutyHoliday(row db.DutyHoliday) *entities.DutyHoliday {
	return entities.NewDutyHoliday(
		entities.DutyHolidayVariants{
			Date: civilDateUTC(row.OnDate),
			Name: row.Name,
		},
		entities.CreatedDutyHoliday(
			timeFromTimestamptz(row.CreatedAt),
			timeFromTimestamptz(row.UpdatedAt),
		),
	)
}

func FromDbDutyHolidayList(rows []db.DutyHoliday) []*entities.DutyHoliday {
	out := make([]*entities.DutyHoliday, len(rows))
	for i, row := range rows {
		out[i] = FromDbDutyHoliday(row)
	}
	return out
}

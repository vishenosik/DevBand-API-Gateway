package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type dutyMemberRepository struct {
	queries *db.Queries
}

func NewDutyMemberRepository(queries *db.Queries) repositories.DutyMemberRepository {
	return &dutyMemberRepository{queries: queries}
}

func (r *dutyMemberRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *dutyMemberRepository) Create(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error) {
	m := member.Value
	row, err := r.q(ctx).CreateDutyMember(ctx, db.CreateDutyMemberParams{
		ID:               m.ID(),
		DisplayName:      m.DisplayName(),
		TelegramUsername: textFromString(m.TelegramUsername()),
		Role:             db.DutyMemberRole(m.Role()),
		Enabled:          m.Enabled(),
		CreatedAt:        timestamptzFromTime(m.CreatedAt()),
		UpdatedAt:        timestamptzFromTime(m.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return fromDBDutyMember(row), nil
}

func (r *dutyMemberRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.DutyMember, error) {
	row, err := r.q(ctx).GetDutyMemberById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBDutyMember(row), nil
}

func (r *dutyMemberRepository) FindAll(ctx context.Context) ([]*entities.DutyMember, error) {
	rows, err := r.q(ctx).ListDutyMembers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.DutyMember, len(rows))
	for i, row := range rows {
		out[i] = fromDBDutyMember(row)
	}
	return out, nil
}

func (r *dutyMemberRepository) Update(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error) {
	m := member.Value
	row, err := r.q(ctx).UpdateDutyMember(ctx, db.UpdateDutyMemberParams{
		ID:               m.ID(),
		DisplayName:      m.DisplayName(),
		TelegramUsername: textFromString(m.TelegramUsername()),
		Role:             db.DutyMemberRole(m.Role()),
		Enabled:          m.Enabled(),
		UpdatedAt:        timestamptzFromTime(m.UpdatedAt()),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, mapPgError(err)
	}
	return fromDBDutyMember(row), nil
}

func (r *dutyMemberRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteDutyMember(ctx, id)
}

func fromDBDutyMember(row db.DutyMember) *entities.DutyMember {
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

type dutyEntryRepository struct {
	queries *db.Queries
}

func NewDutyEntryRepository(queries *db.Queries) repositories.DutyEntryRepository {
	return &dutyEntryRepository{queries: queries}
}

func (r *dutyEntryRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *dutyEntryRepository) Upsert(ctx context.Context, entry entities.ValidatedDutyEntry) (*entities.DutyEntry, error) {
	e := entry.Value
	row, err := r.q(ctx).UpsertDutyEntry(ctx, db.UpsertDutyEntryParams{
		ID:        e.ID(),
		MemberID:  e.MemberID(),
		OnDate:    civilDateParam(e.Date()),
		Kind:      db.DutyEntryKind(e.Kind()),
		CreatedAt: timestamptzFromTime(e.CreatedAt()),
		UpdatedAt: timestamptzFromTime(e.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return fromDBDutyEntry(row), nil
}

func (r *dutyEntryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteDutyEntry(ctx, id)
}

func (r *dutyEntryRepository) ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyEntry, error) {
	rows, err := r.q(ctx).ListDutyEntriesByDateRange(ctx, db.ListDutyEntriesByDateRangeParams{
		FromDate: civilDateParam(from),
		ToDate:   civilDateParam(to),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*entities.DutyEntry, len(rows))
	for i, row := range rows {
		out[i] = fromDBDutyEntry(row)
	}
	return out, nil
}

func (r *dutyEntryRepository) ListByMemberAndDateRange(
	ctx context.Context,
	memberID uuid.UUID,
	from, to time.Time,
) ([]*entities.DutyEntry, error) {
	rows, err := r.q(ctx).ListDutyEntriesByMemberAndDateRange(ctx, db.ListDutyEntriesByMemberAndDateRangeParams{
		MemberID: memberID,
		FromDate: civilDateParam(from),
		ToDate:   civilDateParam(to),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*entities.DutyEntry, len(rows))
	for i, row := range rows {
		out[i] = fromDBDutyEntry(row)
	}
	return out, nil
}

func (r *dutyEntryRepository) FindDutyByDateAndRole(
	ctx context.Context,
	date time.Time,
	role entities.DutyMemberRole,
) (*entities.DutyEntry, error) {
	row, err := r.q(ctx).GetDutyEntryByDateAndRole(ctx, db.GetDutyEntryByDateAndRoleParams{
		OnDate: civilDateParam(date),
		Role:   db.DutyMemberRole(role),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBDutyEntry(row), nil
}

func (r *dutyEntryRepository) DeleteDutyByDateAndRole(
	ctx context.Context,
	date time.Time,
	role entities.DutyMemberRole,
) error {
	return r.q(ctx).DeleteDutyByDateAndRole(ctx, db.DeleteDutyByDateAndRoleParams{
		OnDate: civilDateParam(date),
		Role:   db.DutyMemberRole(role),
	})
}

func (r *dutyEntryRepository) DeleteByMemberKindAndDateRange(
	ctx context.Context,
	memberID uuid.UUID,
	kind entities.DutyEntryKind,
	from, to time.Time,
) error {
	return r.q(ctx).DeleteDutyEntriesByMemberKindAndDateRange(ctx, db.DeleteDutyEntriesByMemberKindAndDateRangeParams{
		MemberID: memberID,
		Kind:     db.DutyEntryKind(kind),
		FromDate: civilDateParam(from),
		ToDate:   civilDateParam(to),
	})
}

func (r *dutyEntryRepository) DeleteByMemberID(ctx context.Context, memberID uuid.UUID) error {
	return r.q(ctx).DeleteDutyEntriesByMemberId(ctx, memberID)
}

func fromDBDutyEntry(row db.DutyEntry) *entities.DutyEntry {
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

type dutyHolidayRepository struct {
	queries *db.Queries
}

func NewDutyHolidayRepository(queries *db.Queries) repositories.DutyHolidayRepository {
	return &dutyHolidayRepository{queries: queries}
}

func (r *dutyHolidayRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *dutyHolidayRepository) Upsert(ctx context.Context, holiday entities.ValidatedDutyHoliday) (*entities.DutyHoliday, error) {
	h := holiday.Value
	row, err := r.q(ctx).UpsertDutyHoliday(ctx, db.UpsertDutyHolidayParams{
		OnDate:    civilDateParam(h.Date()),
		Name:      h.Name(),
		CreatedAt: timestamptzFromTime(h.CreatedAt()),
		UpdatedAt: timestamptzFromTime(h.UpdatedAt()),
	})
	if err != nil {
		return nil, mapPgError(err)
	}
	return fromDBDutyHoliday(row), nil
}

func (r *dutyHolidayRepository) Delete(ctx context.Context, date time.Time) error {
	return r.q(ctx).DeleteDutyHoliday(ctx, civilDateParam(date))
}

func (r *dutyHolidayRepository) ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyHoliday, error) {
	rows, err := r.q(ctx).ListDutyHolidaysByDateRange(ctx, db.ListDutyHolidaysByDateRangeParams{
		FromDate: civilDateParam(from),
		ToDate:   civilDateParam(to),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*entities.DutyHoliday, len(rows))
	for i, row := range rows {
		out[i] = fromDBDutyHoliday(row)
	}
	return out, nil
}

func (r *dutyHolidayRepository) FindByDate(ctx context.Context, date time.Time) (*entities.DutyHoliday, error) {
	row, err := r.q(ctx).GetDutyHolidayByDate(ctx, civilDateParam(date))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBDutyHoliday(row), nil
}

func fromDBDutyHoliday(row db.DutyHoliday) *entities.DutyHoliday {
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

func civilDateParam(t time.Time) time.Time {
	return civilDateUTC(t)
}

func civilDateUTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

var (
	_ repositories.DutyMemberRepository  = (*dutyMemberRepository)(nil)
	_ repositories.DutyEntryRepository   = (*dutyEntryRepository)(nil)
	_ repositories.DutyHolidayRepository = (*dutyHolidayRepository)(nil)
)

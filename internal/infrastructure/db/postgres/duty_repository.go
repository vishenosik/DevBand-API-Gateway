package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type dutyMemberRepository struct {
	pool *Pool
}

func (p *Pool) DutyMemberRepository() repositories.DutyMemberRepository {
	return &dutyMemberRepository{pool: p}
}

func (r *dutyMemberRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *dutyMemberRepository) Create(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error) {
	row, err := r.q(ctx).CreateDutyMember(ctx, dto.ToDbCreateDutyMemberParams(member))
	if err != nil {
		return nil, fmt.Errorf("create duty member: %w", dto.PgError(err))
	}
	return dto.FromDbDutyMember(row), nil
}

func (r *dutyMemberRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.DutyMember, error) {
	row, err := r.q(ctx).GetDutyMemberById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get duty member by id: %w", err)
	}
	return dto.FromDbDutyMember(row), nil
}

func (r *dutyMemberRepository) FindAll(ctx context.Context) ([]*entities.DutyMember, error) {
	rows, err := r.q(ctx).ListDutyMembers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list duty members: %w", err)
	}
	return dto.FromDbDutyMemberList(rows), nil
}

func (r *dutyMemberRepository) Update(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error) {
	row, err := r.q(ctx).UpdateDutyMember(ctx, dto.ToDbUpdateDutyMemberParams(member))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("update duty member: %w", dto.PgError(err))
	}
	return dto.FromDbDutyMember(row), nil
}

func (r *dutyMemberRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteDutyMember(ctx, id); err != nil {
		return fmt.Errorf("delete duty member: %w", err)
	}
	return nil
}

type dutyEntryRepository struct {
	pool *Pool
}

func (p *Pool) DutyEntryRepository() repositories.DutyEntryRepository {
	return &dutyEntryRepository{pool: p}
}

func (r *dutyEntryRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *dutyEntryRepository) Upsert(ctx context.Context, entry entities.ValidatedDutyEntry) (*entities.DutyEntry, error) {
	row, err := r.q(ctx).UpsertDutyEntry(ctx, dto.ToDbUpsertDutyEntryParams(entry))
	if err != nil {
		return nil, fmt.Errorf("upsert duty entry: %w", dto.PgError(err))
	}
	return dto.FromDbDutyEntry(row), nil
}

func (r *dutyEntryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteDutyEntry(ctx, id); err != nil {
		return fmt.Errorf("delete duty entry: %w", err)
	}
	return nil
}

func (r *dutyEntryRepository) ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyEntry, error) {
	rows, err := r.q(ctx).ListDutyEntriesByDateRange(ctx, dto.ToDbListDutyEntriesByDateRangeParams(from, to))
	if err != nil {
		return nil, fmt.Errorf("list duty entries: %w", err)
	}
	return dto.FromDbDutyEntryList(rows), nil
}

func (r *dutyEntryRepository) ListByMemberAndDateRange(
	ctx context.Context,
	memberID uuid.UUID,
	from, to time.Time,
) ([]*entities.DutyEntry, error) {
	rows, err := r.q(ctx).ListDutyEntriesByMemberAndDateRange(ctx, dto.ToDbListDutyEntriesByMemberAndDateRangeParams(memberID, from, to))
	if err != nil {
		return nil, fmt.Errorf("list duty entries by member: %w", err)
	}
	return dto.FromDbDutyEntryList(rows), nil
}

func (r *dutyEntryRepository) FindDutyByDateAndRole(
	ctx context.Context,
	date time.Time,
	role entities.DutyMemberRole,
) (*entities.DutyEntry, error) {
	row, err := r.q(ctx).GetDutyEntryByDateAndRole(ctx, dto.ToDbGetDutyEntryByDateAndRoleParams(date, role))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get duty entry by date and role: %w", err)
	}
	return dto.FromDbDutyEntry(row), nil
}

func (r *dutyEntryRepository) DeleteDutyByDateAndRole(
	ctx context.Context,
	date time.Time,
	role entities.DutyMemberRole,
) error {
	if err := r.q(ctx).DeleteDutyByDateAndRole(ctx, dto.ToDbDeleteDutyByDateAndRoleParams(date, role)); err != nil {
		return fmt.Errorf("delete duty by date and role: %w", err)
	}
	return nil
}

func (r *dutyEntryRepository) DeleteByMemberKindAndDateRange(
	ctx context.Context,
	memberID uuid.UUID,
	kind entities.DutyEntryKind,
	from, to time.Time,
) error {
	if err := r.q(ctx).DeleteDutyEntriesByMemberKindAndDateRange(
		ctx,
		dto.ToDbDeleteDutyEntriesByMemberKindAndDateRangeParams(memberID, kind, from, to),
	); err != nil {
		return fmt.Errorf("delete duty entries by member kind: %w", err)
	}
	return nil
}

func (r *dutyEntryRepository) DeleteByMemberID(ctx context.Context, memberID uuid.UUID) error {
	if err := r.q(ctx).DeleteDutyEntriesByMemberId(ctx, memberID); err != nil {
		return fmt.Errorf("delete duty entries by member: %w", err)
	}
	return nil
}

type dutyHolidayRepository struct {
	pool *Pool
}

func (p *Pool) DutyHolidayRepository() repositories.DutyHolidayRepository {
	return &dutyHolidayRepository{pool: p}
}

func (r *dutyHolidayRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *dutyHolidayRepository) Upsert(ctx context.Context, holiday entities.ValidatedDutyHoliday) (*entities.DutyHoliday, error) {
	row, err := r.q(ctx).UpsertDutyHoliday(ctx, dto.ToDbUpsertDutyHolidayParams(holiday))
	if err != nil {
		return nil, fmt.Errorf("upsert duty holiday: %w", dto.PgError(err))
	}
	return dto.FromDbDutyHoliday(row), nil
}

func (r *dutyHolidayRepository) Delete(ctx context.Context, date time.Time) error {
	if err := r.q(ctx).DeleteDutyHoliday(ctx, dto.ToDbDutyHolidayDate(date)); err != nil {
		return fmt.Errorf("delete duty holiday: %w", err)
	}
	return nil
}

func (r *dutyHolidayRepository) ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyHoliday, error) {
	rows, err := r.q(ctx).ListDutyHolidaysByDateRange(ctx, dto.ToDbListDutyHolidaysByDateRangeParams(from, to))
	if err != nil {
		return nil, fmt.Errorf("list duty holidays: %w", err)
	}
	return dto.FromDbDutyHolidayList(rows), nil
}

func (r *dutyHolidayRepository) FindByDate(ctx context.Context, date time.Time) (*entities.DutyHoliday, error) {
	row, err := r.q(ctx).GetDutyHolidayByDate(ctx, dto.ToDbDutyHolidayDate(date))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get duty holiday by date: %w", err)
	}
	return dto.FromDbDutyHoliday(row), nil
}

var (
	_ repositories.DutyMemberRepository  = (*dutyMemberRepository)(nil)
	_ repositories.DutyEntryRepository   = (*dutyEntryRepository)(nil)
	_ repositories.DutyHolidayRepository = (*dutyHolidayRepository)(nil)
)

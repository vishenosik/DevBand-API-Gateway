package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type DutyMemberRepository interface {
	Create(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.DutyMember, error)
	FindAll(ctx context.Context) ([]*entities.DutyMember, error)
	Update(ctx context.Context, member entities.ValidatedDutyMember) (*entities.DutyMember, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type DutyEntryRepository interface {
	Upsert(ctx context.Context, entry entities.ValidatedDutyEntry) (*entities.DutyEntry, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyEntry, error)
	ListByMemberAndDateRange(ctx context.Context, memberID uuid.UUID, from, to time.Time) ([]*entities.DutyEntry, error)
	FindDutyByDateAndRole(ctx context.Context, date time.Time, role entities.DutyMemberRole) (*entities.DutyEntry, error)
	DeleteDutyByDateAndRole(ctx context.Context, date time.Time, role entities.DutyMemberRole) error
	DeleteByMemberKindAndDateRange(ctx context.Context, memberID uuid.UUID, kind entities.DutyEntryKind, from, to time.Time) error
	DeleteByMemberID(ctx context.Context, memberID uuid.UUID) error
}

type DutyHolidayRepository interface {
	Upsert(ctx context.Context, holiday entities.ValidatedDutyHoliday) (*entities.DutyHoliday, error)
	Delete(ctx context.Context, date time.Time) error
	ListByDateRange(ctx context.Context, from, to time.Time) ([]*entities.DutyHoliday, error)
	FindByDate(ctx context.Context, date time.Time) (*entities.DutyHoliday, error)
}

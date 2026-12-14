package duty

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type Config struct {
	Timezone *time.Location
	NotifyAt string
}

type useCase struct {
	members   repositories.DutyMemberRepository
	entries   repositories.DutyEntryRepository
	holidays  repositories.DutyHolidayRepository
	tx        repositories.TxManager
	bus       repositories.EventPub
	loc       *time.Location
	notifyAt  string
	scheduler gocron.Scheduler
	now       func() time.Time
}

func New(
	members repositories.DutyMemberRepository,
	entries repositories.DutyEntryRepository,
	holidays repositories.DutyHolidayRepository,
	tx repositories.TxManager,
	bus repositories.EventPub,
	scheduler gocron.Scheduler,
	cfg Config,
) interfaces.DutyUseCase {
	loc := cfg.Timezone
	if loc == nil {
		loc = time.UTC
	}
	notifyAt := cfg.NotifyAt
	if notifyAt == "" {
		notifyAt = "09:00"
	}
	return &useCase{
		members:   members,
		entries:   entries,
		holidays:  holidays,
		tx:        tx,
		bus:       bus,
		loc:       loc,
		notifyAt:  notifyAt,
		scheduler: scheduler,
		now:       time.Now,
	}
}

func (uc *useCase) ListMembers(ctx context.Context) ([]*common.DutyMemberResult, error) {
	items, err := uc.members.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list duty members: %w", err)
	}
	return mapper.DutyMembersFromEntities(items), nil
}

func (uc *useCase) CreateMember(ctx context.Context, cmd *command.CreateDutyMemberCommand) (*common.DutyMemberResult, error) {
	entity := entities.NewDutyMember(entities.DutyMemberVariants{
		DisplayName:      cmd.DisplayName,
		TelegramUsername: stringOrEmpty(cmd.TelegramUsername),
		Role:             cmd.Role,
		Enabled:          cmd.Enabled,
	})
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate duty member: %w", xerrors.ErrValidation)
	}
	created, err := uc.members.Create(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("create duty member: %w", err)
	}
	return mapper.DutyMemberFromEntity(created), nil
}

func (uc *useCase) UpdateMember(ctx context.Context, cmd *command.UpdateDutyMemberCommand) (*common.DutyMemberResult, error) {
	current, err := uc.members.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if err := current.Update(mergeDutyMemberVariants(current, cmd)); err != nil {
		return nil, fmt.Errorf("validate duty member: %w", xerrors.ErrValidation)
	}
	validated, err := entities.NewValidated(current)
	if err != nil {
		return nil, fmt.Errorf("validate duty member: %w", xerrors.ErrValidation)
	}
	updated, err := uc.members.Update(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("update duty member: %w", err)
	}
	return mapper.DutyMemberFromEntity(updated), nil
}

func (uc *useCase) DeleteMember(ctx context.Context, cmd *command.DeleteDutyMemberCommand) (*common.DeleteResult, error) {
	var result *common.DeleteResult
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.members.FindByID(ctx, cmd.ID); err != nil {
			return err
		}
		if err := uc.entries.DeleteByMemberID(ctx, cmd.ID); err != nil {
			return fmt.Errorf("delete duty member entries: %w", err)
		}
		if err := uc.members.Delete(ctx, cmd.ID); err != nil {
			return fmt.Errorf("delete duty member: %w", err)
		}
		result = &common.DeleteResult{Success: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *useCase) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if uc.scheduler == nil {
		return fmt.Errorf("duty scheduler is nil")
	}

	hour, minute, err := notifyAtUTC(uc.loc, uc.notifyAt)
	if err != nil {
		return fmt.Errorf("duty notify time: %w", err)
	}

	if _, err := uc.scheduler.NewJob(
		gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(uint(hour), uint(minute), 0))),
		gocron.NewTask(uc.notify),
		gocron.WithContext(ctx),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	); err != nil {
		return fmt.Errorf("schedule duty reminder: %w", err)
	}

	<-ctx.Done()
	return ctx.Err()
}

func (uc *useCase) notify(ctx context.Context) {
	day, err := uc.day(ctx, civilToday(uc.now(), uc.loc))
	if err != nil {
		slog.ErrorContext(ctx, "duty reminder: load today", logs.Error(err))
		return
	}
	if day.IsWeekend || day.IsHoliday {
		return
	}
	if len(day.Assignments) == 0 {
		return
	}
	assignments := make([]events.DutyReminderAssignment, 0, len(day.Assignments))
	for _, a := range day.Assignments {
		if a == nil || a.Member == nil {
			continue
		}
		username := ""
		if a.Member.TelegramUsername != nil {
			username = *a.Member.TelegramUsername
		}
		assignments = append(assignments, events.DutyReminderAssignment{
			MemberID:         a.Member.ID,
			DisplayName:      a.Member.DisplayName,
			TelegramUsername: username,
			Role:             a.Role,
		})
	}
	if len(assignments) == 0 {
		return
	}
	date, err := parseDate(day.Date)
	if err != nil {
		slog.ErrorContext(ctx, "duty reminder: parse today", logs.Error(err))
		return
	}
	if err := uc.bus.Publish(events.NewDutyReminderRequested(formatDateLabel(date), assignments)); err != nil {
		slog.ErrorContext(ctx, "duty reminder: publish", logs.Error(err))
	}
}

func mergeDutyMemberVariants(current *entities.DutyMember, cmd *command.UpdateDutyMemberCommand) entities.DutyMemberVariants {
	v := entities.DutyMemberVariants{
		DisplayName:      current.DisplayName(),
		TelegramUsername: current.TelegramUsername(),
		Role:             current.Role(),
		Enabled:          current.Enabled(),
	}
	if cmd.DisplayName != nil {
		v.DisplayName = *cmd.DisplayName
	}
	if cmd.TelegramUsername != nil {
		v.TelegramUsername = *cmd.TelegramUsername
	}
	if cmd.Role != nil {
		v.Role = *cmd.Role
	}
	if cmd.Enabled != nil {
		v.Enabled = *cmd.Enabled
	}
	return v
}

func stringOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

var _ interfaces.DutyUseCase = (*useCase)(nil)

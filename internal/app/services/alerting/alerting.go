package alerting

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type service struct {
	services repositories.ServiceRepository
	states   repositories.ServiceStateRepository
	alerts   repositories.AlertStateRepository
	checks   repositories.CheckResultRepository
	bus      repositories.EventPub
	now      func() time.Time
}

func New(
	services repositories.ServiceRepository,
	states repositories.ServiceStateRepository,
	alerts repositories.AlertStateRepository,
	checks repositories.CheckResultRepository,
	bus repositories.EventPub,
) interfaces.AlertingUseCase {
	return &service{
		services: services,
		states:   states,
		alerts:   alerts,
		checks:   checks,
		bus:      bus,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

func (s *service) Run(ctx context.Context, eventSub repositories.EventSub) {
	go func() {
		for event := range eventSub.Listen() {
			s.handleEvent(ctx, event)
		}
	}()
}

func (s *service) handleEvent(ctx context.Context, event events.DomainEvent) {
	switch e := event.(type) {
	case events.ServiceStateUpdated:
		if err := s.evaluate(ctx, e.ServiceID()); err != nil {
			slog.Warn("evaluate alert policy",
				slog.String("service_id", e.ServiceID().String()),
				logs.Error(err),
			)
		}
	default:
		return
	}
}

func (s *service) evaluate(ctx context.Context, serviceID uuid.UUID) error {
	svc, err := s.services.FindByID(ctx, serviceID)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			return nil
		}
		return err
	}

	state, err := s.states.FindByServiceID(ctx, serviceID)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			return nil
		}
		return err
	}

	alertState, err := s.alerts.FindByServiceID(ctx, serviceID)
	if err != nil && !errors.Is(err, xerrors.ErrNotFound) {
		return err
	}

	now := s.now()
	muted := svc.AlertsMutedAt(now)

	switch state.Status {
	case entities.ServiceStatusHealthy, entities.ServiceStatusUnknown:
		if alertState != nil && alertState.Notified() {
			if !muted {
				if err := s.publish(ctx, svc, state, alertState, events.AlertKindRecovery); err != nil {
					return err
				}
			}
		}
		if alertState != nil {
			return s.alerts.Delete(ctx, serviceID)
		}
		return nil
	case entities.ServiceStatusDown, entities.ServiceStatusDegraded:
		if state.ConsecutiveFailures < svc.AlertAfterFailures() {
			return nil
		}
		if alertState != nil && alertState.Notified() {
			return nil
		}
		if muted {
			return nil
		}
		if err := s.publish(ctx, svc, state, alertState, events.AlertKindIncident); err != nil {
			return err
		}
		notifiedAt := now
		return s.alerts.Upsert(ctx, &entities.AlertState{
			ServiceID:      serviceID,
			IncidentStatus: state.Status,
			NotifiedAt:     notifiedAt,
			UpdatedAt:      now,
		})
	default:
		return nil
	}
}

func (s *service) publish(
	ctx context.Context,
	svc *entities.Service,
	state *entities.ServiceState,
	alertState *entities.AlertState,
	kind events.AlertKind,
) error {
	failed, active := s.probeSummary(ctx, svc.ID())
	previous := entities.ServiceStatusHealthy
	status := state.Status
	if kind == events.AlertKindRecovery {
		status = entities.ServiceStatusHealthy
		if alertState != nil && alertState.IncidentStatus != "" {
			previous = alertState.IncidentStatus
		} else {
			previous = entities.ServiceStatusDown
		}
	}

	event := events.NewServiceAlert(
		svc.ID(),
		svc.Name(),
		status,
		previous,
		severityForStatus(status),
		failed,
		active,
		state.ConsecutiveFailures,
		kind,
	)
	if err := s.bus.Publish(event); err != nil {
		return err
	}
	return nil
}

func (s *service) probeSummary(ctx context.Context, serviceID uuid.UUID) (failed []string, active string) {
	results, err := s.checks.FindLatestByServiceID(ctx, serviceID, 50)
	if err != nil || len(results) == 0 {
		return nil, ""
	}
	runID := results[0].CheckRunID
	for _, result := range results {
		if result.CheckRunID != runID {
			continue
		}
		if result.Status == entities.CheckStatusOK {
			if active == "" {
				active = result.URL
			}
			continue
		}
		failed = append(failed, result.URL)
	}
	return failed, active
}

func severityForStatus(status entities.ServiceStatus) string {
	switch status {
	case entities.ServiceStatusDown:
		return "error"
	case entities.ServiceStatusDegraded:
		return "warn"
	default:
		return "info"
	}
}

var _ interfaces.AlertingUseCase = (*service)(nil)

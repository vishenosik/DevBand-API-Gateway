package push

import (
	"context"
	"log/slog"

	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

func (svc *service) Run(ctx context.Context, eventSub repositories.EventSub) {
	go func() {
		for event := range eventSub.Listen() {
			svc.handleEvent(ctx, event)
		}
	}()
}

func (svc *service) handleEvent(ctx context.Context, event events.DomainEvent) {
	switch e := event.(type) {
	case events.ServiceAlert:
		slog.Info("new event received",
			slog.Any("event", e),
		)
		err := svc.notifier.NotifyAlert(ctx, e)
		if err != nil {
			slog.Warn("notify alert",
				slog.String("service_id", e.ServiceID.String()),
				logs.Error(err),
			)
		}
	case events.DutyReminderRequested:
		if err := svc.notifier.NotifyDuty(ctx, e); err != nil {
			slog.Warn("notify duty", logs.Error(err))
		}
	default:
		return
	}
}

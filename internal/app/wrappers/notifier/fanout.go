package notifier

import (
	"context"
	"errors"
	"log/slog"

	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type fanout struct {
	notifiers []repositories.PushNotifier
}

// Fanout delivers each push event to every notifier. Individual failures are
// logged and joined; one path failing does not skip the others.
func Fanout(notifiers ...repositories.PushNotifier) repositories.PushNotifier {
	out := make([]repositories.PushNotifier, 0, len(notifiers))
	for _, n := range notifiers {
		if n != nil {
			out = append(out, n)
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return &fanout{notifiers: out}
}

func (f *fanout) NotifyStatusChanged(ctx context.Context, event repositories.StatusChangedEvent) error {
	return f.each(ctx, "status_changed", func(n repositories.PushNotifier) error {
		return n.NotifyStatusChanged(ctx, event)
	})
}

func (f *fanout) NotifyAlert(ctx context.Context, event events.ServiceAlert) error {
	return f.each(ctx, "alert", func(n repositories.PushNotifier) error {
		return n.NotifyAlert(ctx, event)
	})
}

func (f *fanout) NotifyDuty(ctx context.Context, event events.DutyReminderRequested) error {
	return f.each(ctx, "duty", func(n repositories.PushNotifier) error {
		return n.NotifyDuty(ctx, event)
	})
}

func (f *fanout) each(
	ctx context.Context,
	kind string,
	call func(repositories.PushNotifier) error,
) error {
	if len(f.notifiers) == 0 {
		return nil
	}
	var errs []error
	for _, n := range f.notifiers {
		if err := call(n); err != nil {
			slog.WarnContext(ctx, "push notifier failed",
				slog.String("kind", kind),
				logs.Error(err),
			)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

var _ repositories.PushNotifier = (*fanout)(nil)

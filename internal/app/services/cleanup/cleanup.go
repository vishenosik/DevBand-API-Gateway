package cleanup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const (
	defaultInterval  = time.Hour
	defaultRetention = 168 * time.Hour
)

type worker struct {
	checkRepo repositories.CheckResultRepository
	interval  time.Duration
	retention time.Duration
	scheduler gocron.Scheduler
}

func New(
	checkRepo repositories.CheckResultRepository,
	interval, retention time.Duration,
	scheduler gocron.Scheduler,
) interfaces.Cleanup {
	if interval <= 0 {
		interval = defaultInterval
	}
	if retention <= 0 {
		retention = defaultRetention
	}
	return &worker{
		checkRepo: checkRepo,
		interval:  interval,
		retention: retention,
		scheduler: scheduler,
	}
}

func (w *worker) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.scheduler == nil {
		return errors.New("cleanup scheduler is nil")
	}

	w.clean(ctx)

	if _, err := w.scheduler.NewJob(
		gocron.DurationJob(w.interval),
		gocron.NewTask(w.clean),
		gocron.WithContext(ctx),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	); err != nil {
		return fmt.Errorf("schedule check_results cleanup: %w", err)
	}

	<-ctx.Done()
	return ctx.Err()
}

func (w *worker) clean(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-w.retention)

	deleted, err := w.checkRepo.DeleteStale(ctx, cutoff)
	if err != nil {
		slog.ErrorContext(ctx, "cleanup: delete stale check results", logs.Error(err))
		return
	}

	if deleted > 0 {
		slog.InfoContext(ctx, "cleanup: deleted stale check results",
			slog.Int64("deleted", deleted),
			slog.Duration("retention", w.retention),
		)
	}
}

var _ interfaces.Cleanup = (*worker)(nil)

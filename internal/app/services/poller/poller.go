package poller

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type scheduledService struct {
	jobID    uuid.UUID
	interval time.Duration
	service  *entities.Service
}

type worker struct {
	serviceRepo  repositories.ServiceRepository
	hostRepo     repositories.HostRepository
	endpointRepo repositories.EndpointRepository
	stateRepo    repositories.ServiceStateRepository
	checkRepo    repositories.CheckResultRepository
	prober       repositories.Prober
	//
	eventBus repositories.EventPub

	tick time.Duration

	mu        sync.Mutex
	scheduler gocron.Scheduler
	jobs      map[uuid.UUID]scheduledService
}

func New(
	serviceRepo repositories.ServiceRepository,
	hostRepo repositories.HostRepository,
	endpointRepo repositories.EndpointRepository,
	stateRepo repositories.ServiceStateRepository,
	checkRepo repositories.CheckResultRepository,
	prober repositories.Prober,
	eventBus repositories.EventPub,
	tick time.Duration,
	scheduler gocron.Scheduler,
) interfaces.Poller {
	if tick <= 0 {
		tick = 30 * time.Second
	}
	return &worker{
		serviceRepo:  serviceRepo,
		hostRepo:     hostRepo,
		endpointRepo: endpointRepo,
		stateRepo:    stateRepo,
		checkRepo:    checkRepo,
		prober:       prober,
		eventBus:     eventBus,
		tick:         tick,
		jobs:         make(map[uuid.UUID]scheduledService),
		scheduler:    scheduler,
	}
}

func (w *worker) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.scheduler == nil {
		return errors.New("poller scheduler is nil")
	}

	w.reconcile(ctx)

	if _, err := w.scheduler.NewJob(
		gocron.DurationJob(w.tick),
		gocron.NewTask(w.reconcile),
		gocron.WithContext(ctx),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	); err != nil {
		return fmt.Errorf("schedule catalog reconcile: %w", err)
	}

	<-ctx.Done()
	return ctx.Err()
}

func (w *worker) reconcile(ctx context.Context) {
	services, err := w.serviceRepo.FindAllEnabled(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "poll: list enabled services", logs.Error(err))
		return
	}

	seen := make(map[uuid.UUID]struct{}, len(services))
	for _, service := range services {
		id := service.ID()
		seen[id] = struct{}{}
		w.syncServiceJob(ctx, service)
	}

	w.removeStaleJobs(ctx, seen)
}

func (w *worker) syncServiceJob(ctx context.Context, service *entities.Service) {
	id := service.ID()
	interval := service.PollInterval()

	w.mu.Lock()
	existing, ok := w.jobs[id]
	if ok && existing.interval == interval {
		existing.service = service
		w.jobs[id] = existing
		w.mu.Unlock()
		return
	}
	oldJobID := uuid.Nil
	if ok {
		oldJobID = existing.jobID
		delete(w.jobs, id)
	}
	w.mu.Unlock()

	if oldJobID != uuid.Nil {
		w.removeSchedulerJob(ctx, oldJobID, id)
	}

	job, err := w.scheduleServiceJob(ctx, service)
	if err != nil {
		slog.ErrorContext(ctx, "poll: schedule service job",
			slog.String("service_id", id.String()),
			slog.String("service_name", service.Name()),
			logs.Error(err))
		return
	}

	w.mu.Lock()
	w.jobs[id] = scheduledService{
		jobID:    job.ID(),
		interval: interval,
		service:  service,
	}
	w.mu.Unlock()
}

func (w *worker) removeStaleJobs(ctx context.Context, seen map[uuid.UUID]struct{}) {
	w.mu.Lock()
	stale := make([]scheduledService, 0, len(w.jobs))
	staleIDs := make([]uuid.UUID, 0, len(w.jobs))
	for id, scheduled := range w.jobs {
		if _, ok := seen[id]; ok {
			continue
		}
		stale = append(stale, scheduled)
		staleIDs = append(staleIDs, id)
	}
	for _, id := range staleIDs {
		delete(w.jobs, id)
	}
	w.mu.Unlock()

	for i, scheduled := range stale {
		w.removeSchedulerJob(ctx, scheduled.jobID, staleIDs[i])
	}
}

func (w *worker) removeSchedulerJob(ctx context.Context, jobID, serviceID uuid.UUID) {
	if err := w.scheduler.RemoveJob(jobID); err != nil && !errors.Is(err, gocron.ErrJobNotFound) {
		slog.ErrorContext(ctx, "poll: remove service job",
			slog.String("service_id", serviceID.String()),
			logs.Error(err))
	}
}

func (w *worker) scheduleServiceJob(ctx context.Context, service *entities.Service) (gocron.Job, error) {
	start := jobStartTime(service.ID(), service.PollInterval())
	job, err := w.newServiceJob(ctx, service, start)
	if err == nil || !errors.Is(err, gocron.ErrWithStartDateTimePast) {
		return job, err
	}
	return w.newServiceJob(ctx, service, time.Now().UTC().Add(time.Millisecond))
}

func (w *worker) newServiceJob(ctx context.Context, service *entities.Service, start time.Time) (gocron.Job, error) {
	return w.scheduler.NewJob(
		gocron.DurationJob(service.PollInterval()),
		gocron.NewTask(w.runServiceJob, service.ID()),
		gocron.WithContext(ctx),
		gocron.WithStartAt(gocron.WithStartDateTime(start)),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	)
}

func (w *worker) runServiceJob(ctx context.Context, serviceID uuid.UUID) {
	service := w.serviceByID(serviceID)
	if service == nil {
		return
	}
	if err := w.pollService(ctx, service); err != nil {
		slog.ErrorContext(ctx, "poll service failed",
			slog.String("service_id", service.ID().String()),
			slog.String("service_name", service.Name()),
			logs.Error(err))
	}
}

func (w *worker) serviceByID(id uuid.UUID) *entities.Service {
	w.mu.Lock()
	defer w.mu.Unlock()
	scheduled, ok := w.jobs[id]
	if !ok {
		return nil
	}
	return scheduled.service
}

// startOffset returns a deterministic phase in [0, interval) from the service ID.
func startOffset(id uuid.UUID, interval time.Duration) time.Duration {
	if interval <= 0 {
		return 0
	}
	h := fnv.New64a()
	if _, err := h.Write(id[:]); err != nil {
		return 0
	}
	return time.Duration(h.Sum64() % uint64(interval))
}

func jobStartTime(id uuid.UUID, interval time.Duration) time.Time {
	now := time.Now().UTC()
	start := now.Add(startOffset(id, interval))
	if !start.After(now) {
		start = now.Add(time.Millisecond)
	}
	return start
}

func (w *worker) pollService(ctx context.Context, service *entities.Service) error {
	hosts, err := w.hostRepo.FindByServiceID(ctx, service.ID())
	if err != nil {
		return err
	}
	endpoints, err := w.endpointRepo.FindByServiceID(ctx, service.ID())
	if err != nil {
		return err
	}

	activeHosts := filterEnabledHosts(hosts)
	activeEndpoints := filterEnabledEndpoints(endpoints)
	if len(activeHosts) == 0 || len(activeEndpoints) == 0 {
		return nil
	}

	checkRunID := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	var (
		results      []*entities.CheckResult
		successCount int
		failedProbes []string
		activeProbe  string
		lastSuccess  time.Time
		lastFailure  time.Time
		activeHostID uuid.UUID
		activeEPID   uuid.UUID
	)

	for _, host := range activeHosts {
		for _, endpoint := range activeEndpoints {
			url := buildURL(host.Value(), endpoint.Path())
			probe := w.prober.Probe(ctx, repositories.ProbeRequest{
				URL:                     url,
				Timeout:                 service.PingTimeout(),
				ExpectedHTTPStatusCodes: endpoint.ExpectedHTTPStatusCodes(),
			})

			latency := probe.Latency
			result := &entities.CheckResult{
				ID:             uuid.Must(uuid.NewV7()),
				ServiceID:      service.ID(),
				HostID:         host.ID(),
				EndpointID:     endpoint.ID(),
				CheckRunID:     checkRunID,
				URL:            url,
				Status:         probe.Status,
				HTTPStatusCode: probe.HTTPStatusCode,
				ResponseBody:   probe.ResponseBody,
				Latency:        latency,
				ErrorMessage:   probe.ErrorMessage,
				CheckedAt:      now,
			}
			results = append(results, result)

			if probe.Status == entities.CheckStatusOK {
				successCount++
				lastSuccess = now
				activeHostID = host.ID()
				activeEPID = endpoint.ID()
				activeProbe = url
			} else {
				failedProbes = append(failedProbes, url)
				lastFailure = now
			}
		}
	}

	if err := w.checkRepo.CreateBatch(ctx, results); err != nil {
		return err
	}

	newStatus := entities.AggregateStatus(len(results), successCount)
	previousStatus := entities.ServiceStatusUnknown

	prevState, err := w.stateRepo.FindByServiceID(ctx, service.ID())
	if err == nil {
		previousStatus = prevState.Status
	} else if !errors.Is(err, xerrors.ErrNotFound) {
		return err
	}

	consecutiveFailures := int32(0)
	if prevState != nil {
		consecutiveFailures = prevState.ConsecutiveFailures
	}
	switch newStatus {
	case entities.ServiceStatusHealthy:
		consecutiveFailures = 0
	case entities.ServiceStatusDown, entities.ServiceStatusDegraded:
		consecutiveFailures++
	}

	state := &entities.ServiceState{
		ServiceID:           service.ID(),
		Status:              newStatus,
		LastCheckAt:         now,
		LastSuccessAt:       lastSuccess,
		LastFailureAt:       lastFailure,
		ActiveHostID:        activeHostID,
		ActiveEndpointID:    activeEPID,
		ConsecutiveFailures: consecutiveFailures,
		UpdatedAt:           now,
	}
	if err := w.stateRepo.Upsert(ctx, state); err != nil {
		return err
	}

	if err := w.eventBus.Publish(events.NewServiceStateUpdated(service.ID())); err != nil {
		slog.ErrorContext(ctx, "notify realtime broadcast",
			slog.String("service_id", service.ID().String()),
			logs.Error(err),
		)
	}

	if previousStatus != newStatus {
		if err := w.eventBus.Publish(events.NewServiceStatusChanged(
			service.ID(),
			service.Name(),
			newStatus,
			previousStatus,
			severityForStatus(newStatus),
			failedProbes,
			activeProbe,
		)); err != nil {
			slog.ErrorContext(ctx, "publish status changed",
				slog.String("service_id", service.ID().String()),
				logs.Error(err),
			)
		}
	}

	return nil
}

func filterEnabledHosts(hosts []*entities.Host) []*entities.Host {
	out := make([]*entities.Host, 0, len(hosts))
	for _, h := range hosts {
		if h.Enabled() {
			out = append(out, h)
		}
	}
	return out
}

func filterEnabledEndpoints(endpoints []*entities.Endpoint) []*entities.Endpoint {
	out := make([]*entities.Endpoint, 0, len(endpoints))
	for _, e := range endpoints {
		if e.Enabled() {
			out = append(out, e)
		}
	}
	return out
}

func buildURL(hostValue, path string) string {
	value := strings.TrimSpace(hostValue)
	path = strings.TrimSpace(path)
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return strings.TrimSuffix(value, "/") + path
	}
	return value + path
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

var _ interfaces.Poller = (*worker)(nil)

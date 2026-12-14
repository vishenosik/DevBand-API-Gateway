package monitoring

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/mapper"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	minAvailabilityWindow       = time.Minute
	maxAvailabilityWindow       = 7 * 24 * time.Hour
	bucketSec1Min         int32 = 60
	bucketSec5Min         int32 = 300
	bucketSec15Min        int32 = 900
	bucketSec1Hour        int32 = 3600
)

type useCase struct {
	stateRepo repositories.ServiceStateRepository
	checkRepo repositories.CheckResultRepository
}

func NewUseCase(stateRepo repositories.ServiceStateRepository, checkRepo repositories.CheckResultRepository) interfaces.MonitoringQueryUseCase {
	return &useCase{stateRepo: stateRepo, checkRepo: checkRepo}
}

func (uc *useCase) GetServiceState(ctx context.Context, q *query.GetServiceStateQuery) (*common.ServiceStateResult, error) {
	state, err := uc.stateRepo.FindByServiceID(ctx, q.ServiceID)
	if err != nil {
		return nil, err
	}
	return mapper.ServiceStateFromEntity(state), nil
}

func (uc *useCase) GetLatestCheckResults(ctx context.Context, q *query.GetLatestCheckResultsQuery) ([]*common.CheckResultItem, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	items, err := uc.checkRepo.FindLatestByServiceID(ctx, q.ServiceID, limit)
	if err != nil {
		return nil, fmt.Errorf("get check results: %w", err)
	}
	out := make([]*common.CheckResultItem, len(items))
	for i, item := range items {
		out[i] = mapper.CheckResultFromEntity(item)
	}
	return out, nil
}

func (uc *useCase) GetServicesAvailability(ctx context.Context, q *query.GetServicesAvailabilityQuery) ([]*common.ServiceAvailabilityResult, error) {
	if len(q.ServiceIDs) == 0 {
		return []*common.ServiceAvailabilityResult{}, nil
	}
	if !q.To.After(q.From) {
		return nil, xerrors.AvailabilityToMustBeAfterFromError()
	}
	window := q.To.Sub(q.From)
	if window < minAvailabilityWindow {
		return nil, xerrors.AvailabilityWindowTooShortError()
	}
	if window > maxAvailabilityWindow {
		return nil, xerrors.AvailabilityWindowTooLongError()
	}

	bucketSec := bucketSecForDuration(window)
	rows, err := uc.checkRepo.FindAvailabilityBuckets(ctx, q.ServiceIDs, q.From, q.To, bucketSec)
	if err != nil {
		return nil, fmt.Errorf("get availability buckets: %w", err)
	}
	return fillAvailability(q.ServiceIDs, q.From, q.To, bucketSec, rows), nil
}

func bucketSecForDuration(d time.Duration) int32 {
	switch {
	case d <= 2*time.Hour:
		return bucketSec1Min
	case d <= 12*time.Hour:
		return bucketSec5Min
	case d <= 48*time.Hour:
		return bucketSec15Min
	default:
		return bucketSec1Hour
	}
}

func alignBucketStart(t time.Time, bucketSec int32) time.Time {
	sec := t.UTC().Unix()
	aligned := sec / int64(bucketSec) * int64(bucketSec)
	return time.Unix(aligned, 0).UTC()
}

func bucketStatus(row repositories.AvailabilityBucketRow) entities.ServiceStatus {
	switch {
	case row.RunDown > 0:
		return entities.ServiceStatusDown
	case row.RunDegraded > 0:
		return entities.ServiceStatusDegraded
	case row.RunHealthy > 0:
		return entities.ServiceStatusHealthy
	default:
		return entities.ServiceStatusUnknown
	}
}

type availabilityKey struct {
	serviceID uuid.UUID
	startUnix int64
}

func fillAvailability(
	serviceIDs []uuid.UUID,
	from, to time.Time,
	bucketSec int32,
	rows []repositories.AvailabilityBucketRow,
) []*common.ServiceAvailabilityResult {
	byKey := make(map[availabilityKey]repositories.AvailabilityBucketRow, len(rows))
	for _, row := range rows {
		key := availabilityKey{serviceID: row.ServiceID, startUnix: row.BucketStart.UTC().Unix()}
		byKey[key] = row
	}

	bucketDur := time.Duration(bucketSec) * time.Second
	seriesStart := alignBucketStart(from, bucketSec)
	est := int((to.Unix() - seriesStart.Unix()) / int64(bucketSec))
	if est < 0 {
		est = 0
	}

	out := make([]*common.ServiceAvailabilityResult, 0, len(serviceIDs))
	for _, serviceID := range serviceIDs {
		buckets := make([]*common.AvailabilityBucketResult, 0, est)
		var healthySum, runSum int32
		for start := seriesStart; start.Before(to); start = start.Add(bucketDur) {
			bucket := &common.AvailabilityBucketResult{
				StartedAt: start,
				EndedAt:   start.Add(bucketDur),
				Status:    entities.ServiceStatusUnknown,
			}
			row, ok := byKey[availabilityKey{serviceID: serviceID, startUnix: start.Unix()}]
			if ok {
				bucket.Status = bucketStatus(row)
				bucket.RunCount = row.RunTotal
				bucket.HealthyCount = row.RunHealthy
				bucket.LatencyMsAvg = row.LatencyAvgMs
				bucket.LatencyMsMax = row.LatencyMaxMs
				if row.RunTotal > 0 {
					healthySum += row.RunHealthy
					runSum += row.RunTotal
				}
			}
			buckets = append(buckets, bucket)
		}

		uptime := 0.0
		if runSum > 0 {
			uptime = 100 * float64(healthySum) / float64(runSum)
		}
		out = append(out, &common.ServiceAvailabilityResult{
			ServiceID:     serviceID,
			From:          from,
			To:            to,
			BucketSec:     bucketSec,
			UptimePercent: uptime,
			Buckets:       buckets,
		})
	}
	return out
}

var _ interfaces.MonitoringQueryUseCase = (*useCase)(nil)

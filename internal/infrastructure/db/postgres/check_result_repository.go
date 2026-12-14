package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type checkResultRepository struct {
	queries *db.Queries
}

func NewCheckResultRepository(queries *db.Queries) repositories.CheckResultRepository {
	return &checkResultRepository{queries: queries}
}

func (r *checkResultRepository) CreateBatch(ctx context.Context, results []*entities.CheckResult) error {
	for _, result := range results {
		latencyMs := int32(result.Latency.Milliseconds())
		slog.Info("latency ms", "latencyMs", latencyMs)

		if _, err := r.queries.CreateCheckResult(ctx, db.CreateCheckResultParams{
			ID:             result.ID,
			ServiceID:      result.ServiceID,
			HostID:         result.HostID,
			EndpointID:     result.EndpointID,
			CheckRunID:     result.CheckRunID,
			Url:            result.URL,
			Status:         db.CheckStatus(result.Status),
			HttpStatusCode: int4FromInt32Ptr(result.HTTPStatusCode),
			ResponseBody:   textFromStringPtr(result.ResponseBody),
			LatencyMs:      int4FromInt32(latencyMs),
			ErrorMessage:   textFromStringPtr(result.ErrorMessage),
			CheckedAt:      timestamptzFromTime(result.CheckedAt),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *checkResultRepository) FindLatestByServiceID(ctx context.Context, serviceID uuid.UUID, limit int32) ([]*entities.CheckResult, error) {
	rows, err := r.queries.GetLatestCheckResultsByServiceId(ctx, db.GetLatestCheckResultsByServiceIdParams{
		ServiceID: serviceID,
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]*entities.CheckResult, len(rows))
	for i, row := range rows {
		out[i] = fromDBCheckResult(row)
	}
	return out, nil
}

func (r *checkResultRepository) FindAvailabilityBuckets(ctx context.Context, serviceIDs []uuid.UUID, from, to time.Time, bucketSec int32) ([]repositories.AvailabilityBucketRow, error) {
	if len(serviceIDs) == 0 {
		return []repositories.AvailabilityBucketRow{}, nil
	}
	rows, err := r.queries.GetAvailabilityBuckets(ctx, db.GetAvailabilityBucketsParams{
		BucketSec:  float64(bucketSec),
		ServiceIds: serviceIDs,
		FromTime:   timestamptzFromTime(from),
		ToTime:     timestamptzFromTime(to),
	})
	if err != nil {
		return nil, fmt.Errorf("find availability buckets: %w", err)
	}
	out := make([]repositories.AvailabilityBucketRow, len(rows))
	for i, row := range rows {
		out[i] = repositories.AvailabilityBucketRow{
			ServiceID:    row.ServiceID,
			BucketStart:  timeFromTimestamptz(row.BucketStart),
			RunTotal:     row.RunTotal,
			RunHealthy:   row.RunHealthy,
			RunDegraded:  row.RunDegraded,
			RunDown:      row.RunDown,
			LatencyAvgMs: int32PtrFromInt4(row.LatencyAvg),
			LatencyMaxMs: int32PtrFromInt4(row.LatencyMax),
		}
	}
	return out, nil
}

func (r *checkResultRepository) DeleteStale(ctx context.Context, olderThan time.Time) (int64, error) {
	n, err := r.queries.DeleteStaleCheckResults(ctx, timestamptzFromTime(olderThan))
	if err != nil {
		return 0, fmt.Errorf("delete stale check results: %w", err)
	}
	return n, nil
}

func fromDBCheckResult(row db.CheckResult) *entities.CheckResult {
	return &entities.CheckResult{
		ID:             row.ID,
		ServiceID:      row.ServiceID,
		HostID:         row.HostID,
		EndpointID:     row.EndpointID,
		CheckRunID:     row.CheckRunID,
		URL:            row.Url,
		Status:         entities.CheckStatus(row.Status),
		HTTPStatusCode: int32PtrFromInt4(row.HttpStatusCode),
		ResponseBody:   stringPtrFromText(row.ResponseBody),
		Latency:        time.Duration(row.LatencyMs.Int32) * time.Millisecond,
		ErrorMessage:   stringPtrFromText(row.ErrorMessage),
		CheckedAt:      timeFromTimestamptz(row.CheckedAt),
	}
}

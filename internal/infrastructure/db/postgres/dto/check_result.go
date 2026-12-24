package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbCreateCheckResultParams(result *entities.CheckResult) db.CreateCheckResultParams {
	return db.CreateCheckResultParams{
		ID:             result.ID,
		ServiceID:      result.ServiceID,
		HostID:         result.HostID,
		EndpointID:     result.EndpointID,
		CheckRunID:     result.CheckRunID,
		Url:            result.URL,
		Status:         db.CheckStatus(result.Status),
		HttpStatusCode: int4FromInt32Ptr(result.HTTPStatusCode),
		ResponseBody:   textFromStringPtr(result.ResponseBody),
		LatencyMs:      int4FromInt32(int32(result.Latency.Milliseconds())),
		ErrorMessage:   textFromStringPtr(result.ErrorMessage),
		CheckedAt:      timestamptzFromTime(result.CheckedAt),
	}
}

func ToDbGetLatestCheckResultsByServiceIdParams(serviceID uuid.UUID, limit int32) db.GetLatestCheckResultsByServiceIdParams {
	return db.GetLatestCheckResultsByServiceIdParams{
		ServiceID: serviceID,
		Limit:     limit,
	}
}

func ToDbGetAvailabilityBucketsParams(serviceIDs []uuid.UUID, from, to time.Time, bucketSec int32) db.GetAvailabilityBucketsParams {
	return db.GetAvailabilityBucketsParams{
		BucketSec:  float64(bucketSec),
		ServiceIds: serviceIDs,
		FromTime:   timestamptzFromTime(from),
		ToTime:     timestamptzFromTime(to),
	}
}

func ToDbDeleteStaleCheckResultsParams(olderThan time.Time) pgtype.Timestamptz {
	return timestamptzFromTime(olderThan)
}

func FromDbCheckResult(row db.CheckResult) *entities.CheckResult {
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

func FromDbCheckResultList(rows []db.CheckResult) []*entities.CheckResult {
	out := make([]*entities.CheckResult, len(rows))
	for i, row := range rows {
		out[i] = FromDbCheckResult(row)
	}
	return out
}

func FromDbAvailabilityBucket(row db.GetAvailabilityBucketsRow) repositories.AvailabilityBucketRow {
	return repositories.AvailabilityBucketRow{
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

func FromDbAvailabilityBucketList(rows []db.GetAvailabilityBucketsRow) []repositories.AvailabilityBucketRow {
	out := make([]repositories.AvailabilityBucketRow, len(rows))
	for i, row := range rows {
		out[i] = FromDbAvailabilityBucket(row)
	}
	return out
}

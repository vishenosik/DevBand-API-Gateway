package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type ServiceStateRepository interface {
	Upsert(ctx context.Context, state *entities.ServiceState) error
	FindByServiceID(ctx context.Context, serviceID uuid.UUID) (*entities.ServiceState, error)
}

type AvailabilityBucketRow struct {
	ServiceID    uuid.UUID
	BucketStart  time.Time
	RunTotal     int32
	RunHealthy   int32
	RunDegraded  int32
	RunDown      int32
	LatencyAvgMs *int32
	LatencyMaxMs *int32
}

type CheckResultRepository interface {
	CreateBatch(ctx context.Context, results []*entities.CheckResult) error
	FindLatestByServiceID(ctx context.Context, serviceID uuid.UUID, limit int32) ([]*entities.CheckResult, error)
	FindAvailabilityBuckets(ctx context.Context, serviceIDs []uuid.UUID, from, to time.Time, bucketSec int32) ([]AvailabilityBucketRow, error)
	DeleteStale(ctx context.Context, olderThan time.Time) (int64, error)
}

type StatusChangedEvent struct {
	EventID        uuid.UUID
	ServiceID      uuid.UUID
	ServiceName    string
	Status         entities.ServiceStatus
	PreviousStatus entities.ServiceStatus
	Severity       string
	FailedProbes   []string
	ActiveProbe    string
	CheckedAt      time.Time
}

type ProbeRequest struct {
	URL                     string
	Timeout                 time.Duration
	ExpectedHTTPStatusCodes []int32
}

type ProbeResponse struct {
	Status         entities.CheckStatus
	HTTPStatusCode *int32
	ResponseBody   *string
	Latency        time.Duration
	ErrorMessage   *string
}

type Prober interface {
	Probe(ctx context.Context, req ProbeRequest) ProbeResponse
}

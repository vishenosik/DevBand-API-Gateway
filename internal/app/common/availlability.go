package common

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type AvailabilityBucketResult struct {
	StartedAt    time.Time
	EndedAt      time.Time
	Status       entities.ServiceStatus
	RunCount     int32
	HealthyCount int32
	LatencyMsAvg *int32
	LatencyMsMax *int32
}

type ServiceAvailabilityResult struct {
	ServiceID     uuid.UUID
	From          time.Time
	To            time.Time
	BucketSec     int32
	UptimePercent float64
	Buckets       []*AvailabilityBucketResult
}

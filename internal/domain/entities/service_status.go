package entities

import (
	"time"

	"github.com/google/uuid"
)

type ServiceStatus string

const (
	ServiceStatusHealthy  ServiceStatus = "healthy"
	ServiceStatusDegraded ServiceStatus = "degraded"
	ServiceStatusDown     ServiceStatus = "down"
	ServiceStatusUnknown  ServiceStatus = "unknown"
)

type CheckStatus string

const (
	CheckStatusOK      CheckStatus = "ok"
	CheckStatusTimeout CheckStatus = "timeout"
	CheckStatusError   CheckStatus = "error"
)

type ServiceState struct {
	ServiceID           uuid.UUID
	Status              ServiceStatus
	LastCheckAt         time.Time
	LastSuccessAt       time.Time
	LastFailureAt       time.Time
	ActiveHostID        uuid.UUID
	ActiveEndpointID    uuid.UUID
	ConsecutiveFailures int32
	UpdatedAt           time.Time
}

type CheckResult struct {
	ID             uuid.UUID
	ServiceID      uuid.UUID
	HostID         uuid.UUID
	EndpointID     uuid.UUID
	CheckRunID     uuid.UUID
	URL            string
	Status         CheckStatus
	HTTPStatusCode *int32
	ResponseBody   *string
	Latency        time.Duration
	ErrorMessage   *string
	CheckedAt      time.Time
}

// AggregateStatus computes service status from individual probe results.
func AggregateStatus(total, successful int) ServiceStatus {
	switch {
	case total == 0:
		return ServiceStatusUnknown
	case successful == total:
		return ServiceStatusHealthy
	case successful == 0:
		return ServiceStatusDown
	default:
		return ServiceStatusDegraded
	}
}

package common

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type ServiceStateResult struct {
	ServiceID           uuid.UUID
	Status              entities.ServiceStatus
	LastCheckAt         time.Time
	LastSuccessAt       time.Time
	LastFailureAt       time.Time
	ActiveHostID        uuid.UUID
	ActiveEndpointID    uuid.UUID
	ConsecutiveFailures int32
	UpdatedAt           time.Time
}

type CheckResultItem struct {
	ID             uuid.UUID
	ServiceID      uuid.UUID
	HostID         uuid.UUID
	EndpointID     uuid.UUID
	CheckRunID     uuid.UUID
	URL            string
	Status         entities.CheckStatus
	HTTPStatusCode *int32
	LatencyMs      *int32
	ErrorMessage   *string
	CheckedAt      time.Time
}

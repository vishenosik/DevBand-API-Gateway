package common

import (
	"time"

	"github.com/google/uuid"
)

type ServiceResult struct {
	ID                 uuid.UUID
	Name               string
	Description        string
	Enabled            bool
	PingTimeoutMs      int32
	PollIntervalSec    int32
	GroupID            *uuid.UUID
	AlertsMuted        bool
	AlertsMutedUntil   *time.Time
	AlertAfterFailures int32
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type HostResult struct {
	ID        uuid.UUID
	ServiceID uuid.UUID
	Value     string
	SortOrder int32
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type EndpointResult struct {
	ID                      uuid.UUID
	ServiceID               uuid.UUID
	Name                    string
	Path                    string
	Enabled                 bool
	ExpectedHTTPStatusCodes []int32
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

package command

import (
	"time"

	"github.com/google/uuid"
)

type ServiceHostInput struct {
	ID        *uuid.UUID
	Value     string
	SortOrder int32
	Enabled   bool
}

type ServiceEndpointInput struct {
	ID                      *uuid.UUID
	Name                    string
	Path                    string
	Enabled                 bool
	ExpectedHTTPStatusCodes []int32
}

type CreateServiceCommand struct {
	Name               string
	Description        string
	Enabled            bool
	PingTimeoutMs      int32
	PollIntervalSec    int32
	GroupID            *uuid.UUID
	AlertsMuted        bool
	AlertsMutedUntil   *time.Time
	AlertAfterFailures int32
	Hosts              []ServiceHostInput
	Endpoints          []ServiceEndpointInput
}

type UpdateServiceCommand struct {
	ID                 uuid.UUID
	Name               *string
	Description        *string
	Enabled            *bool
	PingTimeoutMs      *int32
	PollIntervalSec    *int32
	GroupID            OptionalGroupID
	AlertsMuted        *bool
	AlertsMutedUntil   OptionalTime
	AlertAfterFailures *int32
	Hosts              []ServiceHostInput
	Endpoints          []ServiceEndpointInput
}

type OptionalTime struct {
	Set   bool
	Value *time.Time
}

type DeleteServiceCommand struct {
	ID uuid.UUID
}

type CreateHostCommand struct {
	ServiceID uuid.UUID
	Value     string
	SortOrder int32
	Enabled   bool
}

type UpdateHostCommand struct {
	ID        uuid.UUID
	Value     string
	SortOrder int32
	Enabled   bool
}

type DeleteHostCommand struct {
	ID uuid.UUID
}

type CreateEndpointCommand struct {
	ServiceID               uuid.UUID
	Name                    string
	Path                    string
	Enabled                 bool
	ExpectedHTTPStatusCodes []int32
}

type UpdateEndpointCommand struct {
	ID                      uuid.UUID
	Name                    string
	Path                    string
	Enabled                 bool
	ExpectedHTTPStatusCodes []int32
}

type DeleteEndpointCommand struct {
	ID uuid.UUID
}

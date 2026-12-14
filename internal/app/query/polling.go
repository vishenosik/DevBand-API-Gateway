package query

import "github.com/google/uuid"

type GetServiceStateQuery struct {
	ServiceID uuid.UUID
}

type GetLatestCheckResultsQuery struct {
	ServiceID uuid.UUID
	Limit     int32
}

package query

import (
	"time"

	"github.com/google/uuid"
)

type GetServicesAvailabilityQuery struct {
	ServiceIDs []uuid.UUID
	From       time.Time
	To         time.Time
}

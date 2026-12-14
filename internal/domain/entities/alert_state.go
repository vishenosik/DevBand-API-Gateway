package entities

import (
	"time"

	"github.com/google/uuid"
)

type AlertState struct {
	ServiceID      uuid.UUID
	IncidentStatus ServiceStatus
	NotifiedAt     time.Time
	UpdatedAt      time.Time
}

func (s AlertState) Notified() bool {
	return !s.NotifiedAt.IsZero()
}

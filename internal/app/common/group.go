package common

import (
	"time"

	"github.com/google/uuid"
)

type GroupResult struct {
	ID          uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

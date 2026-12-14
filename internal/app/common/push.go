package common

import (
	"time"

	"github.com/google/uuid"
)

type PushSubscriptionResult struct {
	ID        uuid.UUID
	Endpoint  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type VAPIDPublicKeyResult struct {
	PublicKey string
}

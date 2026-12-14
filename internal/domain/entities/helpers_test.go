package entities

import (
	"time"

	"github.com/google/uuid"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func validServiceVariants() ServiceVariants {
	return ServiceVariants{
		Name:         "api-gateway",
		Description:  "public API",
		Enabled:      true,
		PingTimeout:  time.Second,
		PollInterval: time.Minute,
	}
}

func validHostVariants() HostVariants {
	return HostVariants{
		ServiceID: uuid.Must(uuid.NewV7()),
		Value:     "10.0.0.1",
		SortOrder: 1,
		Enabled:   true,
	}
}

func validEndpointVariants() EndpointVariants {
	return EndpointVariants{
		ServiceID: uuid.Must(uuid.NewV7()),
		Name:      "health",
		Path:      "/health",
		Enabled:   true,
	}
}

func validPushSubscriptionVariants() PushSubscriptionVariants {
	return PushSubscriptionVariants{
		Endpoint:  "https://push.example/sub",
		P256dh:    "p256dh-key",
		Auth:      "auth-secret",
		UserAgent: "Mozilla/5.0",
	}
}

type identityCase struct {
	name    string
	base    Base
	wantErr error
}

func identityCases() []identityCase {
	now := time.Now().UTC()
	id := uuid.Must(uuid.NewV7())
	return []identityCase{
		{
			name: "valid",
			base: Base{ID: id, CreatedAt: now, UpdatedAt: now},
		},
		{
			name:    "nil id",
			base:    Base{CreatedAt: now, UpdatedAt: now},
			wantErr: xerrors.ErrValidation,
		},
		{
			name:    "zero created at",
			base:    Base{ID: id, UpdatedAt: now},
			wantErr: xerrors.ErrValidation,
		},
		{
			name:    "zero updated at",
			base:    Base{ID: id, CreatedAt: now},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "created after updated",
			base: Base{
				ID:        id,
				CreatedAt: now.Add(time.Second),
				UpdatedAt: now,
			},
			wantErr: xerrors.ErrValidation,
		},
	}
}

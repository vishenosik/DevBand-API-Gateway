package dto

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func TestPushSubscriptionNotifyIDRoundTrip(t *testing.T) {
	t.Parallel()

	notifyID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	sub := entities.NewPushSubscription(
		entities.PushSubscriptionVariants{
			Endpoint:             "https://push.example/sub",
			P256dh:               "p256dh",
			Auth:                 "auth",
			UserAgent:            "test-agent",
			NotifySubscriptionID: notifyID,
		},
		entities.CreatedPushSubscription(entities.Base{
			ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			CreatedAt: now,
			UpdatedAt: now,
		}),
	)

	validated, err := entities.NewValidated(sub)
	require.NoError(t, err)

	params := ToDbUpsertPushSubscriptionParams(validated)
	require.Equal(t, notifyID, uuidFromPgUUID(params.NotifySubscriptionID))

	setParams := ToDbSetPushNotifySubscriptionIDParams(sub.Endpoint(), notifyID)
	require.Equal(t, sub.Endpoint(), setParams.Endpoint)
	require.Equal(t, notifyID, uuidFromPgUUID(setParams.NotifySubscriptionID))

	mapped := FromDbPushSubscription(db.PushSubscription{
		ID:                   sub.ID(),
		Endpoint:             sub.Endpoint(),
		P256dh:               sub.P256dh(),
		Auth:                 sub.Auth(),
		UserAgent:            textFromString(sub.UserAgent()),
		NotifySubscriptionID: params.NotifySubscriptionID,
		CreatedAt:            params.CreatedAt,
		UpdatedAt:            params.UpdatedAt,
	})
	require.Equal(t, notifyID, mapped.NotifySubscriptionID())
}

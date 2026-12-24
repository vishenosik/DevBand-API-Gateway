package dto

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbUpsertPushSubscriptionParams(sub entities.ValidatedPushSubscription) db.UpsertPushSubscriptionParams {
	s := sub.Value
	return db.UpsertPushSubscriptionParams{
		ID:                   s.ID(),
		Endpoint:             s.Endpoint(),
		P256dh:               s.P256dh(),
		Auth:                 s.Auth(),
		UserAgent:            textFromString(s.UserAgent()),
		NotifySubscriptionID: pgUUIDFromUUID(s.NotifySubscriptionID()),
		CreatedAt:            timestamptzFromTime(s.CreatedAt()),
		UpdatedAt:            timestamptzFromTime(s.UpdatedAt()),
	}
}

func ToDbSetPushNotifySubscriptionIDParams(
	endpoint string,
	notifySubscriptionID uuid.UUID,
) db.SetPushNotifySubscriptionIDParams {
	return db.SetPushNotifySubscriptionIDParams{
		Endpoint:             endpoint,
		NotifySubscriptionID: pgUUIDFromUUID(notifySubscriptionID),
	}
}

func FromDbPushSubscription(row db.PushSubscription) *entities.PushSubscription {
	return entities.NewPushSubscription(
		entities.PushSubscriptionVariants{
			Endpoint:             row.Endpoint,
			P256dh:               row.P256dh,
			Auth:                 row.Auth,
			UserAgent:            stringFromText(row.UserAgent),
			NotifySubscriptionID: uuidFromPgUUID(row.NotifySubscriptionID),
		},
		entities.CreatedPushSubscription(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbPushSubscriptionList(rows []db.PushSubscription) []*entities.PushSubscription {
	out := make([]*entities.PushSubscription, len(rows))
	for i, row := range rows {
		out[i] = FromDbPushSubscription(row)
	}
	return out
}

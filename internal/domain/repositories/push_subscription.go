package repositories

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
)

type PushSubscriptionRepository interface {
	Upsert(ctx context.Context, sub entities.ValidatedPushSubscription) (*entities.PushSubscription, error)
	DeleteByEndpoint(ctx context.Context, endpoint string) error
	List(ctx context.Context) ([]*entities.PushSubscription, error)
}

// PushNotifier delivers browser push notifications for status-change events.
type PushNotifier interface {
	NotifyStatusChanged(ctx context.Context, event StatusChangedEvent) error
	NotifyAlert(ctx context.Context, event events.ServiceAlert) error
	NotifyDuty(ctx context.Context, event events.DutyReminderRequested) error
}

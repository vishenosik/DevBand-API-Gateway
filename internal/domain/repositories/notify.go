package repositories

import "context"

// NotifySubscribeInput is a browser Web Push subscription to register with notify.
type NotifySubscribeInput struct {
	Endpoint  string
	P256dh    string
	Auth      string
	UserAgent string
}

// NotifyPushMessage is the browser-visible payload published to notify.
type NotifyPushMessage struct {
	Title string
	Body  string
	Data  map[string]string
}

// NotifyClient is the notify-service SDK used as a replacement path for web push.
// When Enabled is false, Subscribe/Unsubscribe/Send are no-ops.
type NotifyClient interface {
	Enabled() bool
	VAPIDPublicKey() string
	Subscribe(ctx context.Context, in NotifySubscribeInput) (string, error)
	Unsubscribe(ctx context.Context, subscriptionID string) error
	Send(ctx context.Context, subscriptionID string, msg NotifyPushMessage) error
	Close() error
}

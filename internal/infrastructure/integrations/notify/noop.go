package notify

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type noopClient struct{}

func Noop() repositories.NotifyClient {
	return noopClient{}
}

func (noopClient) Enabled() bool { return false }

func (noopClient) VAPIDPublicKey() string { return "" }

func (noopClient) Subscribe(context.Context, repositories.NotifySubscribeInput) (string, error) {
	return "", nil
}

func (noopClient) Unsubscribe(context.Context, string) error { return nil }

func (noopClient) Send(context.Context, string, repositories.NotifyPushMessage) error {
	return nil
}

func (noopClient) Close() error { return nil }

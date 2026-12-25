package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	notifyclient "github.com/vishenosik/notify/client"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const vapidFetchTimeout = 5 * time.Second

type closer interface {
	Close() error
}

type Client struct {
	grpc   closer
	web    *notifyclient.WebPushClient
	broker *notifyclient.BrokerClient
	vapid  string
}

func New(ctx context.Context, cfg config.NotifyConfig, logger *slog.Logger) (*Client, error) {
	if !cfg.Enabled() {
		return nil, fmt.Errorf("notify config is incomplete")
	}

	grpc, err := notifyclient.NewGrpcClient(&notifyclient.HttpConnectionConfig{
		Addr:     cfg.GRPCAddr,
		Insecure: cfg.GRPCInsecure,
		ApiKey:   cfg.APIKey,
	})
	if err != nil {
		return nil, fmt.Errorf("dial notify grpc: %w", err)
	}

	web := grpc.WebPushClient()

	brokerCfg := &notifyclient.BrokerConnectionConfig{
		DSN:    cfg.AMQPURL,
		ApiKey: cfg.APIKey,
	}
	var broker *notifyclient.BrokerClient
	if logger != nil {
		broker, err = notifyclient.NewBrokerClient(ctx, brokerCfg, notifyclient.WithBrokerLogger(logger))
	} else {
		broker, err = notifyclient.NewBrokerClient(ctx, brokerCfg)
	}
	if err != nil {
		if closeErr := grpc.Close(); closeErr != nil {
			return nil, fmt.Errorf("connect notify broker: %w (close grpc: %w)", err, closeErr)
		}
		return nil, fmt.Errorf("connect notify broker: %w", err)
	}

	client := &Client{
		grpc:   grpc,
		web:    web,
		broker: broker,
	}
	client.vapid = fetchVAPIDPublicKey(ctx, web)
	return client, nil
}

func fetchVAPIDPublicKey(ctx context.Context, web *notifyclient.WebPushClient) string {
	if web == nil {
		return ""
	}
	vapidCtx, cancel := context.WithTimeout(ctx, vapidFetchTimeout)
	defer cancel()

	key, err := web.GetVAPIDPublicKey(vapidCtx)
	if err != nil {
		slog.Warn("notify vapid public key fetch failed", logs.Error(err))
		return ""
	}
	return strings.TrimSpace(key)
}

func (c *Client) Enabled() bool { return c != nil && c.web != nil && c.broker != nil }

func (c *Client) VAPIDPublicKey() string {
	if c == nil {
		return ""
	}
	return c.vapid
}

func (c *Client) Subscribe(ctx context.Context, in repositories.NotifySubscribeInput) (string, error) {
	id, err := c.web.Subscribe(ctx, notifyclient.SubscribeInput{
		Endpoint:  in.Endpoint,
		P256dh:    in.P256dh,
		Auth:      in.Auth,
		UserAgent: in.UserAgent,
	})
	if err != nil {
		return "", fmt.Errorf("notify subscribe: %w", err)
	}
	return id, nil
}

func (c *Client) Unsubscribe(ctx context.Context, subscriptionID string) error {
	if err := c.web.Unsubscribe(ctx, subscriptionID); err != nil {
		return fmt.Errorf("notify unsubscribe: %w", err)
	}
	return nil
}

func (c *Client) Send(ctx context.Context, subscriptionID string, msg repositories.NotifyPushMessage) error {
	if err := c.broker.Send(ctx, subscriptionID, notifyclient.PushMessage{
		Title: msg.Title,
		Body:  msg.Body,
		Data:  msg.Data,
	}); err != nil {
		return fmt.Errorf("notify send: %w", err)
	}
	return nil
}

func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	var errs []error
	if c.broker != nil {
		if err := c.broker.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if c.grpc != nil {
		if err := c.grpc.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

var _ repositories.NotifyClient = (*Client)(nil)

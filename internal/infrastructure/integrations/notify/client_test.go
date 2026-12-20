package notify

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/config"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

func TestNewRejectsIncompleteConfig(t *testing.T) {
	t.Parallel()

	_, err := New(context.Background(), config.NotifyConfig{
		GRPCAddr: "notify:9090",
		APIKey:   "ntf_key",
	}, nil)
	require.ErrorContains(t, err, "notify config is incomplete")
}

func TestNoopClient(t *testing.T) {
	t.Parallel()

	client := Noop()
	require.False(t, client.Enabled())
	require.Empty(t, client.VAPIDPublicKey())
	require.NoError(t, client.Close())

	id, err := client.Subscribe(context.Background(), repositories.NotifySubscribeInput{
		Endpoint: "https://push.example/sub",
	})
	require.NoError(t, err)
	require.Empty(t, id)
	require.NoError(t, client.Unsubscribe(context.Background(), "id"))
	require.NoError(t, client.Send(context.Background(), "id", repositories.NotifyPushMessage{Title: "t"}))
}

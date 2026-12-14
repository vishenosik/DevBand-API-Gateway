package realtime

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/pkg/eventbus"
)

func TestHubBroadcastsSingleServiceOnStateUpdated(t *testing.T) {
	snapshotCalls := 0
	encoded := make(chan uuid.UUID, 2)
	hub := NewHub(
		func(_ context.Context) ([]byte, error) {
			snapshotCalls++
			return []byte(`{"type":"services","data":[]}`), nil
		},
		func(_ context.Context, serviceID uuid.UUID) ([]byte, error) {
			encoded <- serviceID
			return []byte(`{"type":"service","data":{"id":"` + serviceID.String() + `"}}`), nil
		},
		func(_ context.Context, _ events.DomainEvent) ([]byte, error) {
			return nil, nil
		},
	)

	bus := eventbus.NewEventBus()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx, bus.Sub())
	go bus.Run(ctx)

	first := uuid.Must(uuid.NewV7())
	second := uuid.Must(uuid.NewV7())
	require.NoError(t, bus.Publish(events.NewServiceStateUpdated(first)))
	require.NoError(t, bus.Publish(events.NewServiceStateUpdated(second)))

	got := make(map[uuid.UUID]struct{}, 2)
	timeout := time.After(500 * time.Millisecond)
	for len(got) < 2 {
		select {
		case id := <-encoded:
			got[id] = struct{}{}
		case <-timeout:
			require.Len(t, got, 2, "timeout waiting for service encodes")
		}
	}

	require.Zero(t, snapshotCalls)
	require.Contains(t, got, first, "missing first service id")
	require.Contains(t, got, second, "missing second service id")
}

func TestHubBroadcastsWikiEventsWithoutInvokingWikiEncoderForServiceState(t *testing.T) {
	t.Parallel()

	serviceEncoded := make(chan uuid.UUID, 1)
	wikiNames := make(chan string, 4)
	hub := NewHub(
		func(_ context.Context) ([]byte, error) {
			return []byte(`{"type":"services","data":[]}`), nil
		},
		func(_ context.Context, serviceID uuid.UUID) ([]byte, error) {
			serviceEncoded <- serviceID
			return []byte(`{"type":"service","data":{}}`), nil
		},
		func(_ context.Context, event events.DomainEvent) ([]byte, error) {
			wikiNames <- event.EventName()
			return []byte(`{"type":"` + event.EventName() + `"}`), nil
		},
	)

	bus := eventbus.NewEventBus()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx, bus.Sub())
	go bus.Run(ctx)

	require.NoError(t, bus.Publish(events.NewWikiDocumentUpdated(uuid.Must(uuid.NewV7()))))
	require.NoError(t, bus.Publish(events.NewWikiTreeUpdated()))

	got := make(map[string]struct{}, 2)
	timeout := time.After(500 * time.Millisecond)
	for len(got) < 2 {
		select {
		case name := <-wikiNames:
			got[name] = struct{}{}
		case <-timeout:
			require.Len(t, got, 2, "timeout waiting for wiki encodes")
		}
	}

	require.Contains(t, got, "wiki.document.updated")
	require.Contains(t, got, "wiki.tree.updated")

	serviceID := uuid.Must(uuid.NewV7())
	require.NoError(t, bus.Publish(events.NewServiceStateUpdated(serviceID)))

	select {
	case gotID := <-serviceEncoded:
		require.Equal(t, serviceID, gotID)
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timeout waiting for service encode")
	}

	select {
	case name := <-wikiNames:
		t.Fatalf("wiki encoder invoked for unexpected event %s", name)
	case <-time.After(50 * time.Millisecond):
	}
}

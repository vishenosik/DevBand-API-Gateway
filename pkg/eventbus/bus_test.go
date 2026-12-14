package eventbus

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

var (
	_ repositories.EventPub = (*EventBus)(nil)
	_ repositories.EventSub = (*sub)(nil)
)

func TestPublishDeliversToSubscriber(t *testing.T) {
	t.Parallel()

	bus := startBus(t)
	s := bus.Sub()
	event := events.NewServiceUpdated(uuid.Must(uuid.NewV7()))

	require.NoError(t, bus.Publish(event))
	got := receive(t, s.Listen())
	require.Equal(t, event.EventID(), got.EventID())
	require.Equal(t, event.AggregateID(), got.AggregateID())
	require.Equal(t, "service.updated", got.EventName())
}

func TestPublishFansOutToAllSubscribers(t *testing.T) {
	t.Parallel()

	bus := startBus(t)
	first := bus.Sub()
	second := bus.Sub()
	event := events.NewServiceStateUpdated(uuid.Must(uuid.NewV7()))

	require.NoError(t, bus.Publish(event))

	require.Equal(t, event.EventID(), receive(t, first.Listen()).EventID())
	require.Equal(t, event.EventID(), receive(t, second.Listen()).EventID())
}

func TestPublishDeliversAllEvents(t *testing.T) {
	t.Parallel()

	bus := startBus(t)
	s := bus.Sub()

	want := map[uuid.UUID]struct{}{
		uuid.Must(uuid.NewV7()): {},
		uuid.Must(uuid.NewV7()): {},
		uuid.Must(uuid.NewV7()): {},
	}
	for id := range want {
		require.NoError(t, bus.Publish(events.NewServiceUpdated(id)))
	}

	got := make(map[uuid.UUID]struct{}, len(want))
	for range want {
		got[receive(t, s.Listen()).AggregateID()] = struct{}{}
	}
	require.Equal(t, want, got)
}

func TestSequentialPublishPreservesOrder(t *testing.T) {
	t.Parallel()

	bus := startBus(t)
	s := bus.Sub()

	ids := []uuid.UUID{
		uuid.Must(uuid.NewV7()),
		uuid.Must(uuid.NewV7()),
		uuid.Must(uuid.NewV7()),
	}
	for _, id := range ids {
		require.NoError(t, bus.Publish(events.NewServiceUpdated(id)))
		require.Equal(t, id, receive(t, s.Listen()).AggregateID())
	}
}

func TestPublishDoesNotBlock(t *testing.T) {
	t.Parallel()

	bus := NewEventBus()
	done := make(chan struct{})
	go func() {
		defer close(done)
		require.NoError(t, bus.Publish(events.NewServiceUpdated(uuid.Must(uuid.NewV7()))))
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked")
	}
}

func TestCloseStopsRunAndClosesSubscribers(t *testing.T) {
	t.Parallel()

	bus := NewEventBus()
	s := bus.Sub()

	done := make(chan struct{})
	go func() {
		defer close(done)
		bus.Run(context.Background())
	}()

	require.NoError(t, bus.Close())

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not exit after Close")
	}

	_, ok := <-s.Listen()
	require.False(t, ok)
}

func TestCloseWithNoSubscribers(t *testing.T) {
	t.Parallel()

	require.NoError(t, NewEventBus().Close())
}

func TestCanceledContextSkipsBlockedSubscriber(t *testing.T) {
	t.Parallel()

	bus := NewEventBus()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	go bus.Run(ctx)

	s := bus.Sub()
	for i := 0; i < defaultBufferSize; i++ {
		require.NoError(t, bus.Publish(events.NewServiceUpdated(uuid.Must(uuid.NewV7()))))
	}
	require.Eventually(t, func() bool {
		return len(s.ch) == defaultBufferSize
	}, time.Second, time.Millisecond)

	cancel()
	require.NoError(t, bus.Publish(events.NewServiceUpdated(uuid.Must(uuid.NewV7()))))
	require.Eventually(t, func() bool {
		return len(s.ch) == defaultBufferSize && len(bus.ch) == 0
	}, time.Second, time.Millisecond)
}

func startBus(t *testing.T) *EventBus {
	t.Helper()

	bus := NewEventBus()
	go bus.Run(context.Background())
	return bus
}

func receive(t *testing.T, ch <-chan events.DomainEvent) events.DomainEvent {
	t.Helper()

	select {
	case ev, ok := <-ch:
		require.True(t, ok, "subscriber channel closed")
		return ev
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
		return nil
	}
}

package events

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestNewServiceStateUpdated(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	before := time.Now().Add(-time.Second)
	got := NewServiceStateUpdated(serviceID)
	after := time.Now().Add(time.Second)

	assertDomainEvent(t, got, "service.state.updated", serviceID, before, after)
	require.Equal(t, serviceID, got.ServiceID())
}

func TestNewServiceUpdated(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	before := time.Now().Add(-time.Second)
	got := NewServiceUpdated(serviceID)
	after := time.Now().Add(time.Second)

	assertDomainEvent(t, got, "service.updated", serviceID, before, after)
	require.Equal(t, serviceID, got.ServiceID())
}

func TestNewServiceStatusChanged(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	failed := []string{"https://a/health", "https://b/health"}
	before := time.Now().Add(-time.Second)
	got := NewServiceStatusChanged(
		serviceID,
		"api-gateway",
		entities.ServiceStatusDegraded,
		entities.ServiceStatusHealthy,
		"warning",
		failed,
		"https://c/health",
	)
	after := time.Now().Add(time.Second)

	assertDomainEvent(t, got, "service.status.changed", serviceID, before, after)
	require.Equal(t, serviceID, got.ServiceID)
	require.Equal(t, "api-gateway", got.ServiceName)
	require.Equal(t, entities.ServiceStatusDegraded, got.Status)
	require.Equal(t, entities.ServiceStatusHealthy, got.PreviousStatus)
	require.Equal(t, "warning", got.Severity)
	require.Equal(t, failed, got.FailedProbes)
	require.Equal(t, "https://c/health", got.ActiveProbe)
}

func TestNewServiceStatusChangedAllowsEmptyPayload(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	got := NewServiceStatusChanged(
		serviceID,
		"",
		entities.ServiceStatusUnknown,
		entities.ServiceStatusUnknown,
		"",
		nil,
		"",
	)

	require.Equal(t, "service.status.changed", got.EventName())
	require.Equal(t, serviceID, got.AggregateID())
	require.Empty(t, got.ServiceName)
	require.Empty(t, got.Severity)
	require.Empty(t, got.ActiveProbe)
	require.Nil(t, got.FailedProbes)
}

func TestNewServiceAlert(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	failed := []string{"https://a/health"}
	before := time.Now().Add(-time.Second)
	got := NewServiceAlert(
		serviceID,
		"api-gateway",
		entities.ServiceStatusDown,
		entities.ServiceStatusHealthy,
		"error",
		failed,
		"",
		3,
		AlertKindIncident,
	)
	after := time.Now().Add(time.Second)

	assertDomainEvent(t, got, "service.alert", serviceID, before, after)
	require.Equal(t, serviceID, got.ServiceID)
	require.Equal(t, "api-gateway", got.ServiceName)
	require.Equal(t, entities.ServiceStatusDown, got.Status)
	require.Equal(t, entities.ServiceStatusHealthy, got.PreviousStatus)
	require.Equal(t, "error", got.Severity)
	require.Equal(t, failed, got.FailedProbes)
	require.Equal(t, int32(3), got.ConsecutiveFailures)
	require.Equal(t, AlertKindIncident, got.Kind)
	require.False(t, got.IsRecovery())

	recovery := NewServiceAlert(
		serviceID,
		"api-gateway",
		entities.ServiceStatusHealthy,
		entities.ServiceStatusDown,
		"info",
		nil,
		"https://a/health",
		0,
		AlertKindRecovery,
	)
	require.True(t, recovery.IsRecovery())
}

func TestEventIDsAreUniqueForSameAggregate(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	tests := []struct {
		name string
		a, b DomainEvent
	}{
		{
			name: "service state updated",
			a:    NewServiceStateUpdated(id),
			b:    NewServiceStateUpdated(id),
		},
		{
			name: "service updated",
			a:    NewServiceUpdated(id),
			b:    NewServiceUpdated(id),
		},
		{
			name: "service status changed",
			a:    NewServiceStatusChanged(id, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "critical", nil, ""),
			b:    NewServiceStatusChanged(id, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "critical", nil, ""),
		},
		{
			name: "service alert",
			a:    NewServiceAlert(id, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "error", nil, "", 1, AlertKindIncident),
			b:    NewServiceAlert(id, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "error", nil, "", 1, AlertKindIncident),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.NotEqual(t, tc.a.EventID(), tc.b.EventID())
			require.Equal(t, tc.a.AggregateID(), tc.b.AggregateID())
		})
	}
}

func TestConstructorsAcceptNilAggregateID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		event DomainEvent
	}{
		{name: "service state updated", event: NewServiceStateUpdated(uuid.Nil)},
		{name: "service updated", event: NewServiceUpdated(uuid.Nil)},
		{
			name:  "service status changed",
			event: NewServiceStatusChanged(uuid.Nil, "svc", entities.ServiceStatusHealthy, entities.ServiceStatusUnknown, "", nil, ""),
		},
		{
			name:  "service alert",
			event: NewServiceAlert(uuid.Nil, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "error", nil, "", 1, AlertKindIncident),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, uuid.Nil, tc.event.AggregateID())
			require.NotEqual(t, uuid.Nil, tc.event.EventID())
		})
	}
}

func TestEventsImplementDomainEvent(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	events := []DomainEvent{
		NewServiceStateUpdated(id),
		NewServiceUpdated(id),
		NewServiceStatusChanged(id, "svc", entities.ServiceStatusHealthy, entities.ServiceStatusUnknown, "", nil, ""),
		NewServiceAlert(id, "svc", entities.ServiceStatusDown, entities.ServiceStatusHealthy, "error", nil, "", 2, AlertKindIncident),
	}

	for _, event := range events {
		require.NotEqual(t, uuid.Nil, event.EventID())
		require.Equal(t, id, event.AggregateID())
		require.NotEmpty(t, event.EventName())
		require.False(t, event.OccurredAt().IsZero())
	}
}

func assertDomainEvent(t *testing.T, event DomainEvent, name string, aggregateID uuid.UUID, before, after time.Time) {
	t.Helper()

	require.Equal(t, name, event.EventName())
	require.Equal(t, aggregateID, event.AggregateID())
	require.NotEqual(t, uuid.Nil, event.EventID())
	require.Equal(t, uuid.Version(7), event.EventID().Version())
	require.False(t, event.OccurredAt().Before(before))
	require.False(t, event.OccurredAt().After(after))
}

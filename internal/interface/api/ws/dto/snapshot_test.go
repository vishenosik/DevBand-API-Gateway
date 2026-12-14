package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestServicesFromSnapshot(t *testing.T) {
	t.Parallel()

	require.Equal(t, []Service{}, ServicesFromSnapshot(nil))
	require.Equal(t, []Service{}, ServicesFromSnapshot([]*common.DashboardServiceResult{}))

	id := uuid.Must(uuid.NewV7())
	item := &common.DashboardServiceResult{
		Service: &common.ServiceResult{ID: id, Name: "api"},
	}
	got := ServicesFromSnapshot([]*common.DashboardServiceResult{item})
	require.Equal(t, []Service{ServiceFromSnapshot(item)}, got)
}

func TestServiceFromSnapshot(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	groupID := uuid.Must(uuid.NewV7())
	hostID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	activeHostID := uuid.Must(uuid.NewV7())
	activeEndpointID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.FixedZone("MSK", 3*3600))
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)
	lastCheckAt := time.Date(2024, 1, 2, 12, 5, 0, 0, time.UTC)
	lastSuccessAt := time.Date(2024, 1, 2, 12, 4, 0, 0, time.UTC)
	lastFailureAt := time.Date(2024, 1, 2, 12, 3, 0, 0, time.UTC)
	stateUpdatedAt := time.Date(2024, 1, 2, 12, 6, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   *common.DashboardServiceResult
		want Service
	}{
		{
			name: "maps all fields",
			in: &common.DashboardServiceResult{
				Service: &common.ServiceResult{
					ID:              id,
					Name:            "api-gateway",
					Description:     "public API",
					Enabled:         true,
					PingTimeoutMs:   1500,
					PollIntervalSec: 90,
					GroupID:         &groupID,
					CreatedAt:       createdAt,
					UpdatedAt:       updatedAt,
				},
				Hosts: []*common.HostResult{
					{
						ID:        hostID,
						Value:     "10.0.0.1",
						Enabled:   true,
						SortOrder: 2,
					},
				},
				Endpoints: []*common.EndpointResult{
					{
						ID:                      endpointID,
						Name:                    "health",
						Path:                    "/health",
						Enabled:                 false,
						ExpectedHTTPStatusCodes: []int32{200},
					},
				},
				State: &common.ServiceStateResult{
					Status:              entities.ServiceStatusDegraded,
					LastCheckAt:         lastCheckAt,
					LastSuccessAt:       lastSuccessAt,
					LastFailureAt:       lastFailureAt,
					ActiveHostID:        activeHostID,
					ActiveEndpointID:    activeEndpointID,
					ConsecutiveFailures: 3,
					UpdatedAt:           stateUpdatedAt,
				},
			},
			want: Service{
				ID:              id.String(),
				Name:            "api-gateway",
				Description:     new("public API"),
				Enabled:         true,
				PingTimeoutMs:   1500,
				PollIntervalSec: 90,
				GroupID:         new(groupID.String()),
				CreatedAt:       "2024-01-01T09:00:00Z",
				UpdatedAt:       "2024-01-02T12:00:00Z",
				Hosts: []Host{
					{
						ID:        hostID.String(),
						Value:     "10.0.0.1",
						Enabled:   true,
						SortOrder: 2,
					},
				},
				Endpoints: []Endpoint{
					{
						ID:                      endpointID.String(),
						Name:                    "health",
						Path:                    "/health",
						Enabled:                 false,
						ExpectedHTTPStatusCodes: []int32{200},
					},
				},
				State: &ServiceState{
					Status:              "DEGRADED",
					LastCheckAt:         new("2024-01-02T12:05:00Z"),
					LastSuccessAt:       new("2024-01-02T12:04:00Z"),
					LastFailureAt:       new("2024-01-02T12:03:00Z"),
					ActiveHostID:        new(activeHostID.String()),
					ActiveEndpointID:    new(activeEndpointID.String()),
					ConsecutiveFailures: 3,
					UpdatedAt:           "2024-01-02T12:06:00Z",
				},
			},
		},
		{
			name: "empty description and missing nested data",
			in: &common.DashboardServiceResult{
				Service: &common.ServiceResult{
					ID:   id,
					Name: "api",
				},
			},
			want: Service{
				ID:          id.String(),
				Name:        "api",
				Description: nil,
				CreatedAt:   "0001-01-01T00:00:00Z",
				UpdatedAt:   "0001-01-01T00:00:00Z",
				Hosts:       []Host{},
				Endpoints:   []Endpoint{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceFromSnapshot(tc.in))
		})
	}
}

func TestServiceJSONUsesSnakeCase(t *testing.T) {
	t.Parallel()

	groupID := "group-1"
	mutedUntil := "2024-01-02T12:00:00Z"
	lastCheckAt := "2024-01-02T12:05:00Z"
	lastSuccessAt := "2024-01-02T12:04:00Z"
	lastFailureAt := "2024-01-02T12:03:00Z"
	activeHostID := "host-1"
	activeEndpointID := "endpoint-1"

	raw, err := json.Marshal(Service{
		ID:                 "svc-1",
		Name:               "api",
		Description:        new("desc"),
		Enabled:            true,
		PingTimeoutMs:      1500,
		PollIntervalSec:    90,
		GroupID:            &groupID,
		AlertsMuted:        true,
		AlertsMutedUntil:   &mutedUntil,
		AlertAfterFailures: 3,
		CreatedAt:          "2024-01-01T09:00:00Z",
		UpdatedAt:          "2024-01-02T12:00:00Z",
		Hosts: []Host{
			{ID: "host-1", Value: "10.0.0.1", Enabled: true, SortOrder: 2},
		},
		Endpoints: []Endpoint{
			{ID: "endpoint-1", Name: "health", Path: "/health", Enabled: false, ExpectedHTTPStatusCodes: []int32{200, 204}},
		},
		State: &ServiceState{
			Status:              "DEGRADED",
			LastCheckAt:         &lastCheckAt,
			LastSuccessAt:       &lastSuccessAt,
			LastFailureAt:       &lastFailureAt,
			ActiveHostID:        &activeHostID,
			ActiveEndpointID:    &activeEndpointID,
			ConsecutiveFailures: 3,
			UpdatedAt:           "2024-01-02T12:06:00Z",
		},
	})
	require.NoError(t, err)

	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &got))

	for _, key := range []string{
		"ping_timeout_ms",
		"poll_interval_sec",
		"group_id",
		"alerts_muted",
		"alerts_muted_until",
		"alert_after_failures",
		"created_at",
		"updated_at",
	} {
		_, ok := got[key]
		require.True(t, ok, "missing service key %s", key)
	}

	var hosts []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(got["hosts"], &hosts))
	require.Len(t, hosts, 1)
	_, ok := hosts[0]["sort_order"]
	require.True(t, ok, "missing host key sort_order")

	var endpoints []map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(got["endpoints"], &endpoints))
	require.Len(t, endpoints, 1)
	_, ok = endpoints[0]["expected_http_status_codes"]
	require.True(t, ok, "missing endpoint key expected_http_status_codes")

	var state map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(got["state"], &state))
	for _, key := range []string{
		"last_check_at",
		"last_success_at",
		"last_failure_at",
		"active_host_id",
		"active_endpoint_id",
		"consecutive_failures",
		"updated_at",
	} {
		_, ok := state[key]
		require.True(t, ok, "missing state key %s", key)
	}
}

func TestServiceStateFromResultZeroValues(t *testing.T) {
	t.Parallel()

	got := serviceStateFromResult(&common.ServiceStateResult{})
	require.Equal(t, &ServiceState{
		Status:           "UNKNOWN",
		LastCheckAt:      nil,
		LastSuccessAt:    nil,
		LastFailureAt:    nil,
		ActiveHostID:     new(uuid.Nil.String()),
		ActiveEndpointID: new(uuid.Nil.String()),
		UpdatedAt:        "0001-01-01T00:00:00Z",
	}, got)
}

func TestToWireStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   entities.ServiceStatus
		want string
	}{
		{name: "healthy", in: entities.ServiceStatusHealthy, want: "HEALTHY"},
		{name: "degraded", in: entities.ServiceStatusDegraded, want: "DEGRADED"},
		{name: "down", in: entities.ServiceStatusDown, want: "DOWN"},
		{name: "unknown", in: entities.ServiceStatusUnknown, want: "UNKNOWN"},
		{name: "unrecognized", in: entities.ServiceStatus("other"), want: "UNKNOWN"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, toWireStatus(tc.in))
		})
	}
}

func TestFormatTime(t *testing.T) {
	t.Parallel()

	msk := time.Date(2024, 6, 1, 15, 30, 0, 0, time.FixedZone("MSK", 3*3600))
	require.Equal(t, "2024-06-01T12:30:00Z", formatTime(msk))
	require.Equal(t, "0001-01-01T00:00:00Z", formatTime(time.Time{}))
}

func TestFormatTimePtr(t *testing.T) {
	t.Parallel()

	require.Nil(t, formatTimePtr(nil))
	require.Nil(t, formatTimePtr(new(time.Time{})))

	ts := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	require.Equal(t, new("2024-06-01T12:00:00Z"), formatTimePtr(&ts))
}

func TestUUIDPtrToStringPtr(t *testing.T) {
	t.Parallel()

	require.Nil(t, uuidPtrToStringPtr(nil))

	id := uuid.Must(uuid.NewV7())
	require.Equal(t, new(id.String()), uuidPtrToStringPtr(&id))
}

func TestMessageTypeConstants(t *testing.T) {
	t.Parallel()

	require.Equal(t, "services", MessageTypeServices)
	require.Equal(t, "service", MessageTypeService)
}

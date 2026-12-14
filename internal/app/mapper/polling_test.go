package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestServiceStateFromEntity(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	hostID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	lastCheckAt := time.Date(2024, 4, 1, 10, 0, 0, 0, time.UTC)
	lastSuccessAt := time.Date(2024, 4, 1, 9, 55, 0, 0, time.UTC)
	lastFailureAt := time.Date(2024, 4, 1, 9, 50, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 4, 1, 10, 0, 1, 0, time.UTC)

	tests := []struct {
		name string
		in   *entities.ServiceState
		want *common.ServiceStateResult
	}{
		{
			name: "nil",
			in:   nil,
			want: nil,
		},
		{
			name: "maps all fields",
			in: &entities.ServiceState{
				ServiceID:           serviceID,
				Status:              entities.ServiceStatusDegraded,
				LastCheckAt:         lastCheckAt,
				LastSuccessAt:       lastSuccessAt,
				LastFailureAt:       lastFailureAt,
				ActiveHostID:        hostID,
				ActiveEndpointID:    endpointID,
				ConsecutiveFailures: 3,
				UpdatedAt:           updatedAt,
			},
			want: &common.ServiceStateResult{
				ServiceID:           serviceID,
				Status:              entities.ServiceStatusDegraded,
				LastCheckAt:         lastCheckAt,
				LastSuccessAt:       lastSuccessAt,
				LastFailureAt:       lastFailureAt,
				ActiveHostID:        hostID,
				ActiveEndpointID:    endpointID,
				ConsecutiveFailures: 3,
				UpdatedAt:           updatedAt,
			},
		},
		{
			name: "zero uuids and times",
			in:   &entities.ServiceState{},
			want: &common.ServiceStateResult{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceStateFromEntity(tc.in))
		})
	}
}

func TestCheckResultFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	hostID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	checkRunID := uuid.Must(uuid.NewV7())
	checkedAt := time.Date(2024, 5, 1, 15, 4, 5, 0, time.UTC)
	httpStatus := int32(200)
	errMsg := "connection refused"
	responseBody := "ignored"

	tests := []struct {
		name string
		in   *entities.CheckResult
	}{
		{
			name: "nil",
			in:   nil,
		},
		{
			name: "maps all fields",
			in: &entities.CheckResult{
				ID:             id,
				ServiceID:      serviceID,
				HostID:         hostID,
				EndpointID:     endpointID,
				CheckRunID:     checkRunID,
				URL:            "https://example.com/health",
				Status:         entities.CheckStatusOK,
				HTTPStatusCode: &httpStatus,
				ResponseBody:   &responseBody,
				Latency:        250 * time.Millisecond,
				ErrorMessage:   &errMsg,
				CheckedAt:      checkedAt,
			},
		},
		{
			name: "nil optional pointers",
			in: &entities.CheckResult{
				ID:             id,
				ServiceID:      serviceID,
				HostID:         hostID,
				EndpointID:     endpointID,
				CheckRunID:     checkRunID,
				URL:            "https://example.com/ready",
				Status:         entities.CheckStatusTimeout,
				HTTPStatusCode: nil,
				ResponseBody:   nil,
				Latency:        1500 * time.Millisecond,
				ErrorMessage:   nil,
				CheckedAt:      checkedAt,
			},
		},
		{
			name: "zero latency",
			in: &entities.CheckResult{
				ID:         id,
				ServiceID:  serviceID,
				HostID:     hostID,
				EndpointID: endpointID,
				CheckRunID: checkRunID,
				URL:        "https://example.com/health",
				Status:     entities.CheckStatusError,
				Latency:    0,
				CheckedAt:  checkedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := CheckResultFromEntity(tc.in)
			if tc.in == nil {
				require.Nil(t, got)
				return
			}

			require.NotNil(t, got)
			require.Equal(t, tc.in.ID, got.ID)
			require.Equal(t, tc.in.ServiceID, got.ServiceID)
			require.Equal(t, tc.in.HostID, got.HostID)
			require.Equal(t, tc.in.EndpointID, got.EndpointID)
			require.Equal(t, tc.in.CheckRunID, got.CheckRunID)
			require.Equal(t, tc.in.URL, got.URL)
			require.Equal(t, tc.in.Status, got.Status)
			require.Equal(t, tc.in.CheckedAt, got.CheckedAt)

			if tc.in.HTTPStatusCode == nil {
				require.Nil(t, got.HTTPStatusCode)
			} else {
				require.NotNil(t, got.HTTPStatusCode)
				require.Equal(t, *tc.in.HTTPStatusCode, *got.HTTPStatusCode)
			}

			require.NotNil(t, got.LatencyMs)
			require.Equal(t, int32(tc.in.Latency.Milliseconds()), *got.LatencyMs)

			if tc.in.ErrorMessage == nil {
				require.Nil(t, got.ErrorMessage)
			} else {
				require.NotNil(t, got.ErrorMessage)
				require.Equal(t, *tc.in.ErrorMessage, *got.ErrorMessage)
			}
		})
	}
}

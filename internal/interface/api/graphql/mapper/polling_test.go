package gqlmapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func TestServiceState(t *testing.T) {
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
		in   *common.ServiceStateResult
		want *generated.ServiceState
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.ServiceStateResult{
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
			want: &generated.ServiceState{
				ServiceID:           serviceID.String(),
				Status:              generated.ServiceStatusDegraded,
				LastCheckAt:         new(lastCheckAt),
				LastSuccessAt:       new(lastSuccessAt),
				LastFailureAt:       new(lastFailureAt),
				ActiveHostID:        new(hostID.String()),
				ActiveEndpointID:    new(endpointID.String()),
				ConsecutiveFailures: 3,
				UpdatedAt:           updatedAt,
			},
		},
		{
			name: "zero uuids still rendered",
			in:   &common.ServiceStateResult{},
			want: &generated.ServiceState{
				ServiceID:        uuid.Nil.String(),
				Status:           generated.ServiceStatusUnknown,
				LastCheckAt:      new(time.Time{}),
				LastSuccessAt:    new(time.Time{}),
				LastFailureAt:    new(time.Time{}),
				ActiveHostID:     new(uuid.Nil.String()),
				ActiveEndpointID: new(uuid.Nil.String()),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceState(tc.in))
		})
	}
}

func TestCheckResult(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	hostID := uuid.Must(uuid.NewV7())
	endpointID := uuid.Must(uuid.NewV7())
	checkRunID := uuid.Must(uuid.NewV7())
	checkedAt := time.Date(2024, 5, 1, 11, 0, 0, 0, time.UTC)
	code := int32(200)
	latency := int32(42)
	errMsg := "timeout"

	tests := []struct {
		name string
		in   *common.CheckResultItem
		want *generated.CheckResult
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in: &common.CheckResultItem{
				ID:             id,
				ServiceID:      serviceID,
				HostID:         hostID,
				EndpointID:     endpointID,
				CheckRunID:     checkRunID,
				URL:            "https://example/health",
				Status:         entities.CheckStatusOK,
				HTTPStatusCode: &code,
				LatencyMs:      &latency,
				ErrorMessage:   &errMsg,
				CheckedAt:      checkedAt,
			},
			want: &generated.CheckResult{
				ID:             id.String(),
				ServiceID:      serviceID.String(),
				HostID:         hostID.String(),
				EndpointID:     endpointID.String(),
				CheckRunID:     checkRunID.String(),
				URL:            "https://example/health",
				Status:         generated.CheckStatusOk,
				HTTPStatusCode: new(200),
				LatencyMs:      new(42),
				ErrorMessage:   new("timeout"),
				CheckedAt:      checkedAt,
			},
		},
		{
			name: "nil optional fields",
			in: &common.CheckResultItem{
				ID:         id,
				ServiceID:  serviceID,
				HostID:     hostID,
				EndpointID: endpointID,
				CheckRunID: checkRunID,
				URL:        "https://example/ready",
				Status:     entities.CheckStatusTimeout,
				CheckedAt:  checkedAt,
			},
			want: &generated.CheckResult{
				ID:         id.String(),
				ServiceID:  serviceID.String(),
				HostID:     hostID.String(),
				EndpointID: endpointID.String(),
				CheckRunID: checkRunID.String(),
				URL:        "https://example/ready",
				Status:     generated.CheckStatusTimeout,
				CheckedAt:  checkedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, CheckResult(tc.in))
		})
	}
}

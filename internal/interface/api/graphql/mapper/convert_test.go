package gqlmapper

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
)

func TestToGraphQLServiceStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   entities.ServiceStatus
		want generated.ServiceStatus
	}{
		{name: "healthy", in: entities.ServiceStatusHealthy, want: generated.ServiceStatusHealthy},
		{name: "degraded", in: entities.ServiceStatusDegraded, want: generated.ServiceStatusDegraded},
		{name: "down", in: entities.ServiceStatusDown, want: generated.ServiceStatusDown},
		{name: "unknown", in: entities.ServiceStatusUnknown, want: generated.ServiceStatusUnknown},
		{name: "unrecognized", in: entities.ServiceStatus("other"), want: generated.ServiceStatusUnknown},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, toGraphQLServiceStatus(tc.in))
		})
	}
}

func TestToGraphQLCheckStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   entities.CheckStatus
		want generated.CheckStatus
	}{
		{name: "ok", in: entities.CheckStatusOK, want: generated.CheckStatusOk},
		{name: "timeout", in: entities.CheckStatusTimeout, want: generated.CheckStatusTimeout},
		{name: "error", in: entities.CheckStatusError, want: generated.CheckStatusError},
		{name: "unrecognized", in: entities.CheckStatus("other"), want: generated.CheckStatusError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, toGraphQLCheckStatus(tc.in))
		})
	}
}

func TestUUIDPtrToStringPtr(t *testing.T) {
	t.Parallel()

	require.Nil(t, uuidPtrToStringPtr(nil))

	id := uuid.Must(uuid.NewV7())
	require.Equal(t, new(id.String()), uuidPtrToStringPtr(&id))
}

func TestBoolOrDefault(t *testing.T) {
	t.Parallel()

	require.True(t, BoolOrDefault(nil, true))
	require.False(t, BoolOrDefault(nil, false))
	require.False(t, BoolOrDefault(new(false), true))
	require.True(t, BoolOrDefault(new(true), false))
}

func TestIntOrDefault(t *testing.T) {
	t.Parallel()

	require.Equal(t, int32(7), IntOrDefault(nil, 7))
	require.Equal(t, int32(3), IntOrDefault(new(3), 7))
}

func TestInt32Ptr(t *testing.T) {
	t.Parallel()

	require.Nil(t, Int32Ptr(nil))
	require.Equal(t, new(int32(9)), Int32Ptr(new(9)))
}

func TestStringOrDefault(t *testing.T) {
	t.Parallel()

	require.Empty(t, StringOrDefault(nil))
	require.Equal(t, "ok", StringOrDefault(new("ok")))
}

func TestIntPtrFromInt32Ptr(t *testing.T) {
	t.Parallel()

	require.Nil(t, intPtrFromInt32Ptr(nil))
	require.Equal(t, new(8), intPtrFromInt32Ptr(new(int32(8))))
}

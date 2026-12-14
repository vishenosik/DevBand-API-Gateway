package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestServiceFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)

	groupID := uuid.Must(uuid.NewV7())
	svc := entities.NewService(entities.ServiceVariants{
		Name:         "api-gateway",
		Description:  "public API",
		Enabled:      true,
		PingTimeout:  1500 * time.Millisecond,
		PollInterval: 90 * time.Second,
		GroupID:      &groupID,
	}, entities.Created(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.Service
		want *common.ServiceResult
	}{
		{
			name: "nil",
			in:   nil,
			want: nil,
		},
		{
			name: "maps all fields",
			in:   svc,
			want: &common.ServiceResult{
				ID:                 id,
				Name:               "api-gateway",
				Description:        "public API",
				Enabled:            true,
				PingTimeoutMs:      1500,
				PollIntervalSec:    90,
				GroupID:            &groupID,
				AlertAfterFailures: 1,
				CreatedAt:          createdAt,
				UpdatedAt:          updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, ServiceFromEntity(tc.in))
		})
	}
}

func TestHostFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	disabledID := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 2, 1, 8, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 2, 2, 8, 0, 0, 0, time.UTC)

	host := entities.NewHost(entities.HostVariants{
		ServiceID: serviceID,
		Value:     "10.0.0.1",
		SortOrder: 3,
		Enabled:   true,
	}, entities.CreatedHost(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	disabled := entities.NewHost(entities.HostVariants{
		ServiceID: serviceID,
		Value:     "10.0.0.2",
		SortOrder: 0,
		Enabled:   false,
	}, entities.CreatedHost(entities.Base{
		ID:        disabledID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.Host
		want *common.HostResult
	}{
		{
			name: "nil",
			in:   nil,
			want: nil,
		},
		{
			name: "maps all fields",
			in:   host,
			want: &common.HostResult{
				ID:        id,
				ServiceID: serviceID,
				Value:     "10.0.0.1",
				SortOrder: 3,
				Enabled:   true,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name: "disabled",
			in:   disabled,
			want: &common.HostResult{
				ID:        disabledID,
				ServiceID: serviceID,
				Value:     "10.0.0.2",
				SortOrder: 0,
				Enabled:   false,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, HostFromEntity(tc.in))
		})
	}
}

func TestEndpointFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	disabledID := uuid.Must(uuid.NewV7())
	serviceID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 3, 1, 9, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 2, 9, 0, 0, 0, time.UTC)

	endpoint := entities.NewEndpoint(entities.EndpointVariants{
		ServiceID: serviceID,
		Name:      "health",
		Path:      "/health",
		Enabled:   true,
	}, entities.CreatedEndpoint(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	disabled := entities.NewEndpoint(entities.EndpointVariants{
		ServiceID: serviceID,
		Name:      "ready",
		Path:      "/ready",
		Enabled:   false,
	}, entities.CreatedEndpoint(entities.Base{
		ID:        disabledID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	forbiddenID := uuid.Must(uuid.NewV7())
	forbidden := entities.NewEndpoint(entities.EndpointVariants{
		ServiceID:               serviceID,
		Name:                    "secret",
		Path:                    "/secret",
		Enabled:                 true,
		ExpectedHTTPStatusCodes: []int32{403},
	}, entities.CreatedEndpoint(entities.Base{
		ID:        forbiddenID,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.Endpoint
		want *common.EndpointResult
	}{
		{
			name: "nil",
			in:   nil,
			want: nil,
		},
		{
			name: "maps all fields",
			in:   endpoint,
			want: &common.EndpointResult{
				ID:                      id,
				ServiceID:               serviceID,
				Name:                    "health",
				Path:                    "/health",
				Enabled:                 true,
				ExpectedHTTPStatusCodes: []int32{200},
				CreatedAt:               createdAt,
				UpdatedAt:               updatedAt,
			},
		},
		{
			name: "disabled",
			in:   disabled,
			want: &common.EndpointResult{
				ID:                      disabledID,
				ServiceID:               serviceID,
				Name:                    "ready",
				Path:                    "/ready",
				Enabled:                 false,
				ExpectedHTTPStatusCodes: []int32{200},
				CreatedAt:               createdAt,
				UpdatedAt:               updatedAt,
			},
		},
		{
			name: "custom expected status",
			in:   forbidden,
			want: &common.EndpointResult{
				ID:                      forbiddenID,
				ServiceID:               serviceID,
				Name:                    "secret",
				Path:                    "/secret",
				Enabled:                 true,
				ExpectedHTTPStatusCodes: []int32{403},
				CreatedAt:               createdAt,
				UpdatedAt:               updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, EndpointFromEntity(tc.in))
		})
	}
}

func TestGroupFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC)
	g := entities.NewGroup(entities.GroupVariants{
		Name:        "core",
		Description: "core services",
	}, entities.CreatedGroup(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.Group
		want *common.GroupResult
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in:   g,
			want: &common.GroupResult{
				ID:          id,
				Name:        "core",
				Description: "core services",
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, GroupFromEntity(tc.in))
		})
	}
}

package dashboard

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces/mocks"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func sampleService() *common.ServiceResult {
	return &common.ServiceResult{
		ID:              uuid.Must(uuid.NewV7()),
		Name:            "api-gateway",
		Description:     "public API",
		Enabled:         true,
		PingTimeoutMs:   1000,
		PollIntervalSec: 60,
		CreatedAt:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	}
}

func sampleHost(serviceID uuid.UUID) *common.HostResult {
	return &common.HostResult{
		ID:        uuid.Must(uuid.NewV7()),
		ServiceID: serviceID,
		Value:     "10.0.0.1",
		SortOrder: 1,
		Enabled:   true,
	}
}

func sampleEndpoint(serviceID uuid.UUID) *common.EndpointResult {
	return &common.EndpointResult{
		ID:        uuid.Must(uuid.NewV7()),
		ServiceID: serviceID,
		Name:      "health",
		Path:      "/health",
		Enabled:   true,
	}
}

func sampleState(serviceID uuid.UUID) *common.ServiceStateResult {
	return &common.ServiceStateResult{
		ServiceID: serviceID,
		Status:    entities.ServiceStatusHealthy,
		UpdatedAt: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	}
}

func TestUseCase_ListServicesSnapshot(t *testing.T) {
	t.Parallel()

	t.Run("list services error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("list failed")
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("empty list", func(t *testing.T) {
		t.Parallel()

		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{}, nil).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("one service with hosts endpoints and state", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		host := sampleHost(svc.ID)
		ep := sampleEndpoint(svc.ID)
		state := sampleState(svc.ID)

		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{svc}, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, &query.GetHostsByServiceIDQuery{ServiceID: svc.ID}).Return([]*common.HostResult{host}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, &query.GetEndpointsByServiceIDQuery{ServiceID: svc.ID}).Return([]*common.EndpointResult{ep}, nil).Once()
		monitoring.EXPECT().GetServiceState(mock.Anything, &query.GetServiceStateQuery{ServiceID: svc.ID}).Return(state, nil).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, svc, got[0].Service)
		require.Equal(t, []*common.HostResult{host}, got[0].Hosts)
		require.Equal(t, []*common.EndpointResult{ep}, got[0].Endpoints)
		require.Equal(t, state, got[0].State)
	})

	t.Run("state not found is ok", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{svc}, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.EndpointResult{}, nil).Once()
		monitoring.EXPECT().GetServiceState(mock.Anything, mock.Anything).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, svc, got[0].Service)
		require.Nil(t, got[0].State)
	})

	t.Run("state other error fails", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		cause := errors.New("state query failed")
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{svc}, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.EndpointResult{}, nil).Once()
		monitoring.EXPECT().GetServiceState(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("hosts error fails", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		cause := errors.New("hosts failed")
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{svc}, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("endpoints error fails", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		cause := errors.New("endpoints failed")
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().List(mock.Anything, mock.Anything).Return([]*common.ServiceResult{svc}, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).ListServicesSnapshot(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestUseCase_GetServiceSnapshot(t *testing.T) {
	t.Parallel()

	t.Run("get service error", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		cause := errors.New("missing")
		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().GetByID(mock.Anything, &query.GetServiceByIDQuery{ID: id}).Return(nil, cause).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).GetServiceSnapshot(context.Background(), &query.GetServiceByIDQuery{ID: id})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("success assembling snapshot", func(t *testing.T) {
		t.Parallel()

		svc := sampleService()
		host := sampleHost(svc.ID)
		ep := sampleEndpoint(svc.ID)
		state := sampleState(svc.ID)

		services := mocks.NewMockServiceUseCase(t)
		hosts := mocks.NewMockHostUseCase(t)
		endpoints := mocks.NewMockEndpointUseCase(t)
		monitoring := mocks.NewMockMonitoringQueryUseCase(t)
		services.EXPECT().GetByID(mock.Anything, &query.GetServiceByIDQuery{ID: svc.ID}).Return(svc, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, &query.GetHostsByServiceIDQuery{ServiceID: svc.ID}).Return([]*common.HostResult{host}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, &query.GetEndpointsByServiceIDQuery{ServiceID: svc.ID}).Return([]*common.EndpointResult{ep}, nil).Once()
		monitoring.EXPECT().GetServiceState(mock.Anything, &query.GetServiceStateQuery{ServiceID: svc.ID}).Return(state, nil).Once()

		got, err := NewUseCase(services, hosts, endpoints, monitoring).GetServiceSnapshot(context.Background(), &query.GetServiceByIDQuery{ID: svc.ID})
		require.NoError(t, err)
		require.Equal(t, svc, got.Service)
		require.Equal(t, []*common.HostResult{host}, got.Hosts)
		require.Equal(t, []*common.EndpointResult{ep}, got.Endpoints)
		require.Equal(t, state, got.State)
	})
}

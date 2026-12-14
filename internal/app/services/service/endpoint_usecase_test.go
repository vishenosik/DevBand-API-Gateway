package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func newEndpointEntity(serviceID uuid.UUID) *entities.Endpoint {
	return entities.NewEndpoint(entities.EndpointVariants{
		ServiceID: serviceID,
		Name:      "health",
		Path:      "/health",
		Enabled:   true,
	})
}

func validCreateEndpointCommand(serviceID uuid.UUID) *command.CreateEndpointCommand {
	return &command.CreateEndpointCommand{
		ServiceID: serviceID,
		Name:      "health",
		Path:      "/health",
		Enabled:   true,
	}
}

func TestEndpointUseCase_Create(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		created := newEndpointEntity(svc.ID())
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		endpointRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Create(context.Background(), validCreateEndpointCommand(svc.ID()))
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
		require.Equal(t, created.ServiceID(), got.ServiceID)
		require.Equal(t, created.Name(), got.Name)
		require.Equal(t, created.Path(), got.Path)
		require.Equal(t, created.Enabled(), got.Enabled)
		require.Equal(t, []int32{200}, got.ExpectedHTTPStatusCodes)
	})

	t.Run("service not found", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, serviceID).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Create(context.Background(), validCreateEndpointCommand(serviceID))
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Create")
	})

	t.Run("validation fail empty name", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()

		cmd := validCreateEndpointCommand(svc.ID())
		cmd.Name = ""
		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Create")
	})

	t.Run("validation fail empty path", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()

		cmd := validCreateEndpointCommand(svc.ID())
		cmd.Path = ""
		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Create")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		cause := errors.New("insert failed")
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		endpointRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Create(context.Background(), validCreateEndpointCommand(svc.ID()))
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestEndpointUseCase_Update(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		current := newEndpointEntity(uuid.Must(uuid.NewV7()))
		updated := entities.NewEndpoint(entities.EndpointVariants{
			ServiceID:               current.ServiceID(),
			Name:                    "ready",
			Path:                    "/ready",
			Enabled:                 false,
			ExpectedHTTPStatusCodes: []int32{403},
		})
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		endpointRepo.EXPECT().Update(mock.Anything, mock.Anything).Return(updated, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Update(context.Background(), &command.UpdateEndpointCommand{
			ID:                      current.ID(),
			Name:                    "ready",
			Path:                    "/ready",
			Enabled:                 false,
			ExpectedHTTPStatusCodes: []int32{403},
		})
		require.NoError(t, err)
		require.Equal(t, "ready", got.Name)
		require.Equal(t, "/ready", got.Path)
		require.False(t, got.Enabled)
		require.Equal(t, []int32{403}, got.ExpectedHTTPStatusCodes)
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Update(context.Background(), &command.UpdateEndpointCommand{
			ID:   id,
			Name: "health",
			Path: "/health",
		})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Update")
	})

	t.Run("validation fail", func(t *testing.T) {
		t.Parallel()

		current := newEndpointEntity(uuid.Must(uuid.NewV7()))
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Update(context.Background(), &command.UpdateEndpointCommand{
			ID:   current.ID(),
			Name: "",
			Path: "/health",
		})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Update")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		current := newEndpointEntity(uuid.Must(uuid.NewV7()))
		cause := errors.New("update failed")
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		endpointRepo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Update(context.Background(), &command.UpdateEndpointCommand{
			ID:      current.ID(),
			Name:    "health",
			Path:    "/health",
			Enabled: true,
		})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestEndpointUseCase_Delete(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ep := newEndpointEntity(uuid.Must(uuid.NewV7()))
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, ep.ID()).Return(ep, nil).Once()
		endpointRepo.EXPECT().Delete(mock.Anything, ep.ID()).Return(nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Delete(context.Background(), &command.DeleteEndpointCommand{ID: ep.ID()})
		require.NoError(t, err)
		require.True(t, got.Success)
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Delete(context.Background(), &command.DeleteEndpointCommand{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		endpointRepo.AssertNotCalled(t, "Delete")
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		ep := newEndpointEntity(uuid.Must(uuid.NewV7()))
		cause := errors.New("delete failed")
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, ep.ID()).Return(ep, nil).Once()
		endpointRepo.EXPECT().Delete(mock.Anything, ep.ID()).Return(cause).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).Delete(context.Background(), &command.DeleteEndpointCommand{ID: ep.ID()})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestEndpointUseCase_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ep := newEndpointEntity(uuid.Must(uuid.NewV7()))
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, ep.ID()).Return(ep, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).GetByID(context.Background(), &query.GetEndpointByIDQuery{ID: ep.ID()})
		require.NoError(t, err)
		require.Equal(t, ep.ID(), got.ID)
		require.Equal(t, ep.Name(), got.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).GetByID(context.Background(), &query.GetEndpointByIDQuery{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})
}

func TestEndpointUseCase_ListByServiceID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		ep := newEndpointEntity(serviceID)
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return([]*entities.Endpoint{ep}, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).ListByServiceID(context.Background(), &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, ep.Path(), got[0].Path)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		cause := errors.New("list failed")
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return(nil, cause).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).ListByServiceID(context.Background(), &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestEndpointUseCase_List(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ep := newEndpointEntity(uuid.Must(uuid.NewV7()))
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindAll(mock.Anything).Return([]*entities.Endpoint{ep}, nil).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).List(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, ep.Name(), got[0].Name)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("list failed")
		endpointRepo := mocks.NewMockEndpointRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		endpointRepo.EXPECT().FindAll(mock.Anything).Return(nil, cause).Once()

		got, err := NewEndpointUseCase(endpointRepo, serviceRepo).List(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

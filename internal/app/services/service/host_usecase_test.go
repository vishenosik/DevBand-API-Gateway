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

func newHostEntity(serviceID uuid.UUID) *entities.Host {
	return entities.NewHost(entities.HostVariants{
		ServiceID: serviceID,
		Value:     "10.0.0.1",
		SortOrder: 1,
		Enabled:   true,
	})
}

func validCreateHostCommand(serviceID uuid.UUID) *command.CreateHostCommand {
	return &command.CreateHostCommand{
		ServiceID: serviceID,
		Value:     "10.0.0.1",
		SortOrder: 1,
		Enabled:   true,
	}
}

func TestHostUseCase_Create(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		created := newHostEntity(svc.ID())
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		hostRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Create(context.Background(), validCreateHostCommand(svc.ID()))
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
		require.Equal(t, created.ServiceID(), got.ServiceID)
		require.Equal(t, created.Value(), got.Value)
		require.Equal(t, created.SortOrder(), got.SortOrder)
		require.Equal(t, created.Enabled(), got.Enabled)
	})

	t.Run("service not found", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, serviceID).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Create(context.Background(), validCreateHostCommand(serviceID))
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		hostRepo.AssertNotCalled(t, "Create")
	})

	t.Run("validation fail", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()

		cmd := validCreateHostCommand(svc.ID())
		cmd.Value = ""
		got, err := NewHostUseCase(hostRepo, serviceRepo).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		hostRepo.AssertNotCalled(t, "Create")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		cause := errors.New("insert failed")
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		serviceRepo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		hostRepo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Create(context.Background(), validCreateHostCommand(svc.ID()))
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestHostUseCase_Update(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		current := newHostEntity(uuid.Must(uuid.NewV7()))
		updated := entities.NewHost(entities.HostVariants{
			ServiceID: current.ServiceID(),
			Value:     "10.0.0.2",
			SortOrder: 2,
			Enabled:   false,
		})
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		hostRepo.EXPECT().Update(mock.Anything, mock.Anything).Return(updated, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Update(context.Background(), &command.UpdateHostCommand{
			ID:        current.ID(),
			Value:     "10.0.0.2",
			SortOrder: 2,
			Enabled:   false,
		})
		require.NoError(t, err)
		require.Equal(t, updated.Value(), got.Value)
		require.Equal(t, int32(2), got.SortOrder)
		require.False(t, got.Enabled)
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Update(context.Background(), &command.UpdateHostCommand{
			ID:    id,
			Value: "10.0.0.1",
		})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		hostRepo.AssertNotCalled(t, "Update")
	})

	t.Run("validation fail", func(t *testing.T) {
		t.Parallel()

		current := newHostEntity(uuid.Must(uuid.NewV7()))
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Update(context.Background(), &command.UpdateHostCommand{
			ID:    current.ID(),
			Value: "",
		})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		hostRepo.AssertNotCalled(t, "Update")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		current := newHostEntity(uuid.Must(uuid.NewV7()))
		cause := errors.New("update failed")
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		hostRepo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Update(context.Background(), &command.UpdateHostCommand{
			ID:        current.ID(),
			Value:     "10.0.0.1",
			SortOrder: 1,
			Enabled:   true,
		})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestHostUseCase_Delete(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		host := newHostEntity(uuid.Must(uuid.NewV7()))
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, host.ID()).Return(host, nil).Once()
		hostRepo.EXPECT().Delete(mock.Anything, host.ID()).Return(nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Delete(context.Background(), &command.DeleteHostCommand{ID: host.ID()})
		require.NoError(t, err)
		require.True(t, got.Success)
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Delete(context.Background(), &command.DeleteHostCommand{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		hostRepo.AssertNotCalled(t, "Delete")
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		host := newHostEntity(uuid.Must(uuid.NewV7()))
		cause := errors.New("delete failed")
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, host.ID()).Return(host, nil).Once()
		hostRepo.EXPECT().Delete(mock.Anything, host.ID()).Return(cause).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).Delete(context.Background(), &command.DeleteHostCommand{ID: host.ID()})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestHostUseCase_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		host := newHostEntity(uuid.Must(uuid.NewV7()))
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, host.ID()).Return(host, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).GetByID(context.Background(), &query.GetHostByIDQuery{ID: host.ID()})
		require.NoError(t, err)
		require.Equal(t, host.ID(), got.ID)
		require.Equal(t, host.Value(), got.Value)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).GetByID(context.Background(), &query.GetHostByIDQuery{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})
}

func TestHostUseCase_ListByServiceID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		host := newHostEntity(serviceID)
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return([]*entities.Host{host}, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).ListByServiceID(context.Background(), &query.GetHostsByServiceIDQuery{ServiceID: serviceID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, host.ID(), got[0].ID)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		serviceID := uuid.Must(uuid.NewV7())
		cause := errors.New("list failed")
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindByServiceID(mock.Anything, serviceID).Return(nil, cause).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).ListByServiceID(context.Background(), &query.GetHostsByServiceIDQuery{ServiceID: serviceID})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestHostUseCase_List(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		host := newHostEntity(uuid.Must(uuid.NewV7()))
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindAll(mock.Anything).Return([]*entities.Host{host}, nil).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).List(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, host.Value(), got[0].Value)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("list failed")
		hostRepo := mocks.NewMockHostRepository(t)
		serviceRepo := mocks.NewMockServiceRepository(t)
		hostRepo.EXPECT().FindAll(mock.Anything).Return(nil, cause).Once()

		got, err := NewHostUseCase(hostRepo, serviceRepo).List(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

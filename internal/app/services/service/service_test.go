package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	appmocks "github.com/vishenosik/devband-api-gateway/internal/app/interfaces/mocks"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func newUseCase(
	t *testing.T,
	repo repositories.ServiceRepository,
	hosts interfaces.HostUseCase,
	endpoints interfaces.EndpointUseCase,
) interfaces.ServiceUseCase {
	t.Helper()
	return newUseCaseWithGroups(t, repo, mocks.NewMockGroupRepository(t), hosts, endpoints)
}

func newUseCaseWithGroups(
	t *testing.T,
	repo repositories.ServiceRepository,
	groups repositories.GroupRepository,
	hosts interfaces.HostUseCase,
	endpoints interfaces.EndpointUseCase,
) interfaces.ServiceUseCase {
	t.Helper()
	if hosts == nil {
		hosts = appmocks.NewMockHostUseCase(t)
	}
	if endpoints == nil {
		endpoints = appmocks.NewMockEndpointUseCase(t)
	}
	if groups == nil {
		groups = mocks.NewMockGroupRepository(t)
	}
	return NewServiceUseCase(repo, groups, hosts, endpoints, nopTxManager{}, 50)
}

func expectAliveBelowLimit(repo *mocks.MockServiceRepository) {
	repo.EXPECT().CountAlive(mock.Anything).Return(int64(0), nil).Once()
}

func validServiceVariants() entities.ServiceVariants {
	return entities.ServiceVariants{
		Name:         "api-gateway",
		Description:  "public API",
		Enabled:      true,
		PingTimeout:  time.Second,
		PollInterval: time.Minute,
	}
}

func newServiceEntity() *entities.Service {
	return entities.NewService(validServiceVariants())
}

func sampleChildren() ([]command.ServiceHostInput, []command.ServiceEndpointInput) {
	return []command.ServiceHostInput{
		{Value: "https://example.com", SortOrder: 0, Enabled: true},
	}, []command.ServiceEndpointInput{
		{Name: "health", Path: "/health", Enabled: true},
	}
}

func validCreateServiceCommand() *command.CreateServiceCommand {
	hosts, endpoints := sampleChildren()
	return &command.CreateServiceCommand{
		Name:            "api-gateway",
		Description:     "public API",
		Enabled:         true,
		PingTimeoutMs:   1000,
		PollIntervalSec: 60,
		Hosts:           hosts,
		Endpoints:       endpoints,
	}
}

func validUpdateServiceCommand(id uuid.UUID) *command.UpdateServiceCommand {
	hosts, endpoints := sampleChildren()
	return &command.UpdateServiceCommand{
		ID:              id,
		Name:            new("api-gateway-2"),
		Description:     new("updated"),
		Enabled:         new(false),
		PingTimeoutMs:   new(int32(2000)),
		PollIntervalSec: new(int32(30)),
		Hosts:           hosts,
		Endpoints:       endpoints,
	}
}

func TestServiceUseCase_Create(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		created := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.MatchedBy(func(cmd *command.CreateHostCommand) bool {
			return cmd.ServiceID == created.ID() && cmd.Value == "https://example.com"
		})).Return(&common.HostResult{ID: uuid.New(), ServiceID: created.ID()}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.MatchedBy(func(cmd *command.CreateEndpointCommand) bool {
			return cmd.ServiceID == created.ID() && cmd.Name == "health" && cmd.Path == "/health"
		})).Return(&common.EndpointResult{ID: uuid.New(), ServiceID: created.ID()}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Create(context.Background(), validCreateServiceCommand())
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
		require.Equal(t, created.Name(), got.Name)
		require.Equal(t, created.Description(), got.Description)
		require.Equal(t, created.Enabled(), got.Enabled)
		require.Equal(t, int32(created.PingTimeout().Milliseconds()), got.PingTimeoutMs)
		require.Equal(t, int32(created.PollInterval().Seconds()), got.PollIntervalSec)
		require.Equal(t, created.CreatedAt(), got.CreatedAt)
		require.Equal(t, created.UpdatedAt(), got.UpdatedAt)
	})

	t.Run("ignores client host and endpoint ids", func(t *testing.T) {
		t.Parallel()

		created := newServiceEntity()
		clientHostID := uuid.Must(uuid.NewV7())
		clientEndpointID := uuid.Must(uuid.NewV7())
		cmd := validCreateServiceCommand()
		cmd.Hosts[0].ID = &clientHostID
		cmd.Endpoints[0].ID = &clientEndpointID

		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.HostResult{}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.EndpointResult{}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Create(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
	})

	t.Run("rejects empty hosts", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		cmd := validCreateServiceCommand()
		cmd.Hosts = nil

		got, err := newUseCase(t, repo, nil, nil).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("rejects duplicate endpoint names", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		cmd := validCreateServiceCommand()
		cmd.Endpoints = append(cmd.Endpoints, command.ServiceEndpointInput{Name: "health", Path: "/ready", Enabled: true})

		got, err := newUseCase(t, repo, nil, nil).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("invalid name", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		cmd := validCreateServiceCommand()
		cmd.Name = ""

		got, err := newUseCase(t, repo, nil, nil).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("db down")
		repo := mocks.NewMockServiceRepository(t)
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := newUseCase(t, repo, nil, nil).Create(context.Background(), validCreateServiceCommand())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("host create error skips remaining children", func(t *testing.T) {
		t.Parallel()

		created := newServiceEntity()
		cause := errors.New("host failed")
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Create(context.Background(), validCreateServiceCommand())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
		endpoints.AssertNotCalled(t, "Create")
	})

	t.Run("allows duplicate name", func(t *testing.T) {
		t.Parallel()

		created := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.HostResult{}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.EndpointResult{}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Create(context.Background(), validCreateServiceCommand())
		require.NoError(t, err)
		require.Equal(t, created.Name(), got.Name)
		repo.AssertCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("rejects when service limit reached", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().CountAlive(mock.Anything).Return(int64(50), nil).Once()

		got, err := newUseCase(t, repo, nil, nil).Create(context.Background(), validCreateServiceCommand())
		require.ErrorIs(t, err, xerrors.ServiceLimitReachedError(50))
		require.ErrorContains(t, err, "service limit reached (50)")
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("allows create at count max-1", func(t *testing.T) {
		t.Parallel()

		created := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().CountAlive(mock.Anything).Return(int64(49), nil).Once()
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.HostResult{}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.EndpointResult{}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Create(context.Background(), validCreateServiceCommand())
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
	})
}

func TestServiceUseCase_Update(t *testing.T) {
	t.Parallel()

	t.Run("success replace creates missing children", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		updated := entities.NewService(entities.ServiceVariants{
			Name:         "api-gateway-2",
			Description:  "updated",
			Enabled:      false,
			PingTimeout:  2 * time.Second,
			PollInterval: 30 * time.Second,
		})
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(updated, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, &query.GetHostsByServiceIDQuery{ServiceID: current.ID()}).
			Return([]*common.HostResult{}, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.HostResult{}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, &query.GetEndpointsByServiceIDQuery{ServiceID: current.ID()}).
			Return([]*common.EndpointResult{}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.EndpointResult{}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Update(context.Background(), validUpdateServiceCommand(current.ID()))
		require.NoError(t, err)
		require.Equal(t, updated.ID(), got.ID)
		require.Equal(t, updated.Name(), got.Name)
		require.Equal(t, updated.Description(), got.Description)
		require.False(t, got.Enabled)
		require.Equal(t, int32(2000), got.PingTimeoutMs)
		require.Equal(t, int32(30), got.PollIntervalSec)
	})

	t.Run("partial name update keeps current scalars and children", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		wantDesc := current.Description()
		wantEnabled := current.Enabled()
		wantPing := int32(current.PingTimeout().Milliseconds())
		wantPoll := int32(current.PollInterval().Seconds())

		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(current, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Update(context.Background(), &command.UpdateServiceCommand{
			ID:   current.ID(),
			Name: new("api-gateway-2"),
		})
		require.NoError(t, err)
		require.Equal(t, current.ID(), got.ID)
		require.Equal(t, "api-gateway-2", got.Name)
		require.Equal(t, wantDesc, got.Description)
		require.Equal(t, wantEnabled, got.Enabled)
		require.Equal(t, wantPing, got.PingTimeoutMs)
		require.Equal(t, wantPoll, got.PollIntervalSec)
		hosts.AssertNotCalled(t, "ListByServiceID")
		hosts.AssertNotCalled(t, "Create")
		hosts.AssertNotCalled(t, "Delete")
		endpoints.AssertNotCalled(t, "ListByServiceID")
		endpoints.AssertNotCalled(t, "Create")
		endpoints.AssertNotCalled(t, "Delete")
	})

	t.Run("diffs existing children", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		keepHostID := uuid.Must(uuid.NewV7())
		dropHostID := uuid.Must(uuid.NewV7())
		keepEndpointID := uuid.Must(uuid.NewV7())
		dropEndpointID := uuid.Must(uuid.NewV7())

		cmd := validUpdateServiceCommand(current.ID())
		cmd.Hosts = []command.ServiceHostInput{
			{ID: &keepHostID, Value: "https://kept.example", SortOrder: 1, Enabled: false},
			{Value: "https://new.example", SortOrder: 2, Enabled: true},
		}
		cmd.Endpoints = []command.ServiceEndpointInput{
			{ID: &keepEndpointID, Name: "health", Path: "/healthz", Enabled: true},
			{Name: "ready", Path: "/ready", Enabled: true},
		}

		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(current, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{
			{ID: keepHostID, ServiceID: current.ID()},
			{ID: dropHostID, ServiceID: current.ID()},
		}, nil).Once()
		hosts.EXPECT().Update(mock.Anything, &command.UpdateHostCommand{
			ID: keepHostID, Value: "https://kept.example", SortOrder: 1, Enabled: false,
		}).Return(&common.HostResult{ID: keepHostID}, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.MatchedBy(func(cmd *command.CreateHostCommand) bool {
			return cmd.Value == "https://new.example"
		})).Return(&common.HostResult{}, nil).Once()
		hosts.EXPECT().Delete(mock.Anything, &command.DeleteHostCommand{ID: dropHostID}).
			Return(&common.DeleteResult{Success: true}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.EndpointResult{
			{ID: keepEndpointID, ServiceID: current.ID()},
			{ID: dropEndpointID, ServiceID: current.ID()},
		}, nil).Once()
		endpoints.EXPECT().Update(mock.Anything, &command.UpdateEndpointCommand{
			ID: keepEndpointID, Name: "health", Path: "/healthz", Enabled: true,
		}).Return(&common.EndpointResult{ID: keepEndpointID}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.MatchedBy(func(cmd *command.CreateEndpointCommand) bool {
			return cmd.Name == "ready"
		})).Return(&common.EndpointResult{}, nil).Once()
		endpoints.EXPECT().Delete(mock.Anything, &command.DeleteEndpointCommand{ID: dropEndpointID}).
			Return(&common.DeleteResult{Success: true}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Update(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, current.ID(), got.ID)
	})

	t.Run("rejects foreign host id", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		foreignID := uuid.Must(uuid.NewV7())
		cmd := validUpdateServiceCommand(current.ID())
		cmd.Hosts[0].ID = &foreignID

		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(current, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{}, nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Update(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		hosts.AssertNotCalled(t, "Update")
		endpoints.AssertNotCalled(t, "ListByServiceID")
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newUseCase(t, repo, nil, nil).Update(context.Background(), validUpdateServiceCommand(id))
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Update")
	})

	t.Run("invalid update", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()

		cmd := validUpdateServiceCommand(current.ID())
		cmd.Name = new("")
		got, err := newUseCase(t, repo, nil, nil).Update(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Update")
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		cause := errors.New("update failed")
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, cause).Once()

		got, err := newUseCase(t, repo, nil, nil).Update(context.Background(), validUpdateServiceCommand(current.ID()))
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})

	t.Run("rejects empty endpoints", func(t *testing.T) {
		t.Parallel()

		current := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		cmd := validUpdateServiceCommand(current.ID())
		cmd.Endpoints = []command.ServiceEndpointInput{}

		got, err := newUseCase(t, repo, nil, nil).Update(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "FindByID")
	})
}

func TestServiceUseCase_Delete(t *testing.T) {
	t.Parallel()

	t.Run("success deletes children first", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		hostID := uuid.Must(uuid.NewV7())
		endpointID := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, &query.GetHostsByServiceIDQuery{ServiceID: svc.ID()}).
			Return([]*common.HostResult{{ID: hostID, ServiceID: svc.ID()}}, nil).Once()
		hosts.EXPECT().Delete(mock.Anything, &command.DeleteHostCommand{ID: hostID}).
			Return(&common.DeleteResult{Success: true}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, &query.GetEndpointsByServiceIDQuery{ServiceID: svc.ID()}).
			Return([]*common.EndpointResult{{ID: endpointID, ServiceID: svc.ID()}}, nil).Once()
		endpoints.EXPECT().Delete(mock.Anything, &command.DeleteEndpointCommand{ID: endpointID}).
			Return(&common.DeleteResult{Success: true}, nil).Once()
		repo.EXPECT().Delete(mock.Anything, svc.ID()).Return(nil).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Delete(context.Background(), &command.DeleteServiceCommand{ID: svc.ID()})
		require.NoError(t, err)
		require.True(t, got.Success)
	})

	t.Run("find not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newUseCase(t, repo, nil, nil).Delete(context.Background(), &command.DeleteServiceCommand{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Delete")
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		cause := errors.New("delete failed")
		repo := mocks.NewMockServiceRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		repo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()
		hosts.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.HostResult{}, nil).Once()
		endpoints.EXPECT().ListByServiceID(mock.Anything, mock.Anything).Return([]*common.EndpointResult{}, nil).Once()
		repo.EXPECT().Delete(mock.Anything, svc.ID()).Return(cause).Once()

		got, err := newUseCase(t, repo, hosts, endpoints).Delete(context.Background(), &command.DeleteServiceCommand{ID: svc.ID()})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestServiceUseCase_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, svc.ID()).Return(svc, nil).Once()

		got, err := newUseCase(t, repo, nil, nil).GetByID(context.Background(), &query.GetServiceByIDQuery{ID: svc.ID()})
		require.NoError(t, err)
		require.Equal(t, svc.ID(), got.ID)
		require.Equal(t, svc.Name(), got.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newUseCase(t, repo, nil, nil).GetByID(context.Background(), &query.GetServiceByIDQuery{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})
}

func TestServiceUseCase_GetByName(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByName(mock.Anything, svc.Name()).Return(svc, nil).Once()

		got, err := newUseCase(t, repo, nil, nil).GetByName(context.Background(), &query.GetServiceByNameQuery{Name: svc.Name()})
		require.NoError(t, err)
		require.Equal(t, svc.ID(), got.ID)
		require.Equal(t, svc.Name(), got.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindByName(mock.Anything, "missing").Return(nil, xerrors.ErrNotFound).Once()

		got, err := newUseCase(t, repo, nil, nil).GetByName(context.Background(), &query.GetServiceByNameQuery{Name: "missing"})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})
}

func TestServiceUseCase_List(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		first := newServiceEntity()
		second := entities.NewService(entities.ServiceVariants{
			Name:         "auth",
			Enabled:      true,
			PingTimeout:  time.Second,
			PollInterval: time.Minute,
		})
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return([]*entities.Service{first, second}, nil).Once()

		got, err := newUseCase(t, repo, nil, nil).List(context.Background(), nil)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, first.ID(), got[0].ID)
		require.Equal(t, second.Name(), got[1].Name)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return([]*entities.Service{}, nil).Once()

		got, err := newUseCase(t, repo, nil, nil).List(context.Background(), nil)
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("list failed")
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return(nil, cause).Once()

		got, err := newUseCase(t, repo, nil, nil).List(context.Background(), nil)
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

func TestServiceUseCase_ListHostsAndEndpoints(t *testing.T) {
	t.Parallel()

	serviceID := uuid.Must(uuid.NewV7())
	repo := mocks.NewMockServiceRepository(t)
	hosts := appmocks.NewMockHostUseCase(t)
	endpoints := appmocks.NewMockEndpointUseCase(t)
	hostItems := []*common.HostResult{{ID: uuid.Must(uuid.NewV7()), ServiceID: serviceID}}
	endpointItems := []*common.EndpointResult{{ID: uuid.Must(uuid.NewV7()), ServiceID: serviceID}}
	hosts.EXPECT().ListByServiceID(mock.Anything, &query.GetHostsByServiceIDQuery{ServiceID: serviceID}).
		Return(hostItems, nil).Once()
	endpoints.EXPECT().ListByServiceID(mock.Anything, &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID}).
		Return(endpointItems, nil).Once()

	uc := newUseCase(t, repo, hosts, endpoints)
	gotHosts, err := uc.ListHosts(context.Background(), &query.GetHostsByServiceIDQuery{ServiceID: serviceID})
	require.NoError(t, err)
	require.Equal(t, hostItems, gotHosts)

	gotEndpoints, err := uc.ListEndpoints(context.Background(), &query.GetEndpointsByServiceIDQuery{ServiceID: serviceID})
	require.NoError(t, err)
	require.Equal(t, endpointItems, gotEndpoints)
}

func TestServiceUseCase_GroupAssignment(t *testing.T) {
	t.Parallel()

	t.Run("create with group id", func(t *testing.T) {
		t.Parallel()
		groupID := uuid.Must(uuid.NewV7())
		variants := validServiceVariants()
		variants.GroupID = &groupID
		created := entities.NewService(variants)

		repo := mocks.NewMockServiceRepository(t)
		groups := mocks.NewMockGroupRepository(t)
		hosts := appmocks.NewMockHostUseCase(t)
		endpoints := appmocks.NewMockEndpointUseCase(t)
		groups.EXPECT().FindByID(mock.Anything, groupID).Return(entities.NewGroup(entities.GroupVariants{Name: "core"}), nil).Once()
		expectAliveBelowLimit(repo)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()
		hosts.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.HostResult{}, nil).Once()
		endpoints.EXPECT().Create(mock.Anything, mock.Anything).Return(&common.EndpointResult{}, nil).Once()

		cmd := validCreateServiceCommand()
		cmd.GroupID = &groupID
		got, err := newUseCaseWithGroups(t, repo, groups, hosts, endpoints).Create(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, &groupID, got.GroupID)
	})

	t.Run("create rejects unknown group", func(t *testing.T) {
		t.Parallel()
		groupID := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		groups := mocks.NewMockGroupRepository(t)
		groups.EXPECT().FindByID(mock.Anything, groupID).Return(nil, xerrors.ErrNotFound).Once()

		cmd := validCreateServiceCommand()
		cmd.GroupID = &groupID
		got, err := newUseCaseWithGroups(t, repo, groups, nil, nil).Create(context.Background(), cmd)
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("update assigns group", func(t *testing.T) {
		t.Parallel()
		current := newServiceEntity()
		groupID := uuid.Must(uuid.NewV7())
		updatedVariants := validServiceVariants()
		updatedVariants.GroupID = &groupID
		updated := entities.NewService(updatedVariants)

		repo := mocks.NewMockServiceRepository(t)
		groups := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		groups.EXPECT().FindByID(mock.Anything, groupID).Return(entities.NewGroup(entities.GroupVariants{Name: "core"}), nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(updated, nil).Once()

		got, err := newUseCaseWithGroups(t, repo, groups, nil, nil).Update(context.Background(), &command.UpdateServiceCommand{
			ID:      current.ID(),
			GroupID: command.OptionalGroupID{Set: true, Value: &groupID},
		})
		require.NoError(t, err)
		require.Equal(t, &groupID, got.GroupID)
	})

	t.Run("update clears group", func(t *testing.T) {
		t.Parallel()
		groupID := uuid.Must(uuid.NewV7())
		variants := validServiceVariants()
		variants.GroupID = &groupID
		current := entities.NewService(variants)
		cleared := entities.NewService(validServiceVariants())

		repo := mocks.NewMockServiceRepository(t)
		groups := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(cleared, nil).Once()

		got, err := newUseCaseWithGroups(t, repo, groups, nil, nil).Update(context.Background(), &command.UpdateServiceCommand{
			ID:      current.ID(),
			GroupID: command.OptionalGroupID{Set: true, Value: nil},
		})
		require.NoError(t, err)
		require.Nil(t, got.GroupID)
		groups.AssertNotCalled(t, "FindByID")
	})

	t.Run("update rejects unknown group", func(t *testing.T) {
		t.Parallel()
		current := newServiceEntity()
		groupID := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockServiceRepository(t)
		groups := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		groups.EXPECT().FindByID(mock.Anything, groupID).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newUseCaseWithGroups(t, repo, groups, nil, nil).Update(context.Background(), &command.UpdateServiceCommand{
			ID:      current.ID(),
			GroupID: command.OptionalGroupID{Set: true, Value: &groupID},
		})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Update")
	})

	t.Run("list by group id", func(t *testing.T) {
		t.Parallel()
		groupID := uuid.Must(uuid.NewV7())
		svc := newServiceEntity()
		repo := mocks.NewMockServiceRepository(t)
		repo.EXPECT().FindAllByGroupID(mock.Anything, groupID).Return([]*entities.Service{svc}, nil).Once()

		got, err := newUseCase(t, repo, nil, nil).List(context.Background(), &query.ListServicesQuery{GroupID: &groupID})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, svc.ID(), got[0].ID)
		repo.AssertNotCalled(t, "FindAll")
	})
}

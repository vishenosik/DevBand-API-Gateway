package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func newGroupUseCase(
	t *testing.T,
	groups repositories.GroupRepository,
	services repositories.ServiceRepository,
) interfaces.GroupUseCase {
	t.Helper()
	if services == nil {
		services = mocks.NewMockServiceRepository(t)
	}
	return NewGroupUseCase(groups, services, nopTxManager{})
}

func newGroupEntity() *entities.Group {
	return entities.NewGroup(entities.GroupVariants{
		Name:        "core",
		Description: "core services",
	})
}

func TestGroupUseCase_Create(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		created := newGroupEntity()
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()

		got, err := newGroupUseCase(t, repo, nil).Create(context.Background(), &command.CreateGroupCommand{
			Name:        "core",
			Description: "core services",
		})
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
		require.Equal(t, created.Name(), got.Name)
		require.Equal(t, created.Description(), got.Description)
	})

	t.Run("invalid name", func(t *testing.T) {
		t.Parallel()
		repo := mocks.NewMockGroupRepository(t)
		got, err := newGroupUseCase(t, repo, nil).Create(context.Background(), &command.CreateGroupCommand{Name: ""})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})

	t.Run("duplicate name conflict", func(t *testing.T) {
		t.Parallel()
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil, xerrors.ErrConflict).Once()

		got, err := newGroupUseCase(t, repo, nil).Create(context.Background(), &command.CreateGroupCommand{Name: "core"})
		require.ErrorIs(t, err, xerrors.ErrConflict)
		require.Nil(t, got)
	})
}

func TestGroupUseCase_Update(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		current := newGroupEntity()
		updated := entities.NewGroup(entities.GroupVariants{Name: "renamed", Description: "new"})
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		repo.EXPECT().Update(mock.Anything, mock.Anything).Return(updated, nil).Once()

		got, err := newGroupUseCase(t, repo, nil).Update(context.Background(), &command.UpdateGroupCommand{
			ID:          current.ID(),
			Name:        new("renamed"),
			Description: new("new"),
		})
		require.NoError(t, err)
		require.Equal(t, updated.Name(), got.Name)
		require.Equal(t, updated.Description(), got.Description)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		id := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newGroupUseCase(t, repo, nil).Update(context.Background(), &command.UpdateGroupCommand{ID: id, Name: new("x")})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Update")
	})
}

func TestGroupUseCase_Delete(t *testing.T) {
	t.Parallel()

	t.Run("unsets services then soft-deletes", func(t *testing.T) {
		t.Parallel()
		g := newGroupEntity()
		groups := mocks.NewMockGroupRepository(t)
		services := mocks.NewMockServiceRepository(t)
		groups.EXPECT().FindByID(mock.Anything, g.ID()).Return(g, nil).Once()
		services.EXPECT().ClearGroupID(mock.Anything, g.ID()).Return(nil).Once()
		groups.EXPECT().Delete(mock.Anything, g.ID()).Return(nil).Once()

		got, err := newGroupUseCase(t, groups, services).Delete(context.Background(), &command.DeleteGroupCommand{ID: g.ID()})
		require.NoError(t, err)
		require.True(t, got.Success)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		id := uuid.Must(uuid.NewV7())
		groups := mocks.NewMockGroupRepository(t)
		services := mocks.NewMockServiceRepository(t)
		groups.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newGroupUseCase(t, groups, services).Delete(context.Background(), &command.DeleteGroupCommand{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		services.AssertNotCalled(t, "ClearGroupID")
		groups.AssertNotCalled(t, "Delete")
	})

	t.Run("clear group error", func(t *testing.T) {
		t.Parallel()
		g := newGroupEntity()
		cause := errors.New("clear failed")
		groups := mocks.NewMockGroupRepository(t)
		services := mocks.NewMockServiceRepository(t)
		groups.EXPECT().FindByID(mock.Anything, g.ID()).Return(g, nil).Once()
		services.EXPECT().ClearGroupID(mock.Anything, g.ID()).Return(cause).Once()

		got, err := newGroupUseCase(t, groups, services).Delete(context.Background(), &command.DeleteGroupCommand{ID: g.ID()})
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
		groups.AssertNotCalled(t, "Delete")
	})
}

func TestGroupUseCase_GetByID(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		g := newGroupEntity()
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, g.ID()).Return(g, nil).Once()

		got, err := newGroupUseCase(t, repo, nil).GetByID(context.Background(), &query.GetGroupByIDQuery{ID: g.ID()})
		require.NoError(t, err)
		require.Equal(t, g.ID(), got.ID)
		require.Equal(t, g.Name(), got.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		id := uuid.Must(uuid.NewV7())
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindByID(mock.Anything, id).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newGroupUseCase(t, repo, nil).GetByID(context.Background(), &query.GetGroupByIDQuery{ID: id})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
	})
}

func TestGroupUseCase_List(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		first := newGroupEntity()
		second := entities.NewGroup(entities.GroupVariants{Name: "edge"})
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return([]*entities.Group{first, second}, nil).Once()

		got, err := newGroupUseCase(t, repo, nil).List(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, first.ID(), got[0].ID)
		require.Equal(t, second.Name(), got[1].Name)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return([]*entities.Group{}, nil).Once()

		got, err := newGroupUseCase(t, repo, nil).List(context.Background())
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()
		cause := errors.New("list failed")
		repo := mocks.NewMockGroupRepository(t)
		repo.EXPECT().FindAll(mock.Anything).Return(nil, cause).Once()

		got, err := newGroupUseCase(t, repo, nil).List(context.Background())
		require.ErrorIs(t, err, cause)
		require.Nil(t, got)
	})
}

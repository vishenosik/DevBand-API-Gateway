package publisher

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	appmocks "github.com/vishenosik/devband-api-gateway/internal/app/interfaces/mocks"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
)

func newWrapper(t *testing.T) (*serviceUseCase, *appmocks.MockServiceUseCase, *mocks.MockEventPub) {
	t.Helper()
	inner := appmocks.NewMockServiceUseCase(t)
	pub := mocks.NewMockEventPub(t)
	return NewServiceUseCase(inner, pub).(*serviceUseCase), inner, pub
}

func matchServiceUpdated(id uuid.UUID) any {
	return mock.MatchedBy(func(e events.DomainEvent) bool {
		ev, ok := e.(events.ServiceUpdated)
		return ok && ev.ServiceID() == id
	})
}

func TestServiceUseCase_Create(t *testing.T) {
	t.Parallel()

	cmd := &command.CreateServiceCommand{Name: "api-gateway"}
	id := uuid.New()
	result := &common.ServiceResult{ID: id, Name: "api-gateway"}

	t.Run("success publishes ServiceUpdated", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		inner.EXPECT().Create(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(nil).Once()

		got, err := uc.Create(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, result, got)
	})

	t.Run("inner error does not publish", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		innerErr := errors.New("create failed")
		inner.EXPECT().Create(mock.Anything, cmd).Return(nil, innerErr).Once()

		got, err := uc.Create(context.Background(), cmd)
		require.ErrorIs(t, err, innerErr)
		require.Nil(t, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("publish error is wrapped and result is kept", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		pubErr := errors.New("bus down")
		inner.EXPECT().Create(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(pubErr).Once()

		got, err := uc.Create(context.Background(), cmd)
		require.ErrorIs(t, err, pubErr)
		require.ErrorContains(t, err, "publish service.updated")
		require.Equal(t, result, got)
	})
}

func TestServiceUseCase_Update(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	cmd := &command.UpdateServiceCommand{ID: id}
	result := &common.ServiceResult{ID: id, Name: "api-gateway"}

	t.Run("success publishes ServiceUpdated", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		inner.EXPECT().Update(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(nil).Once()

		got, err := uc.Update(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, result, got)
	})

	t.Run("inner error does not publish", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		innerErr := errors.New("update failed")
		inner.EXPECT().Update(mock.Anything, cmd).Return(nil, innerErr).Once()

		got, err := uc.Update(context.Background(), cmd)
		require.ErrorIs(t, err, innerErr)
		require.Nil(t, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("publish error is wrapped and result is kept", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		pubErr := errors.New("bus down")
		inner.EXPECT().Update(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(pubErr).Once()

		got, err := uc.Update(context.Background(), cmd)
		require.ErrorIs(t, err, pubErr)
		require.ErrorContains(t, err, "publish service.updated")
		require.Equal(t, result, got)
	})
}

func TestServiceUseCase_Delete(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	cmd := &command.DeleteServiceCommand{ID: id}
	result := &common.DeleteResult{Success: true}

	t.Run("success publishes ServiceUpdated with command ID", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		inner.EXPECT().Delete(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(nil).Once()

		got, err := uc.Delete(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, result, got)
	})

	t.Run("inner error does not publish", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		innerErr := errors.New("delete failed")
		inner.EXPECT().Delete(mock.Anything, cmd).Return(nil, innerErr).Once()

		got, err := uc.Delete(context.Background(), cmd)
		require.ErrorIs(t, err, innerErr)
		require.Nil(t, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("publish error is wrapped and result is kept", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		pubErr := errors.New("bus down")
		inner.EXPECT().Delete(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchServiceUpdated(id)).Return(pubErr).Once()

		got, err := uc.Delete(context.Background(), cmd)
		require.ErrorIs(t, err, pubErr)
		require.ErrorContains(t, err, "publish service.updated")
		require.Equal(t, result, got)
	})
}

func TestServiceUseCase_readsDoNotPublish(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	result := &common.ServiceResult{ID: id, Name: "api-gateway"}

	t.Run("GetByID delegates", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		q := &query.GetServiceByIDQuery{ID: id}
		inner.EXPECT().GetByID(mock.Anything, q).Return(result, nil).Once()

		got, err := uc.GetByID(context.Background(), q)
		require.NoError(t, err)
		require.Equal(t, result, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})

	t.Run("List delegates", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWrapper(t)
		list := []*common.ServiceResult{result}
		inner.EXPECT().List(mock.Anything, mock.Anything).Return(list, nil).Once()

		got, err := uc.List(context.Background(), nil)
		require.NoError(t, err)
		require.Equal(t, list, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})
}

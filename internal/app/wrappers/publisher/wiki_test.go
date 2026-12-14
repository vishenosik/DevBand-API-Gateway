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
	"github.com/vishenosik/devband-api-gateway/internal/domain/events"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
)

func newWikiWrapper(t *testing.T) (*wikiUseCase, *appmocks.MockWikiUseCase, *mocks.MockEventPub) {
	t.Helper()
	inner := appmocks.NewMockWikiUseCase(t)
	pub := mocks.NewMockEventPub(t)
	return NewWikiUseCase(inner, pub).(*wikiUseCase), inner, pub
}

func matchWikiDocumentUpdated(id uuid.UUID) any {
	return mock.MatchedBy(func(e events.DomainEvent) bool {
		ev, ok := e.(events.WikiDocumentUpdated)
		return ok && ev.DocumentID() == id
	})
}

func matchWikiTreeUpdated() any {
	return mock.MatchedBy(func(e events.DomainEvent) bool {
		_, ok := e.(events.WikiTreeUpdated)
		return ok
	})
}

func TestWikiUseCase_UpdateDocument(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	cmd := &command.UpdateWikiDocumentCommand{ID: id}
	result := &common.WikiDocumentResult{ID: id, Title: "Overview"}

	t.Run("success publishes WikiDocumentUpdated only", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWikiWrapper(t)
		inner.EXPECT().UpdateDocument(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchWikiDocumentUpdated(id)).Return(nil).Once()

		got, err := uc.UpdateDocument(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, result, got)
		pub.AssertNotCalled(t, "Publish", matchWikiTreeUpdated())
	})

	t.Run("inner error does not publish", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWikiWrapper(t)
		innerErr := errors.New("update failed")
		inner.EXPECT().UpdateDocument(mock.Anything, cmd).Return(nil, innerErr).Once()

		got, err := uc.UpdateDocument(context.Background(), cmd)
		require.ErrorIs(t, err, innerErr)
		require.Nil(t, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})
}

func TestWikiUseCase_DeleteSection(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	cmd := &command.DeleteWikiSectionCommand{ID: id}
	result := &common.DeleteResult{Success: true}

	t.Run("success publishes WikiTreeUpdated", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWikiWrapper(t)
		inner.EXPECT().DeleteSection(mock.Anything, cmd).Return(result, nil).Once()
		pub.EXPECT().Publish(matchWikiTreeUpdated()).Return(nil).Once()

		got, err := uc.DeleteSection(context.Background(), cmd)
		require.NoError(t, err)
		require.Equal(t, result, got)
	})

	t.Run("inner error does not publish", func(t *testing.T) {
		t.Parallel()

		uc, inner, pub := newWikiWrapper(t)
		innerErr := errors.New("delete failed")
		inner.EXPECT().DeleteSection(mock.Anything, cmd).Return(nil, innerErr).Once()

		got, err := uc.DeleteSection(context.Background(), cmd)
		require.ErrorIs(t, err, innerErr)
		require.Nil(t, got)
		pub.AssertNotCalled(t, "Publish", mock.Anything)
	})
}

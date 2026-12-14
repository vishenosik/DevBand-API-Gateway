package wiki

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories/mocks"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type nopTxManager struct{}

func (nopTxManager) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func newWikiUseCase(
	t *testing.T,
	sections repositories.WikiSectionRepository,
	documents repositories.WikiDocumentRepository,
) interfaces.WikiUseCase {
	t.Helper()
	if documents == nil {
		documents = mocks.NewMockWikiDocumentRepository(t)
	}
	return New(sections, documents, nopTxManager{})
}

func newWikiSectionEntity() *entities.WikiSection {
	return entities.NewWikiSection(entities.WikiSectionVariants{
		Title:     "Architecture",
		SortOrder: 0,
	})
}

func newWikiDocumentEntity(sectionID uuid.UUID) *entities.WikiDocument {
	return entities.NewWikiDocument(entities.WikiDocumentVariants{
		SectionID: sectionID,
		Title:     "Overview",
		Content:   entities.DefaultWikiDocumentContent,
	})
}

func TestWikiUseCase_CreateSection(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		created := newWikiSectionEntity()
		repo := mocks.NewMockWikiSectionRepository(t)
		repo.EXPECT().MaxSortOrderByParent(mock.Anything, mock.Anything).Return(int32(-1), nil).Once()
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(created, nil).Once()

		got, err := newWikiUseCase(t, repo, nil).CreateSection(context.Background(), &command.CreateWikiSectionCommand{
			Title: "Architecture",
		})
		require.NoError(t, err)
		require.Equal(t, created.ID(), got.ID)
		require.Equal(t, created.Title(), got.Title)
		require.Equal(t, created.SortOrder(), got.SortOrder)
	})

	t.Run("empty title", func(t *testing.T) {
		t.Parallel()
		repo := mocks.NewMockWikiSectionRepository(t)
		repo.EXPECT().MaxSortOrderByParent(mock.Anything, mock.Anything).Return(int32(-1), nil).Once()

		got, err := newWikiUseCase(t, repo, nil).CreateSection(context.Background(), &command.CreateWikiSectionCommand{Title: ""})
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
		repo.AssertNotCalled(t, "Create")
	})
}

func TestWikiUseCase_CreateDocument(t *testing.T) {
	t.Parallel()

	t.Run("missing section not found", func(t *testing.T) {
		t.Parallel()
		sectionID := uuid.Must(uuid.NewV7())
		sections := mocks.NewMockWikiSectionRepository(t)
		documents := mocks.NewMockWikiDocumentRepository(t)
		sections.EXPECT().FindByID(mock.Anything, sectionID).Return(nil, xerrors.ErrNotFound).Once()

		got, err := newWikiUseCase(t, sections, documents).CreateDocument(context.Background(), &command.CreateWikiDocumentCommand{
			SectionID: sectionID,
			Title:     "Overview",
		})
		require.ErrorIs(t, err, xerrors.ErrNotFound)
		require.Nil(t, got)
		documents.AssertNotCalled(t, "Create")
	})
}

func TestWikiUseCase_UpdateDocument(t *testing.T) {
	t.Parallel()

	t.Run("patches content", func(t *testing.T) {
		t.Parallel()
		section := newWikiSectionEntity()
		current := newWikiDocumentEntity(section.ID())
		updatedContent := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi"}]}]}`
		updated := entities.NewWikiDocument(entities.WikiDocumentVariants{
			SectionID: current.SectionID(),
			Title:     current.Title(),
			Content:   updatedContent,
		})
		documents := mocks.NewMockWikiDocumentRepository(t)
		documents.EXPECT().FindByID(mock.Anything, current.ID()).Return(current, nil).Once()
		documents.EXPECT().Update(mock.Anything, mock.MatchedBy(func(doc entities.ValidatedWikiDocument) bool {
			return doc.Value.Content() == updatedContent && doc.Value.Title() == current.Title()
		})).Return(updated, nil).Once()

		got, err := newWikiUseCase(t, mocks.NewMockWikiSectionRepository(t), documents).UpdateDocument(
			context.Background(),
			&command.UpdateWikiDocumentCommand{
				ID:      current.ID(),
				Content: &updatedContent,
			},
		)
		require.NoError(t, err)
		require.Equal(t, updatedContent, got.Content)
		require.Equal(t, current.Title(), got.Title)
	})
}

func TestWikiUseCase_DeleteSection(t *testing.T) {
	t.Parallel()

	t.Run("cascade deletes descendants and documents", func(t *testing.T) {
		t.Parallel()
		root := newWikiSectionEntity()
		rootID := root.ID()
		childID := uuid.Must(uuid.NewV7())
		child := entities.NewWikiSection(entities.WikiSectionVariants{
			ParentID:  &rootID,
			Title:     "Nested",
			SortOrder: 0,
		}, entities.CreatedWikiSection(entities.Base{
			ID:        childID,
			CreatedAt: root.CreatedAt(),
			UpdatedAt: root.UpdatedAt(),
		}))
		sections := mocks.NewMockWikiSectionRepository(t)
		documents := mocks.NewMockWikiDocumentRepository(t)
		sections.EXPECT().FindByID(mock.Anything, root.ID()).Return(root, nil).Once()
		sections.EXPECT().FindAll(mock.Anything).Return([]*entities.WikiSection{root, child}, nil).Once()
		documents.EXPECT().DeleteBySectionIDs(mock.Anything, mock.MatchedBy(func(ids []uuid.UUID) bool {
			return containsUUID(ids, root.ID()) && containsUUID(ids, child.ID())
		})).Return(nil).Once()
		sections.EXPECT().DeleteByIDs(mock.Anything, mock.MatchedBy(func(ids []uuid.UUID) bool {
			return containsUUID(ids, root.ID()) && containsUUID(ids, child.ID())
		})).Return(nil).Once()

		got, err := newWikiUseCase(t, sections, documents).DeleteSection(
			context.Background(),
			&command.DeleteWikiSectionCommand{ID: root.ID()},
		)
		require.NoError(t, err)
		require.True(t, got.Success)
	})
}

func containsUUID(ids []uuid.UUID, want uuid.UUID) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

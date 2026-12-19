package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestWikiSectionFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	parentID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 6, 1, 9, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 6, 2, 9, 0, 0, 0, time.UTC)

	section := entities.NewWikiSection(entities.WikiSectionVariants{
		ParentID:  &parentID,
		Title:     "Guides",
		SortOrder: 2,
	}, entities.CreatedWikiSection(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.WikiSection
		want *common.WikiSectionResult
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields",
			in:   section,
			want: &common.WikiSectionResult{
				ID:        id,
				ParentID:  &parentID,
				Title:     "Guides",
				SortOrder: 2,
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, WikiSectionFromEntity(tc.in))
		})
	}
}

func TestWikiDocumentFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	sectionID := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 7, 1, 9, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 7, 2, 9, 0, 0, 0, time.UTC)
	content := entities.DefaultWikiDocumentContent

	doc := entities.NewWikiDocument(entities.WikiDocumentVariants{
		SectionID: sectionID,
		Title:     "Getting started",
		Content:   content,
	}, entities.CreatedWikiDocument(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Nil(t, WikiDocumentFromEntity(nil))
	got := WikiDocumentFromEntity(doc)
	require.Equal(t, &common.WikiDocumentResult{
		ID:        id,
		SectionID: sectionID,
		Title:     "Getting started",
		Content:   content,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, got)
}

func TestWikiDocumentSummaryFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	sectionID := uuid.Must(uuid.NewV7())
	updatedAt := time.Date(2024, 7, 2, 9, 0, 0, 0, time.UTC)

	doc := entities.NewWikiDocument(entities.WikiDocumentVariants{
		SectionID: sectionID,
		Title:     "Summary only",
		Content:   entities.DefaultWikiDocumentContent,
	}, entities.CreatedWikiDocument(entities.Base{
		ID:        id,
		CreatedAt: updatedAt,
		UpdatedAt: updatedAt,
	}))

	require.Nil(t, WikiDocumentSummaryFromEntity(nil))
	got := WikiDocumentSummaryFromEntity(doc)
	require.Equal(t, id, got.ID)
	require.Equal(t, sectionID, got.SectionID)
	require.Equal(t, "Summary only", got.Title)
	require.Equal(t, updatedAt, got.UpdatedAt)
}

func TestWikiTreeFromEntities(t *testing.T) {
	t.Parallel()

	section := entities.NewWikiSection(entities.WikiSectionVariants{Title: "Root", SortOrder: 0})
	sectionID := section.ID()
	doc := entities.NewWikiDocument(entities.WikiDocumentVariants{
		SectionID: sectionID,
		Title:     "Doc",
		Content:   entities.DefaultWikiDocumentContent,
	})

	tree := WikiTreeFromEntities([]*entities.WikiSection{section}, []*entities.WikiDocument{doc})
	require.Len(t, tree.Sections, 1)
	require.Len(t, tree.Documents, 1)
	require.Equal(t, section.ID(), tree.Sections[0].ID)
	require.Equal(t, doc.ID(), tree.Documents[0].ID)
	require.Equal(t, "Doc", tree.Documents[0].Title)
}

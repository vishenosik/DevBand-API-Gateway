package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func validWikiSectionVariants() WikiSectionVariants {
	return WikiSectionVariants{
		Title:     "Architecture",
		SortOrder: 0,
	}
}

func validWikiDocumentVariants() WikiDocumentVariants {
	return WikiDocumentVariants{
		SectionID: uuid.Must(uuid.NewV7()),
		Title:     "Overview",
		Content:   DefaultWikiDocumentContent,
	}
}

func TestNewWikiSectionSetsFields(t *testing.T) {
	t.Parallel()

	parentID := uuid.Must(uuid.NewV7())
	variants := WikiSectionVariants{
		ParentID:  &parentID,
		Title:     "  Nested  ",
		SortOrder: 3,
	}
	s := NewWikiSection(variants)

	require.NotEqual(t, uuid.Nil, s.ID())
	require.False(t, s.CreatedAt().IsZero())
	require.Equal(t, s.CreatedAt(), s.UpdatedAt())
	require.Equal(t, "Nested", s.Title())
	require.Equal(t, int32(3), s.SortOrder())
	require.Equal(t, &parentID, s.ParentID())
	require.Equal(t, time.UTC, s.CreatedAt().Location())
	require.Equal(t, time.UTC, s.UpdatedAt().Location())
}

func TestCreatedWikiSectionRestoresIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC)

	s := NewWikiSection(validWikiSectionVariants(), CreatedWikiSection(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, s.ID())
	require.Equal(t, createdAt, s.CreatedAt())
	require.Equal(t, updatedAt, s.UpdatedAt())
}

func TestNewValidatedWikiSection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants WikiSectionVariants
		base     *Base
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validWikiSectionVariants(),
		},
		{
			name:     "empty title",
			variants: WikiSectionVariants{Title: ""},
			wantErr:  xerrors.ErrValidation,
		},
		{
			name:     "whitespace title",
			variants: WikiSectionVariants{Title: "  \t"},
			wantErr:  xerrors.ErrValidation,
		},
		{
			name:     "title too long",
			variants: WikiSectionVariants{Title: strings.Repeat("a", maxWikiTitleLen+1)},
			wantErr:  xerrors.ErrValidation,
		},
		{
			name:     "nil identity",
			variants: validWikiSectionVariants(),
			base: &Base{
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			},
			wantErr: xerrors.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var s *WikiSection
			if tc.base != nil {
				s = NewWikiSection(tc.variants, CreatedWikiSection(*tc.base))
			} else {
				s = NewWikiSection(tc.variants)
			}

			got, err := NewValidated(s)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
			require.Equal(t, s, got.Value)
		})
	}
}

func TestWikiSectionUpdateBumpsUpdatedAt(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	s := NewWikiSection(validWikiSectionVariants(), CreatedWikiSection(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := WikiSectionVariants{Title: "Renamed", SortOrder: s.SortOrder()}
	require.NoError(t, s.Update(next))

	require.Equal(t, next.Title, s.Title())
	require.Equal(t, past, s.CreatedAt())
	require.True(t, s.UpdatedAt().After(past))
}

func TestNewWikiDocumentSetsFields(t *testing.T) {
	t.Parallel()

	variants := validWikiDocumentVariants()
	d := NewWikiDocument(variants)

	require.NotEqual(t, uuid.Nil, d.ID())
	require.False(t, d.CreatedAt().IsZero())
	require.Equal(t, d.CreatedAt(), d.UpdatedAt())
	require.Equal(t, variants.SectionID, d.SectionID())
	require.Equal(t, variants.Title, d.Title())
	require.Equal(t, variants.Content, d.Content())
}

func TestCreatedWikiDocumentRestoresIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 4, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 4, 2, 12, 0, 0, 0, time.UTC)

	d := NewWikiDocument(validWikiDocumentVariants(), CreatedWikiDocument(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, d.ID())
	require.Equal(t, createdAt, d.CreatedAt())
	require.Equal(t, updatedAt, d.UpdatedAt())
}

func TestNewValidatedWikiDocument(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants WikiDocumentVariants
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validWikiDocumentVariants(),
		},
		{
			name: "empty title",
			variants: WikiDocumentVariants{
				SectionID: uuid.Must(uuid.NewV7()),
				Title:     "",
				Content:   DefaultWikiDocumentContent,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "title too long",
			variants: WikiDocumentVariants{
				SectionID: uuid.Must(uuid.NewV7()),
				Title:     strings.Repeat("я", maxWikiTitleLen+1),
				Content:   DefaultWikiDocumentContent,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "invalid json content",
			variants: WikiDocumentVariants{
				SectionID: uuid.Must(uuid.NewV7()),
				Title:     "Overview",
				Content:   "{",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "json array is not an object",
			variants: WikiDocumentVariants{
				SectionID: uuid.Must(uuid.NewV7()),
				Title:     "Overview",
				Content:   `[{"type":"paragraph"}]`,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "empty content",
			variants: WikiDocumentVariants{
				SectionID: uuid.Must(uuid.NewV7()),
				Title:     "Overview",
				Content:   "",
			},
			wantErr: xerrors.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewValidated(NewWikiDocument(tc.variants))
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
		})
	}
}

func TestNewValidatedWikiDocumentInvalidJSONUsesContentError(t *testing.T) {
	t.Parallel()

	_, err := NewValidated(NewWikiDocument(WikiDocumentVariants{
		SectionID: uuid.Must(uuid.NewV7()),
		Title:     "Overview",
		Content:   "not-json",
	}))
	require.ErrorIs(t, err, xerrors.WikiContentInvalidError())
}

func TestWikiDocumentUpdateBumpsUpdatedAt(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	d := NewWikiDocument(validWikiDocumentVariants(), CreatedWikiDocument(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := WikiDocumentVariants{
		SectionID: d.SectionID(),
		Title:     "Renamed",
		Content:   `{"type":"doc","content":[]}`,
	}
	require.NoError(t, d.Update(next))

	require.Equal(t, next.Title, d.Title())
	require.Equal(t, next.Content, d.Content())
	require.Equal(t, past, d.CreatedAt())
	require.True(t, d.UpdatedAt().After(past))
}

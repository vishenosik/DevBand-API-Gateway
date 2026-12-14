package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func validGroupVariants() GroupVariants {
	return GroupVariants{
		Name:        "core",
		Description: "core services",
	}
}

func TestNewGroupSetsFields(t *testing.T) {
	t.Parallel()

	variants := validGroupVariants()
	g := NewGroup(variants)

	require.NotEqual(t, uuid.Nil, g.ID())
	require.False(t, g.CreatedAt().IsZero())
	require.Equal(t, g.CreatedAt(), g.UpdatedAt())
	require.Equal(t, variants.Name, g.Name())
	require.Equal(t, variants.Description, g.Description())
	require.Equal(t, time.UTC, g.CreatedAt().Location())
	require.Equal(t, time.UTC, g.UpdatedAt().Location())
}

func TestNewGroupAllowsEmptyDescription(t *testing.T) {
	t.Parallel()

	variants := validGroupVariants()
	variants.Description = ""

	g := NewGroup(variants)
	require.Empty(t, g.Description())

	got, err := NewValidated(g)
	require.NoError(t, err)
	require.True(t, got.IsValid())
	require.Empty(t, got.Value.Description())
}

func TestCreatedGroupRestoresIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC)

	g := NewGroup(validGroupVariants(), CreatedGroup(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, g.ID())
	require.Equal(t, createdAt, g.CreatedAt())
	require.Equal(t, updatedAt, g.UpdatedAt())
}

func TestNewValidatedGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants GroupVariants
		base     *Base
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validGroupVariants(),
		},
		{
			name:     "empty description",
			variants: GroupVariants{Name: "core"},
		},
		{
			name:     "empty name",
			variants: GroupVariants{Name: "", Description: "x"},
			wantErr:  xerrors.ErrValidation,
		},
		{
			name:     "whitespace name",
			variants: GroupVariants{Name: "  \t"},
			wantErr:  xerrors.ErrValidation,
		},
		{
			name:     "nil identity",
			variants: validGroupVariants(),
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
			var g *Group
			if tc.base != nil {
				g = NewGroup(tc.variants, CreatedGroup(*tc.base))
			} else {
				g = NewGroup(tc.variants)
			}

			got, err := NewValidated(g)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
			require.Equal(t, g, got.Value)
		})
	}
}

func TestGroupUpdate(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	g := NewGroup(validGroupVariants(), CreatedGroup(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := GroupVariants{
		Name:        "renamed",
		Description: "updated",
	}
	require.NoError(t, g.Update(next))

	require.Equal(t, next.Name, g.Name())
	require.Equal(t, next.Description, g.Description())
	require.Equal(t, past, g.CreatedAt())
	require.True(t, g.UpdatedAt().After(past))
}

func TestGroupUpdateInvalidStillMutates(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	g := NewGroup(validGroupVariants(), CreatedGroup(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))
	err := g.Update(GroupVariants{Name: ""})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Empty(t, g.Name())
	require.Equal(t, past, g.CreatedAt())
	require.True(t, g.UpdatedAt().After(past))
}

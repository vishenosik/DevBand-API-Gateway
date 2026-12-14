package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNewEntityAssignsUUIDv7AndTimestamps(t *testing.T) {
	t.Parallel()

	before := time.Now().UTC().Add(-time.Second)
	s := NewService(validServiceVariants())
	after := time.Now().UTC().Add(time.Second)

	require.NotEqual(t, uuid.Nil, s.ID())
	require.Equal(t, uuid.Version(7), s.ID().Version())
	require.False(t, s.CreatedAt().Before(before))
	require.False(t, s.CreatedAt().After(after))
	require.Equal(t, s.CreatedAt(), s.UpdatedAt())
}

func TestCreatedOverridesIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	updatedAt := time.Date(2024, 6, 7, 8, 9, 10, 0, time.UTC)

	s := NewService(validServiceVariants(), Created(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, s.ID())
	require.Equal(t, createdAt, s.CreatedAt())
	require.Equal(t, updatedAt, s.UpdatedAt())
}

func TestUpdateAdvancesUpdatedAt(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	s := NewService(validServiceVariants(), Created(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	require.NoError(t, s.Update(validServiceVariants()))
	require.True(t, s.UpdatedAt().After(past))
	require.Equal(t, past, s.CreatedAt())
}

func TestIdentityValidation(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	id := uuid.Must(uuid.NewV7())

	tests := []struct {
		name     string
		base     Base
		wantErrs []error
	}{
		{
			name: "valid",
			base: Base{ID: id, CreatedAt: now, UpdatedAt: now},
		},
		{
			name: "nil id",
			base: Base{CreatedAt: now, UpdatedAt: now},
			wantErrs: []error{
				xerrors.ErrValidation,
				xerrors.InvalidIDError(),
			},
		},
		{
			name: "zero created at",
			base: Base{ID: id, UpdatedAt: now},
			wantErrs: []error{
				xerrors.ErrValidation,
				xerrors.CreatedAtRequiredError(),
			},
		},
		{
			name: "zero updated at",
			base: Base{ID: id, CreatedAt: now},
			wantErrs: []error{
				xerrors.ErrValidation,
				xerrors.UpdatedAtRequiredError(),
			},
		},
		{
			name: "created after updated",
			base: Base{
				ID:        id,
				CreatedAt: now.Add(time.Second),
				UpdatedAt: now,
			},
			wantErrs: []error{
				xerrors.ErrValidation,
				xerrors.CreatedAtAfterUpdatedAtError(),
			},
		},
		{
			name: "fully invalid",
			base: Base{},
			wantErrs: []error{
				xerrors.ErrValidation,
				xerrors.InvalidIDError(),
				xerrors.CreatedAtRequiredError(),
				xerrors.UpdatedAtRequiredError(),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := NewService(validServiceVariants(), Created(tc.base))
			got, err := NewValidated(s)
			if len(tc.wantErrs) == 0 {
				require.NoError(t, err)
				require.True(t, got.IsValid())
				return
			}

			for _, wantErr := range tc.wantErrs {
				require.ErrorIs(t, err, wantErr)
			}
			require.Nil(t, got)
		})
	}
}

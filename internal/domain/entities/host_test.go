package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNewHostSetsFields(t *testing.T) {
	t.Parallel()

	variants := validHostVariants()
	h := NewHost(variants)

	require.NotEqual(t, uuid.Nil, h.ID())
	require.False(t, h.CreatedAt().IsZero())
	require.Equal(t, h.CreatedAt(), h.UpdatedAt())
	require.Equal(t, time.UTC, h.CreatedAt().Location())
	require.Equal(t, time.UTC, h.UpdatedAt().Location())
	require.Equal(t, variants.ServiceID, h.ServiceID())
	require.Equal(t, variants.Value, h.Value())
	require.Equal(t, variants.SortOrder, h.SortOrder())
	require.Equal(t, variants.Enabled, h.Enabled())
}

func TestNewHostPreservesDisabled(t *testing.T) {
	t.Parallel()

	variants := validHostVariants()
	variants.Enabled = false

	h := NewHost(variants)
	require.False(t, h.Enabled())

	got, err := NewValidated(h)
	require.NoError(t, err)
	require.True(t, got.IsValid())
	require.False(t, got.Value.Enabled())
}

func TestCreatedHostRestoresIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 4, 2, 0, 0, 0, 0, time.UTC)

	h := NewHost(validHostVariants(), CreatedHost(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, h.ID())
	require.Equal(t, createdAt, h.CreatedAt())
	require.Equal(t, updatedAt, h.UpdatedAt())
}

func TestNewValidatedHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants HostVariants
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validHostVariants(),
		},
		{
			name: "zero sort order allowed",
			variants: HostVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Value:     "host.example",
				SortOrder: 0,
			},
		},
		{
			name: "negative sort order allowed",
			variants: HostVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Value:     "host.example",
				SortOrder: -1,
			},
		},
		{
			name: "nil service id",
			variants: HostVariants{
				Value: "10.0.0.1",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "empty value",
			variants: HostVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Value:     "",
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "whitespace value",
			variants: HostVariants{
				ServiceID: uuid.Must(uuid.NewV7()),
				Value:     "   ",
			},
			wantErr: xerrors.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewValidated(NewHost(tc.variants))
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				if tc.name == "empty value" {
					require.ErrorIs(t, err, xerrors.HostValueRequiredError())
				}
				if tc.name == "nil service id" {
					require.ErrorIs(t, err, xerrors.InvalidIDError())
				}
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
		})
	}
}

func TestHostIdentityValidation(t *testing.T) {
	t.Parallel()

	for _, tc := range identityCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := NewHost(validHostVariants(), CreatedHost(tc.base))
			got, err := NewValidated(h)
			if tc.wantErr == nil {
				require.NoError(t, err)
				require.True(t, got.IsValid())
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
			require.Nil(t, got)
		})
	}
}

func TestHostUpdate(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	h := NewHost(validHostVariants(), CreatedHost(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := HostVariants{
		ServiceID: uuid.Must(uuid.NewV7()),
		Value:     "10.0.0.2",
		SortOrder: 3,
		Enabled:   false,
	}
	require.NoError(t, h.Update(next))

	require.Equal(t, next.ServiceID, h.ServiceID())
	require.Equal(t, next.Value, h.Value())
	require.Equal(t, next.SortOrder, h.SortOrder())
	require.Equal(t, next.Enabled, h.Enabled())
	require.Equal(t, past, h.CreatedAt())
	require.True(t, h.UpdatedAt().After(past))
}

func TestHostUpdateInvalidStillMutates(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	h := NewHost(validHostVariants(), CreatedHost(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))
	err := h.Update(HostVariants{
		ServiceID: uuid.Nil,
		Value:     "10.0.0.2",
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Equal(t, uuid.Nil, h.ServiceID())
	require.Equal(t, "10.0.0.2", h.Value())
	require.Equal(t, past, h.CreatedAt())
	require.True(t, h.UpdatedAt().After(past))
}

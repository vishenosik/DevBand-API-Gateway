package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func TestNewServiceSetsFields(t *testing.T) {
	t.Parallel()

	variants := validServiceVariants()
	s := NewService(variants)

	require.NotEqual(t, uuid.Nil, s.ID())
	require.False(t, s.CreatedAt().IsZero())
	require.Equal(t, s.CreatedAt(), s.UpdatedAt())
	require.Equal(t, variants.Name, s.Name())
	require.Equal(t, variants.Description, s.Description())
	require.Equal(t, variants.Enabled, s.Enabled())
	require.Equal(t, variants.PingTimeout, s.PingTimeout())
	require.Equal(t, variants.PollInterval, s.PollInterval())
	require.False(t, s.AlertsMuted())
	require.Nil(t, s.AlertsMutedUntil())
	require.Equal(t, int32(1), s.AlertAfterFailures())
	require.Equal(t, time.UTC, s.CreatedAt().Location())
	require.Equal(t, time.UTC, s.UpdatedAt().Location())
}

func TestNewServiceAllowsEmptyDescriptionAndDisabled(t *testing.T) {
	t.Parallel()

	variants := validServiceVariants()
	variants.Description = ""
	variants.Enabled = false

	s := NewService(variants)
	require.Empty(t, s.Description())
	require.False(t, s.Enabled())

	got, err := NewValidated(s)
	require.NoError(t, err)
	require.True(t, got.IsValid())
	require.Empty(t, got.Value.Description())
	require.False(t, got.Value.Enabled())
}

func TestCreatedRestoresServiceIdentity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC)

	s := NewService(validServiceVariants(), Created(Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	require.Equal(t, id, s.ID())
	require.Equal(t, createdAt, s.CreatedAt())
	require.Equal(t, updatedAt, s.UpdatedAt())
}

func TestNewValidatedService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants ServiceVariants
		base     *Base
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validServiceVariants(),
		},
		{
			name: "empty name",
			variants: ServiceVariants{
				Name:         "",
				PingTimeout:  time.Second,
				PollInterval: time.Minute,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "whitespace name",
			variants: ServiceVariants{
				Name:         "  \t",
				PingTimeout:  time.Second,
				PollInterval: time.Minute,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "zero ping timeout",
			variants: ServiceVariants{
				Name:         "api",
				PingTimeout:  0,
				PollInterval: time.Minute,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "negative ping timeout",
			variants: ServiceVariants{
				Name:         "api",
				PingTimeout:  -time.Second,
				PollInterval: time.Minute,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "zero poll interval",
			variants: ServiceVariants{
				Name:         "api",
				PingTimeout:  time.Second,
				PollInterval: 0,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "negative poll interval",
			variants: ServiceVariants{
				Name:         "api",
				PingTimeout:  time.Second,
				PollInterval: -time.Minute,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name:     "nil identity",
			variants: validServiceVariants(),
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
			var s *Service
			if tc.base != nil {
				s = NewService(tc.variants, Created(*tc.base))
			} else {
				s = NewService(tc.variants)
			}

			got, err := NewValidated(s)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				if tc.name == "empty name" {
					require.ErrorIs(t, err, xerrors.InvalidNameError("Service", ""))
				}
				if tc.name == "zero ping timeout" {
					require.ErrorIs(t, err, xerrors.PingTimeoutInvalidError())
				}
				require.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.True(t, got.IsValid())
			require.Equal(t, s, got.Value)
		})
	}
}

func TestServiceUpdate(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	s := NewService(validServiceVariants(), Created(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))

	next := ServiceVariants{
		Name:               "renamed",
		Description:        "updated",
		Enabled:            false,
		PingTimeout:        2 * time.Second,
		PollInterval:       2 * time.Minute,
		AlertsMuted:        true,
		AlertAfterFailures: 3,
	}
	require.NoError(t, s.Update(next))

	require.Equal(t, next.Name, s.Name())
	require.Equal(t, next.Description, s.Description())
	require.Equal(t, next.Enabled, s.Enabled())
	require.Equal(t, next.PingTimeout, s.PingTimeout())
	require.Equal(t, next.PollInterval, s.PollInterval())
	require.True(t, s.AlertsMuted())
	require.Equal(t, int32(3), s.AlertAfterFailures())
	require.Equal(t, past, s.CreatedAt())
	require.True(t, s.UpdatedAt().After(past))
}

func TestServiceUpdateInvalidStillMutates(t *testing.T) {
	t.Parallel()

	past := time.Now().UTC().Add(-time.Hour)
	s := NewService(validServiceVariants(), Created(Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: past,
		UpdatedAt: past,
	}))
	err := s.Update(ServiceVariants{
		Name:         "",
		PingTimeout:  time.Second,
		PollInterval: time.Minute,
	})
	require.ErrorIs(t, err, xerrors.ErrValidation)
	require.Empty(t, s.Name())
	require.Equal(t, past, s.CreatedAt())
	require.True(t, s.UpdatedAt().After(past))
}

func TestServiceGroupIDRoundTrip(t *testing.T) {
	t.Parallel()

	t.Run("nil group is ungrouped", func(t *testing.T) {
		t.Parallel()
		s := NewService(validServiceVariants())
		require.Nil(t, s.GroupID())
		got, err := NewValidated(s)
		require.NoError(t, err)
		require.Nil(t, got.Value.GroupID())
	})

	t.Run("optional group id is copied", func(t *testing.T) {
		t.Parallel()
		groupID := uuid.Must(uuid.NewV7())
		variants := validServiceVariants()
		variants.GroupID = &groupID
		s := NewService(variants)
		require.Equal(t, &groupID, s.GroupID())
		require.NotSame(t, &groupID, s.GroupID())

		got, err := NewValidated(s)
		require.NoError(t, err)
		require.Equal(t, s.GroupID(), got.Value.GroupID())
	})

	t.Run("nil uuid pointer is invalid", func(t *testing.T) {
		t.Parallel()
		variants := validServiceVariants()
		nilID := uuid.Nil
		variants.GroupID = &nilID
		s := NewService(variants)
		got, err := NewValidated(s)
		require.ErrorIs(t, err, xerrors.ErrValidation)
		require.Nil(t, got)
	})

	t.Run("update assigns and clears group", func(t *testing.T) {
		t.Parallel()
		s := NewService(validServiceVariants())
		groupID := uuid.Must(uuid.NewV7())
		next := validServiceVariants()
		next.Name = "renamed"
		next.GroupID = &groupID
		require.NoError(t, s.Update(next))
		require.Equal(t, &groupID, s.GroupID())

		next.GroupID = nil
		require.NoError(t, s.Update(next))
		require.Nil(t, s.GroupID())
	})
}

func TestServiceAlertsMutedAt(t *testing.T) {
	t.Parallel()

	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)

	t.Run("not muted", func(t *testing.T) {
		t.Parallel()
		s := NewService(validServiceVariants())
		require.False(t, s.AlertsMutedAt(now))
	})

	t.Run("flag muted", func(t *testing.T) {
		t.Parallel()
		variants := validServiceVariants()
		variants.AlertsMuted = true
		s := NewService(variants)
		require.True(t, s.AlertsMutedAt(now))
	})

	t.Run("until in future", func(t *testing.T) {
		t.Parallel()
		until := now.Add(time.Hour)
		variants := validServiceVariants()
		variants.AlertsMutedUntil = &until
		s := NewService(variants)
		require.True(t, s.AlertsMutedAt(now))
		require.False(t, s.AlertsMutedAt(until.Add(time.Second)))
	})
}

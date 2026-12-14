package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func validDutyMemberVariants() DutyMemberVariants {
	return DutyMemberVariants{
		DisplayName:      "Карпов Максим Андреевич",
		TelegramUsername: "karpov_max",
		Role:             DutyMemberRoleDev,
		Enabled:          true,
	}
}

func TestNewDutyMemberSetsFields(t *testing.T) {
	t.Parallel()

	variants := validDutyMemberVariants()
	m := NewDutyMember(variants)

	require.NotEqual(t, uuid.Nil, m.ID())
	require.Equal(t, variants.DisplayName, m.DisplayName())
	require.Equal(t, variants.TelegramUsername, m.TelegramUsername())
	require.Equal(t, variants.Role, m.Role())
	require.True(t, m.Enabled())
}

func TestNewDutyMemberStripsUsernameAt(t *testing.T) {
	t.Parallel()

	m := NewDutyMember(DutyMemberVariants{
		DisplayName:      "QA Engineer",
		TelegramUsername: "@qa_user",
		Role:             DutyMemberRoleQA,
		Enabled:          true,
	})
	require.Equal(t, "qa_user", m.TelegramUsername())
}

func TestNewValidatedDutyMember(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		variants DutyMemberVariants
		wantErr  error
	}{
		{
			name:     "valid",
			variants: validDutyMemberVariants(),
		},
		{
			name: "empty username is optional",
			variants: DutyMemberVariants{
				DisplayName: "Никита",
				Role:        DutyMemberRoleQA,
				Enabled:     true,
			},
		},
		{
			name: "empty name",
			variants: DutyMemberVariants{
				DisplayName: "",
				Role:        DutyMemberRoleDev,
				Enabled:     true,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "whitespace name",
			variants: DutyMemberVariants{
				DisplayName: "   ",
				Role:        DutyMemberRoleDev,
				Enabled:     true,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "username too short",
			variants: DutyMemberVariants{
				DisplayName:      "Никита",
				TelegramUsername: "ab",
				Role:             DutyMemberRoleDev,
				Enabled:          true,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "username invalid chars",
			variants: DutyMemberVariants{
				DisplayName:      "Никита",
				TelegramUsername: "bad-name",
				Role:             DutyMemberRoleDev,
				Enabled:          true,
			},
			wantErr: xerrors.ErrValidation,
		},
		{
			name: "invalid role",
			variants: DutyMemberVariants{
				DisplayName: "Никита",
				Role:        DutyMemberRole("ops"),
				Enabled:     true,
			},
			wantErr: xerrors.ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NewValidated(NewDutyMember(tc.variants))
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

func TestDutyHolidayDefaultsName(t *testing.T) {
	t.Parallel()

	h := NewDutyHoliday(DutyHolidayVariants{
		Date: time.Date(2026, 1, 1, 15, 0, 0, 0, time.UTC),
	})
	require.Equal(t, "Праздник", h.Name())
	require.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), h.Date())

	got, err := NewValidated(h)
	require.NoError(t, err)
	require.True(t, got.IsValid())
}

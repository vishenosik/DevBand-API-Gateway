package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func TestDutyMemberFromEntity(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())
	createdAt := time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2024, 5, 2, 10, 0, 0, 0, time.UTC)
	username := "on_call"

	member := entities.NewDutyMember(entities.DutyMemberVariants{
		DisplayName:      "On Call Engineer",
		TelegramUsername: username,
		Role:             entities.DutyMemberRoleDev,
		Enabled:          true,
	}, entities.CreatedDutyMember(entities.Base{
		ID:        id,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	noUsername := entities.NewDutyMember(entities.DutyMemberVariants{
		DisplayName: "No Telegram",
		Role:        entities.DutyMemberRoleQA,
		Enabled:     false,
	}, entities.CreatedDutyMember(entities.Base{
		ID:        uuid.Must(uuid.NewV7()),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}))

	tests := []struct {
		name string
		in   *entities.DutyMember
		want *common.DutyMemberResult
	}{
		{name: "nil", in: nil, want: nil},
		{
			name: "maps all fields with telegram username",
			in:   member,
			want: &common.DutyMemberResult{
				ID:               id,
				DisplayName:      "On Call Engineer",
				TelegramUsername: &username,
				Role:             entities.DutyMemberRoleDev,
				Enabled:          true,
				CreatedAt:        createdAt,
				UpdatedAt:        updatedAt,
			},
		},
		{
			name: "omits telegram username when empty",
			in:   noUsername,
			want: &common.DutyMemberResult{
				ID:               noUsername.ID(),
				DisplayName:      "No Telegram",
				TelegramUsername: nil,
				Role:             entities.DutyMemberRoleQA,
				Enabled:          false,
				CreatedAt:        createdAt,
				UpdatedAt:        updatedAt,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, DutyMemberFromEntity(tc.in))
		})
	}
}

func TestDutyMembersFromEntities(t *testing.T) {
	t.Parallel()

	m := entities.NewDutyMember(entities.DutyMemberVariants{
		DisplayName: "One",
		Role:        entities.DutyMemberRoleDev,
		Enabled:     true,
	})

	got := DutyMembersFromEntities([]*entities.DutyMember{m, nil})
	require.Len(t, got, 2)
	require.NotNil(t, got[0])
	require.Nil(t, got[1])
	require.Equal(t, m.ID(), got[0].ID)
}

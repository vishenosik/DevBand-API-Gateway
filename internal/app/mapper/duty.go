package mapper

import (
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

func DutyMemberFromEntity(m *entities.DutyMember) *common.DutyMemberResult {
	if m == nil {
		return nil
	}
	var username *string
	if m.TelegramUsername() != "" {
		u := m.TelegramUsername()
		username = &u
	}
	return &common.DutyMemberResult{
		ID:               m.ID(),
		DisplayName:      m.DisplayName(),
		TelegramUsername: username,
		Role:             m.Role(),
		Enabled:          m.Enabled(),
		CreatedAt:        m.CreatedAt(),
		UpdatedAt:        m.UpdatedAt(),
	}
}

func DutyMembersFromEntities(items []*entities.DutyMember) []*common.DutyMemberResult {
	out := make([]*common.DutyMemberResult, len(items))
	for i, item := range items {
		out[i] = DutyMemberFromEntity(item)
	}
	return out
}

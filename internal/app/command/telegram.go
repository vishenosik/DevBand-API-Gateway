package command

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type SetTelegramChatEnabledCommand struct {
	ID      uuid.UUID
	Enabled bool
}

type DeleteTelegramChatCommand struct {
	ID uuid.UUID
}

type UpsertTelegramTemplateCommand struct {
	Purpose entities.TelegramTemplatePurpose
	Name    string
	Body    string
	Enabled bool
}

type PreviewTelegramTemplateCommand struct {
	Purpose entities.TelegramTemplatePurpose
	Body    string
}

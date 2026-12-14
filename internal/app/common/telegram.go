package common

import (
	"time"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type TelegramBotResult struct {
	Configured  bool
	BotUsername string
	BotID       int64
}

type TelegramChatResult struct {
	ID        uuid.UUID
	ChatID    int64
	Title     string
	ChatType  entities.TelegramChatType
	Username  string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TelegramTemplateResult struct {
	ID        uuid.UUID
	Purpose   entities.TelegramTemplatePurpose
	Name      string
	Body      string
	Enabled   bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TelegramPreviewResult struct {
	Text string
}

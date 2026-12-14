package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type TelegramChatRepository interface {
	Upsert(ctx context.Context, chat entities.ValidatedTelegramChat) (*entities.TelegramChat, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.TelegramChat, error)
	FindByChatID(ctx context.Context, chatID int64) (*entities.TelegramChat, error)
	List(ctx context.Context) ([]*entities.TelegramChat, error)
	ListEnabled(ctx context.Context) ([]*entities.TelegramChat, error)
	SetEnabled(ctx context.Context, id uuid.UUID, enabled bool) (*entities.TelegramChat, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DisableByChatID(ctx context.Context, chatID int64) error
}

type TelegramTemplateRepository interface {
	Upsert(ctx context.Context, template entities.ValidatedTelegramTemplate) (*entities.TelegramTemplate, error)
	FindByPurpose(ctx context.Context, purpose entities.TelegramTemplatePurpose) (*entities.TelegramTemplate, error)
	List(ctx context.Context) ([]*entities.TelegramTemplate, error)
}

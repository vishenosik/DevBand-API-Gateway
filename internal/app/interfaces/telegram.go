package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
)

type TelegramUseCase interface {
	Run(ctx context.Context, eventSub repositories.EventSub)
	GetBot(ctx context.Context) (*common.TelegramBotResult, error)
	ValidateBot(ctx context.Context) (*common.TelegramBotResult, error)
	ListChats(ctx context.Context) ([]*common.TelegramChatResult, error)
	SetChatEnabled(ctx context.Context, cmd *command.SetTelegramChatEnabledCommand) (*common.TelegramChatResult, error)
	DeleteChat(ctx context.Context, cmd *command.DeleteTelegramChatCommand) error
	ListTemplates(ctx context.Context) ([]*common.TelegramTemplateResult, error)
	GetTemplate(ctx context.Context, purpose entities.TelegramTemplatePurpose) (*common.TelegramTemplateResult, error)
	UpsertTemplate(ctx context.Context, cmd *command.UpsertTelegramTemplateCommand) (*common.TelegramTemplateResult, error)
	PreviewTemplate(ctx context.Context, cmd *command.PreviewTelegramTemplateCommand) (*common.TelegramPreviewResult, error)
}

package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/pkg/errors"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type Config struct {
	BotToken     string
	SubscribeKey string
}

type botClient interface {
	Start(ctx context.Context)
	GetMe(ctx context.Context) (*models.User, error)
	SendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error)
}

type dutyTodayLookup interface {
	Today(ctx context.Context) (*common.DutyTodayResult, error)
}

type service struct {
	chats        repositories.TelegramChatRepository
	templates    repositories.TelegramTemplateRepository
	client       botClient
	subscribeKey string
	log          *slog.Logger
	configured   bool
	dutyToday    dutyTodayLookup
}

func New(
	chats repositories.TelegramChatRepository,
	templates repositories.TelegramTemplateRepository,
	cfg Config,
	log *slog.Logger,
	dutyToday dutyTodayLookup,
) (interfaces.TelegramUseCase, error) {
	if log == nil {
		log = slog.Default()
	}

	s := &service{
		chats:        chats,
		templates:    templates,
		subscribeKey: cfg.SubscribeKey,
		log:          log,
		dutyToday:    dutyToday,
	}

	token := strings.TrimSpace(cfg.BotToken)
	if token == "" {
		s.client = &noopBotClient{}
		return s, nil
	}

	b, err := bot.New(token, bot.WithDefaultHandler(s.onUnknownCommand))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create telegram bot")
	}
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypePrefix, s.onStartCommand)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/stop", bot.MatchTypePrefix, s.onStopCommand)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/duty", bot.MatchTypePrefix, s.onDutyCommand)

	s.client = &botLogger{
		Bot: b,
		log: log,
	}
	s.configured = true
	return s, nil
}

func (s *service) Run(ctx context.Context, eventSub repositories.EventSub) {
	go s.listenEvents(ctx, eventSub)
	s.client.Start(ctx)
}

//nolint:nilerr
func (s *service) GetBot(ctx context.Context) (*common.TelegramBotResult, error) {
	result := &common.TelegramBotResult{
		Configured: s.configured,
	}
	if !s.configured {
		return result, nil
	}
	identity, err := s.client.GetMe(ctx)
	if err != nil {
		return result, nil
	}
	result.BotUsername = identity.Username
	result.BotID = identity.ID
	return result, nil
}

func (s *service) ValidateBot(ctx context.Context) (*common.TelegramBotResult, error) {
	identity, err := s.client.GetMe(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to validate telegram bot")
	}
	return &common.TelegramBotResult{
		Configured:  true,
		BotUsername: identity.Username,
		BotID:       identity.ID,
	}, nil
}

func (s *service) ListChats(ctx context.Context) ([]*common.TelegramChatResult, error) {
	items, err := s.chats.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*common.TelegramChatResult, len(items))
	for i, item := range items {
		out[i] = chatResult(item)
	}
	return out, nil
}

func (s *service) SetChatEnabled(ctx context.Context, cmd *command.SetTelegramChatEnabledCommand) (*common.TelegramChatResult, error) {
	saved, err := s.chats.SetEnabled(ctx, cmd.ID, cmd.Enabled)
	if err != nil {
		return nil, err
	}
	return chatResult(saved), nil
}

func (s *service) DeleteChat(ctx context.Context, cmd *command.DeleteTelegramChatCommand) error {
	return s.chats.Delete(ctx, cmd.ID)
}

func (s *service) ListTemplates(ctx context.Context) ([]*common.TelegramTemplateResult, error) {
	items, err := s.templates.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*common.TelegramTemplateResult, len(items))
	for i, item := range items {
		out[i] = templateResult(item)
	}
	return out, nil
}

func (s *service) GetTemplate(ctx context.Context, purpose entities.TelegramTemplatePurpose) (*common.TelegramTemplateResult, error) {
	item, err := s.templates.FindByPurpose(ctx, purpose)
	if err != nil {
		return nil, err
	}
	return templateResult(item), nil
}

func (s *service) UpsertTemplate(ctx context.Context, cmd *command.UpsertTelegramTemplateCommand) (*common.TelegramTemplateResult, error) {
	if _, err := renderForPurpose(cmd.Purpose, cmd.Body); err != nil {
		return nil, fmt.Errorf("invalid telegram template: %w", xerrors.ErrValidation)
	}
	name := cmd.Name
	if name == "" {
		name = string(cmd.Purpose)
	}
	current, err := s.templates.FindByPurpose(ctx, cmd.Purpose)
	if err != nil && !errors.Is(err, xerrors.ErrNotFound) {
		return nil, err
	}
	variants := entities.TelegramTemplateVariants{
		Purpose: cmd.Purpose,
		Name:    name,
		Body:    cmd.Body,
		Enabled: cmd.Enabled,
	}
	var entity *entities.TelegramTemplate
	if current != nil {
		entity = current
		if err := entity.Update(variants); err != nil {
			return nil, fmt.Errorf("validate telegram template: %w", xerrors.ErrValidation)
		}
	} else {
		entity = entities.NewTelegramTemplate(variants)
	}
	validated, err := entities.NewValidated(entity)
	if err != nil {
		return nil, fmt.Errorf("validate telegram template: %w", xerrors.ErrValidation)
	}
	saved, err := s.templates.Upsert(ctx, validated)
	if err != nil {
		return nil, err
	}
	return templateResult(saved), nil
}

func (s *service) PreviewTemplate(ctx context.Context, cmd *command.PreviewTelegramTemplateCommand) (*common.TelegramPreviewResult, error) {
	body := cmd.Body
	if body == "" {
		tpl, err := s.templates.FindByPurpose(ctx, cmd.Purpose)
		if err != nil {
			return nil, err
		}
		body = tpl.Body()
	}
	text, err := renderForPurpose(cmd.Purpose, body)
	if err != nil {
		return nil, fmt.Errorf("preview telegram template: %w", xerrors.ErrValidation)
	}
	return &common.TelegramPreviewResult{Text: text}, nil
}

func chatResult(c *entities.TelegramChat) *common.TelegramChatResult {
	return &common.TelegramChatResult{
		ID:        c.ID(),
		ChatID:    c.ChatID(),
		Title:     c.Title(),
		ChatType:  c.ChatType(),
		Username:  c.Username(),
		Enabled:   c.Enabled(),
		CreatedAt: c.CreatedAt(),
		UpdatedAt: c.UpdatedAt(),
	}
}

func templateResult(t *entities.TelegramTemplate) *common.TelegramTemplateResult {
	return &common.TelegramTemplateResult{
		ID:        t.ID(),
		Purpose:   t.Purpose(),
		Name:      t.Name(),
		Body:      t.Body(),
		Enabled:   t.Enabled(),
		CreatedAt: t.CreatedAt(),
		UpdatedAt: t.UpdatedAt(),
	}
}

var _ interfaces.TelegramUseCase = (*service)(nil)

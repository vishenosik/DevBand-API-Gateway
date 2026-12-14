package telegram

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

const (
	replySubscribed        = "Подписка оформлена. Вы будете получать уведомления о статусе сервисов."
	replyUnsubscribed      = "Подписка отключена"
	replySubscribeDisabled = "Подписка не настроена"
	replyUnknownCommand    = "Неверная команда"
	replyAlreadySubscribed = "Вы уже подписаны на уведомления"
	replyDutyNotConfigured = "График дежурств не настроен"
	replyDutyUnassigned    = "На сегодня дежурные не назначены."
)

type incomingChat struct {
	ID       int64
	Type     entities.TelegramChatType
	Title    string
	Username string
}

func (s *service) onStartCommand(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	cmd, key := parseBotCommand(update.Message.Text)
	if cmd != "start" {
		return
	}
	if err := s.subscribe(ctx, chatFromMessage(update.Message), key); err != nil {
		s.log.WarnContext(ctx, "telegram handle start", logs.Error(err))
	}
}

func (s *service) onStopCommand(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	cmd, _ := parseBotCommand(update.Message.Text)
	if cmd != "stop" {
		return
	}
	if err := s.handleStop(ctx, chatFromMessage(update.Message)); err != nil {
		s.log.WarnContext(ctx, "telegram handle stop", logs.Error(err))
	}
}

func (s *service) onDutyCommand(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	cmd, _ := parseBotCommand(update.Message.Text)
	if cmd != "duty" {
		return
	}
	if err := s.handleDuty(ctx, update.Message.Chat.ID); err != nil {
		s.log.WarnContext(ctx, "telegram handle duty", logs.Error(err))
	}
}

func (s *service) onUnknownCommand(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	cmd, _ := parseBotCommand(update.Message.Text)
	if cmd == "" {
		return
	}
	if err := s.sendMessage(ctx, update.Message.Chat.ID, replyUnknownCommand); err != nil {
		s.log.WarnContext(ctx, "telegram unknown command reply", logs.Error(err))
	}
}

func (s *service) subscribe(ctx context.Context, inchat incomingChat, key string) error {
	if s.subscribeKey == "" {
		return s.sendMessage(ctx, inchat.ID, replySubscribeDisabled)
	}
	if !subscribeKeyMatches(s.subscribeKey, key) {
		return s.sendMessage(ctx, inchat.ID, replyUnknownCommand)
	}

	_, err := s.chats.FindByChatID(ctx, inchat.ID)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			chat := entities.NewTelegramChat(entities.TelegramChatVariants{
				ChatID:   inchat.ID,
				Title:    inchat.Title,
				ChatType: inchat.Type,
				Username: inchat.Username,
				Enabled:  true,
			})

			validated, err := entities.NewValidated(chat)
			if err != nil {
				return err
			}

			if _, err := s.chats.Upsert(ctx, validated); err != nil {
				return err
			}

			return s.sendMessage(ctx, inchat.ID, replySubscribed)
		}
		return s.sendMessage(ctx, inchat.ID, replyUnknownCommand)
	}

	return s.sendMessage(ctx, inchat.ID, replyAlreadySubscribed)
}

func (s *service) handleStop(ctx context.Context, inchat incomingChat) error {
	chat, err := s.chats.FindByChatID(ctx, inchat.ID)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			return nil
		}
		return err
	}
	if err := s.chats.Delete(ctx, chat.ID()); err != nil {
		return err
	}
	return s.sendMessage(ctx, chat.ChatID(), replyUnsubscribed)
}

func (s *service) handleDuty(ctx context.Context, chatID int64) error {
	if s.dutyToday == nil {
		return s.sendMessage(ctx, chatID, replyDutyNotConfigured)
	}
	today, err := s.dutyToday.Today(ctx)
	if err != nil {
		return err
	}
	if today == nil || len(today.Assignments) == 0 {
		return s.sendMessage(ctx, chatID, replyDutyUnassigned)
	}
	text, err := s.renderDutyMessage(ctx, dutyTemplateFromToday(today))
	if err != nil {
		return err
	}
	return s.sendHTMLMessage(ctx, chatID, text)
}

func (s *service) sendMessage(ctx context.Context, chatID int64, text string) error {
	_, err := s.client.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      escapeMarkdown(text),
		ParseMode: models.ParseModeMarkdown,
	})
	return err
}

func (s *service) sendHTMLMessage(ctx context.Context, chatID int64, text string) error {
	_, err := s.client.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	})
	return err
}

func chatFromMessage(msg *models.Message) incomingChat {
	return incomingChat{
		ID:       msg.Chat.ID,
		Type:     entities.TelegramChatType(msg.Chat.Type),
		Title:    msg.Chat.Title,
		Username: msg.Chat.Username,
	}
}

func parseBotCommand(text string) (cmd, arg string) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", ""
	}
	name := strings.TrimPrefix(fields[0], "/")
	if at := strings.IndexByte(name, '@'); at >= 0 {
		name = name[:at]
	}
	if len(fields) > 1 {
		arg = fields[1]
	}
	return strings.ToLower(name), arg
}

func subscribeKeyMatches(expected, got string) bool {
	if expected == "" {
		return false
	}
	exp := []byte(expected)
	g := []byte(got)
	if len(exp) != len(g) {
		return false
	}
	return subtle.ConstantTimeCompare(exp, g) == 1
}

func escapeMarkdown(text string) string {
	text = strings.ReplaceAll(text, "*", "\\*")
	text = strings.ReplaceAll(text, "_", "\\_")
	text = strings.ReplaceAll(text, "[", "\\[")
	text = strings.ReplaceAll(text, "]", "\\]")
	text = strings.ReplaceAll(text, "(", "\\(")
	text = strings.ReplaceAll(text, ")", "\\)")
	text = strings.ReplaceAll(text, "~", "\\~")
	text = strings.ReplaceAll(text, "`", "\\`")
	text = strings.ReplaceAll(text, ">", "\\>")
	text = strings.ReplaceAll(text, "#", "\\#")
	text = strings.ReplaceAll(text, "|", "\\|")
	text = strings.ReplaceAll(text, ".", "\\.")
	text = strings.ReplaceAll(text, "!", "\\!")
	text = strings.ReplaceAll(text, "?", "\\?")
	text = strings.ReplaceAll(text, "=", "\\=")
	text = strings.ReplaceAll(text, "+", "\\+")
	text = strings.ReplaceAll(text, "-", "\\-")
	text = strings.ReplaceAll(text, "=", "\\=")
	text = strings.ReplaceAll(text, "=", "\\=")
	return text
}

package telegram

import (
	"context"
	"log/slog"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/vishenosik/devband-api-gateway/pkg/logs"
)

type botLogger struct {
	*bot.Bot
	log *slog.Logger
}

func (b *botLogger) SendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error) {
	msg, err := b.Bot.SendMessage(ctx, params)
	if err != nil {
		b.log.ErrorContext(ctx, "failed to send telegram message",
			slog.Any("chat_id", params.ChatID),
			logs.Error(err),
		)
		return nil, err
	}
	return msg, nil
}

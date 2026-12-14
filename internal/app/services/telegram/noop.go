package telegram

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type noopBotClient struct{}

func (n *noopBotClient) Start(ctx context.Context) {
}

//nolint:nilnil
func (n *noopBotClient) GetMe(ctx context.Context) (*models.User, error) {
	return nil, nil
}

//nolint:nilnil
func (n *noopBotClient) SendMessage(ctx context.Context, params *bot.SendMessageParams) (*models.Message, error) {
	return nil, nil
}

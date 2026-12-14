package dto

type TelegramBotResponse struct {
	Configured  bool   `json:"configured"`
	BotUsername string `json:"bot_username,omitempty"`
	BotID       int64  `json:"bot_id,omitempty"`
}

type TelegramChatEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

type TelegramChatResponse struct {
	ID        string `json:"id"`
	ChatID    int64  `json:"chat_id"`
	Title     string `json:"title,omitempty"`
	ChatType  string `json:"chat_type,omitempty"`
	Username  string `json:"username,omitempty"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type TelegramTemplateRequest struct {
	Name    string `json:"name"`
	Body    string `json:"body"`
	Enabled *bool  `json:"enabled"`
}

type TelegramTemplatePreviewRequest struct {
	Body string `json:"body"`
}

type TelegramTemplateResponse struct {
	ID        string `json:"id"`
	Purpose   string `json:"purpose"`
	Name      string `json:"name"`
	Body      string `json:"body"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type TelegramPreviewResponse struct {
	Text string `json:"text"`
}

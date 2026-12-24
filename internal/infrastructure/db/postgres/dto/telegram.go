package dto

import (
	"github.com/google/uuid"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbUpsertTelegramChatParams(chat entities.ValidatedTelegramChat) db.UpsertTelegramChatParams {
	c := chat.Value
	return db.UpsertTelegramChatParams{
		ID:        c.ID(),
		ChatID:    c.ChatID(),
		Title:     textFromString(c.Title()),
		ChatType:  nullTelegramChatType(c.ChatType()),
		Username:  textFromString(c.Username()),
		Enabled:   c.Enabled(),
		CreatedAt: timestamptzFromTime(c.CreatedAt()),
		UpdatedAt: timestamptzFromTime(c.UpdatedAt()),
	}
}

func ToDbUpdateTelegramChatEnabledParams(id uuid.UUID, enabled bool) db.UpdateTelegramChatEnabledParams {
	return db.UpdateTelegramChatEnabledParams{
		ID:      id,
		Enabled: enabled,
	}
}

func FromDbTelegramChat(row db.TelegramChat) *entities.TelegramChat {
	return entities.NewTelegramChat(
		entities.TelegramChatVariants{
			ChatID:   row.ChatID,
			Title:    stringFromText(row.Title),
			ChatType: telegramChatTypeFromNull(row.ChatType),
			Username: stringFromText(row.Username),
			Enabled:  row.Enabled,
		},
		entities.CreatedTelegramChat(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbTelegramChatList(rows []db.TelegramChat) []*entities.TelegramChat {
	out := make([]*entities.TelegramChat, len(rows))
	for i, row := range rows {
		out[i] = FromDbTelegramChat(row)
	}
	return out
}

func ToDbUpsertTelegramTemplateParams(template entities.ValidatedTelegramTemplate) db.UpsertTelegramTemplateParams {
	t := template.Value
	return db.UpsertTelegramTemplateParams{
		ID:        t.ID(),
		Purpose:   db.TelegramTemplatePurpose(t.Purpose()),
		Name:      t.Name(),
		Body:      t.Body(),
		Enabled:   t.Enabled(),
		CreatedAt: timestamptzFromTime(t.CreatedAt()),
		UpdatedAt: timestamptzFromTime(t.UpdatedAt()),
	}
}

func ToDbTelegramTemplatePurpose(purpose entities.TelegramTemplatePurpose) db.TelegramTemplatePurpose {
	return db.TelegramTemplatePurpose(purpose)
}

func FromDbTelegramTemplate(row db.TelegramTemplate) *entities.TelegramTemplate {
	return entities.NewTelegramTemplate(
		entities.TelegramTemplateVariants{
			Purpose: entities.TelegramTemplatePurpose(row.Purpose),
			Name:    row.Name,
			Body:    row.Body,
			Enabled: row.Enabled,
		},
		entities.CreatedTelegramTemplate(entities.Base{
			ID:        row.ID,
			CreatedAt: timeFromTimestamptz(row.CreatedAt),
			UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
		}),
	)
}

func FromDbTelegramTemplateList(rows []db.TelegramTemplate) []*entities.TelegramTemplate {
	out := make([]*entities.TelegramTemplate, len(rows))
	for i, row := range rows {
		out[i] = FromDbTelegramTemplate(row)
	}
	return out
}

func nullTelegramChatType(t entities.TelegramChatType) db.NullTelegramChatType {
	if t == "" {
		return db.NullTelegramChatType{}
	}
	return db.NullTelegramChatType{TelegramChatType: db.TelegramChatType(t), Valid: true}
}

func telegramChatTypeFromNull(t db.NullTelegramChatType) entities.TelegramChatType {
	if !t.Valid {
		return ""
	}
	return entities.TelegramChatType(t.TelegramChatType)
}

package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type telegramChatRepository struct {
	queries *db.Queries
}

func NewTelegramChatRepository(queries *db.Queries) repositories.TelegramChatRepository {
	return &telegramChatRepository{queries: queries}
}

func (r *telegramChatRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *telegramChatRepository) Upsert(ctx context.Context, chat entities.ValidatedTelegramChat) (*entities.TelegramChat, error) {
	c := chat.Value
	row, err := r.q(ctx).UpsertTelegramChat(ctx, db.UpsertTelegramChatParams{
		ID:        c.ID(),
		ChatID:    c.ChatID(),
		Title:     textFromString(c.Title()),
		ChatType:  nullTelegramChatType(c.ChatType()),
		Username:  textFromString(c.Username()),
		Enabled:   c.Enabled(),
		CreatedAt: timestamptzFromTime(c.CreatedAt()),
		UpdatedAt: timestamptzFromTime(c.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return fromDBTelegramChat(row), nil
}

func (r *telegramChatRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).GetTelegramChatById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBTelegramChat(row), nil
}

func (r *telegramChatRepository) FindByChatID(ctx context.Context, chatID int64) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).GetTelegramChatByChatId(ctx, chatID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBTelegramChat(row), nil
}

func (r *telegramChatRepository) List(ctx context.Context) ([]*entities.TelegramChat, error) {
	rows, err := r.q(ctx).ListTelegramChats(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.TelegramChat, len(rows))
	for i, row := range rows {
		out[i] = fromDBTelegramChat(row)
	}
	return out, nil
}

func (r *telegramChatRepository) ListEnabled(ctx context.Context) ([]*entities.TelegramChat, error) {
	rows, err := r.q(ctx).ListEnabledTelegramChats(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.TelegramChat, len(rows))
	for i, row := range rows {
		out[i] = fromDBTelegramChat(row)
	}
	return out, nil
}

func (r *telegramChatRepository) SetEnabled(ctx context.Context, id uuid.UUID, enabled bool) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).UpdateTelegramChatEnabled(ctx, db.UpdateTelegramChatEnabledParams{
		ID:      id,
		Enabled: enabled,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBTelegramChat(row), nil
}

func (r *telegramChatRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q(ctx).DeleteTelegramChat(ctx, id)
}

func (r *telegramChatRepository) DisableByChatID(ctx context.Context, chatID int64) error {
	return r.q(ctx).DisableTelegramChatByChatId(ctx, chatID)
}

func fromDBTelegramChat(row db.TelegramChat) *entities.TelegramChat {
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

type telegramTemplateRepository struct {
	queries *db.Queries
}

func NewTelegramTemplateRepository(queries *db.Queries) repositories.TelegramTemplateRepository {
	return &telegramTemplateRepository{queries: queries}
}

func (r *telegramTemplateRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *telegramTemplateRepository) Upsert(
	ctx context.Context,
	template entities.ValidatedTelegramTemplate,
) (*entities.TelegramTemplate, error) {
	t := template.Value
	row, err := r.q(ctx).UpsertTelegramTemplate(ctx, db.UpsertTelegramTemplateParams{
		ID:        t.ID(),
		Purpose:   db.TelegramTemplatePurpose(t.Purpose()),
		Name:      t.Name(),
		Body:      t.Body(),
		Enabled:   t.Enabled(),
		CreatedAt: timestamptzFromTime(t.CreatedAt()),
		UpdatedAt: timestamptzFromTime(t.UpdatedAt()),
	})
	if err != nil {
		return nil, err
	}
	return fromDBTelegramTemplate(row), nil
}

func (r *telegramTemplateRepository) FindByPurpose(
	ctx context.Context,
	purpose entities.TelegramTemplatePurpose,
) (*entities.TelegramTemplate, error) {
	row, err := r.q(ctx).GetTelegramTemplateByPurpose(ctx, db.TelegramTemplatePurpose(purpose))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBTelegramTemplate(row), nil
}

func (r *telegramTemplateRepository) List(ctx context.Context) ([]*entities.TelegramTemplate, error) {
	rows, err := r.q(ctx).ListTelegramTemplates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*entities.TelegramTemplate, len(rows))
	for i, row := range rows {
		out[i] = fromDBTelegramTemplate(row)
	}
	return out, nil
}

func fromDBTelegramTemplate(row db.TelegramTemplate) *entities.TelegramTemplate {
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

var (
	_ repositories.TelegramChatRepository     = (*telegramChatRepository)(nil)
	_ repositories.TelegramTemplateRepository = (*telegramTemplateRepository)(nil)
)

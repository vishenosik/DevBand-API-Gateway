package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type telegramChatRepository struct {
	pool *Pool
}

func (p *Pool) TelegramChatRepository() repositories.TelegramChatRepository {
	return &telegramChatRepository{pool: p}
}

func (r *telegramChatRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *telegramChatRepository) Upsert(ctx context.Context, chat entities.ValidatedTelegramChat) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).UpsertTelegramChat(ctx, dto.ToDbUpsertTelegramChatParams(chat))
	if err != nil {
		return nil, fmt.Errorf("upsert telegram chat: %w", dto.PgError(err))
	}
	return dto.FromDbTelegramChat(row), nil
}

func (r *telegramChatRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).GetTelegramChatById(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get telegram chat by id: %w", err)
	}
	return dto.FromDbTelegramChat(row), nil
}

func (r *telegramChatRepository) FindByChatID(ctx context.Context, chatID int64) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).GetTelegramChatByChatId(ctx, chatID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get telegram chat by chat id: %w", err)
	}
	return dto.FromDbTelegramChat(row), nil
}

func (r *telegramChatRepository) List(ctx context.Context) ([]*entities.TelegramChat, error) {
	rows, err := r.q(ctx).ListTelegramChats(ctx)
	if err != nil {
		return nil, fmt.Errorf("list telegram chats: %w", err)
	}
	return dto.FromDbTelegramChatList(rows), nil
}

func (r *telegramChatRepository) ListEnabled(ctx context.Context) ([]*entities.TelegramChat, error) {
	rows, err := r.q(ctx).ListEnabledTelegramChats(ctx)
	if err != nil {
		return nil, fmt.Errorf("list enabled telegram chats: %w", err)
	}
	return dto.FromDbTelegramChatList(rows), nil
}

func (r *telegramChatRepository) SetEnabled(ctx context.Context, id uuid.UUID, enabled bool) (*entities.TelegramChat, error) {
	row, err := r.q(ctx).UpdateTelegramChatEnabled(ctx, dto.ToDbUpdateTelegramChatEnabledParams(id, enabled))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("update telegram chat enabled: %w", err)
	}
	return dto.FromDbTelegramChat(row), nil
}

func (r *telegramChatRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.q(ctx).DeleteTelegramChat(ctx, id); err != nil {
		return fmt.Errorf("delete telegram chat: %w", err)
	}
	return nil
}

func (r *telegramChatRepository) DisableByChatID(ctx context.Context, chatID int64) error {
	if err := r.q(ctx).DisableTelegramChatByChatId(ctx, chatID); err != nil {
		return fmt.Errorf("disable telegram chat: %w", err)
	}
	return nil
}

type telegramTemplateRepository struct {
	pool *Pool
}

func (p *Pool) TelegramTemplateRepository() repositories.TelegramTemplateRepository {
	return &telegramTemplateRepository{pool: p}
}

func (r *telegramTemplateRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *telegramTemplateRepository) Upsert(
	ctx context.Context,
	template entities.ValidatedTelegramTemplate,
) (*entities.TelegramTemplate, error) {
	row, err := r.q(ctx).UpsertTelegramTemplate(ctx, dto.ToDbUpsertTelegramTemplateParams(template))
	if err != nil {
		return nil, fmt.Errorf("upsert telegram template: %w", dto.PgError(err))
	}
	return dto.FromDbTelegramTemplate(row), nil
}

func (r *telegramTemplateRepository) FindByPurpose(
	ctx context.Context,
	purpose entities.TelegramTemplatePurpose,
) (*entities.TelegramTemplate, error) {
	row, err := r.q(ctx).GetTelegramTemplateByPurpose(ctx, dto.ToDbTelegramTemplatePurpose(purpose))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get telegram template: %w", err)
	}
	return dto.FromDbTelegramTemplate(row), nil
}

func (r *telegramTemplateRepository) List(ctx context.Context) ([]*entities.TelegramTemplate, error) {
	rows, err := r.q(ctx).ListTelegramTemplates(ctx)
	if err != nil {
		return nil, fmt.Errorf("list telegram templates: %w", err)
	}
	return dto.FromDbTelegramTemplateList(rows), nil
}

var (
	_ repositories.TelegramChatRepository     = (*telegramChatRepository)(nil)
	_ repositories.TelegramTemplateRepository = (*telegramTemplateRepository)(nil)
)

package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type settingsRepository struct {
	queries *db.Queries
}

func NewSettingsRepository(queries *db.Queries) repositories.SettingsRepository {
	return &settingsRepository{queries: queries}
}

func (r *settingsRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *settingsRepository) Get(ctx context.Context, id string) (*entities.Setting, error) {
	row, err := r.q(ctx).GetSetting(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBSetting(row), nil
}

func (r *settingsRepository) Upsert(ctx context.Context, id string, settings json.RawMessage) (*entities.Setting, error) {
	if len(settings) == 0 {
		settings = json.RawMessage(`{}`)
	}
	row, err := r.q(ctx).UpsertSetting(ctx, db.UpsertSettingParams{
		ID:   id,
		Data: settings,
	})
	if err != nil {
		return nil, err
	}
	return fromDBSetting(row), nil
}

func fromDBSetting(row db.Setting) *entities.Setting {
	return &entities.Setting{
		ID:        row.ID,
		Data:      append(json.RawMessage(nil), row.Data...),
		CreatedAt: timeFromTimestamptz(row.CreatedAt),
		UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
	}
}

var _ repositories.SettingsRepository = (*settingsRepository)(nil)

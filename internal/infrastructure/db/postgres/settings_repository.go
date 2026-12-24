package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/postgres/dto"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type settingsRepository struct {
	pool *Pool
}

func (p *Pool) SettingsRepository() repositories.SettingsRepository {
	return &settingsRepository{pool: p}
}

func (r *settingsRepository) q(ctx context.Context) db.Querier {
	return r.pool.queriesOrTx(ctx)
}

func (r *settingsRepository) Get(ctx context.Context, id string) (*entities.Setting, error) {
	row, err := r.q(ctx).GetSetting(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, fmt.Errorf("get setting: %w", err)
	}
	return dto.FromDbSetting(row), nil
}

func (r *settingsRepository) Upsert(ctx context.Context, id string, settings json.RawMessage) (*entities.Setting, error) {
	row, err := r.q(ctx).UpsertSetting(ctx, dto.ToDbUpsertSettingParams(id, settings))
	if err != nil {
		return nil, fmt.Errorf("upsert setting: %w", dto.PgError(err))
	}
	return dto.FromDbSetting(row), nil
}

var _ repositories.SettingsRepository = (*settingsRepository)(nil)

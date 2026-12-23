package dto

import (
	"encoding/json"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

func ToDbUpsertSettingParams(id string, settings json.RawMessage) db.UpsertSettingParams {
	if len(settings) == 0 {
		settings = json.RawMessage(`{}`)
	}
	return db.UpsertSettingParams{
		ID:   id,
		Data: settings,
	}
}

func FromDbSetting(row db.Setting) *entities.Setting {
	return &entities.Setting{
		ID:        row.ID,
		Data:      append(json.RawMessage(nil), row.Data...),
		CreatedAt: timeFromTimestamptz(row.CreatedAt),
		UpdatedAt: timeFromTimestamptz(row.UpdatedAt),
	}
}

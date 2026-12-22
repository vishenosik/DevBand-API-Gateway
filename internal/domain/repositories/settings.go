package repositories

import (
	"context"
	"encoding/json"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type SettingsRepository interface {
	Get(ctx context.Context, id string) (*entities.Setting, error)
	Upsert(ctx context.Context, id string, settings json.RawMessage) (*entities.Setting, error)
}

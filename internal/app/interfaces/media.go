package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/query"
)

type MediaUseCase interface {
	Upload(ctx context.Context, cmd *command.UploadMediaCommand) (*common.MediaResult, error)
	Get(ctx context.Context, q *query.GetMediaQuery) (*common.MediaObject, error)
}

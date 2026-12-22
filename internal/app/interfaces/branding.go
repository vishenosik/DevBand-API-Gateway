package interfaces

import (
	"context"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type BrandingUseCase interface {
	Get(ctx context.Context) (*common.BrandingResult, error)
	GetAsset(ctx context.Context, kind entities.BrandingAssetKind) (*common.BrandingAssetResult, error)
	UpdateName(ctx context.Context, cmd *command.UpdateBrandingNameCommand) (*common.BrandingResult, error)
	SetAsset(ctx context.Context, cmd *command.SetBrandingAssetCommand) (*common.BrandingResult, error)
	ClearAsset(ctx context.Context, kind entities.BrandingAssetKind) (*common.BrandingResult, error)
}

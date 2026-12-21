package branding

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/vishenosik/devband-api-gateway/internal/app/command"
	"github.com/vishenosik/devband-api-gateway/internal/app/common"
	"github.com/vishenosik/devband-api-gateway/internal/app/interfaces"
	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

type useCase struct {
	repo repositories.BrandingRepository
}

func New(repo repositories.BrandingRepository) interfaces.BrandingUseCase {
	return &useCase{repo: repo}
}

func (uc *useCase) Get(ctx context.Context) (*common.BrandingResult, error) {
	branding, err := uc.load(ctx)
	if err != nil {
		return nil, err
	}
	return common.BrandingFromEntity(branding), nil
}

func (uc *useCase) GetAsset(ctx context.Context, kind entities.BrandingAssetKind) (*common.BrandingAssetResult, error) {
	if kind != entities.BrandingAssetLogo && kind != entities.BrandingAssetFavicon {
		return nil, xerrors.BrandingAssetKindInvalidError()
	}
	branding, err := uc.load(ctx)
	if err != nil {
		return nil, err
	}
	asset := branding.Asset(kind)
	if asset.Empty() {
		return nil, xerrors.ErrNotFound
	}
	return &common.BrandingAssetResult{
		Kind:        kind,
		ContentType: asset.ContentType,
		Data:        asset.Data,
		UpdatedAt:   branding.UpdatedAt(),
	}, nil
}

func (uc *useCase) UpdateName(ctx context.Context, cmd *command.UpdateBrandingNameCommand) (*common.BrandingResult, error) {
	if cmd == nil {
		return nil, xerrors.BrandingServiceNameRequiredError()
	}
	branding, err := uc.load(ctx)
	if err != nil {
		return nil, err
	}
	branding.SetServiceName(cmd.ServiceName)
	return uc.save(ctx, branding)
}

func (uc *useCase) SetAsset(ctx context.Context, cmd *command.SetBrandingAssetCommand) (*common.BrandingResult, error) {
	if cmd == nil {
		return nil, xerrors.BrandingAssetRequiredError()
	}
	if cmd.Kind != entities.BrandingAssetLogo && cmd.Kind != entities.BrandingAssetFavicon {
		return nil, xerrors.BrandingAssetKindInvalidError()
	}
	if len(cmd.Body) == 0 {
		return nil, xerrors.BrandingAssetRequiredError()
	}
	if int64(len(cmd.Body)) > entities.MaxBrandingAssetBytes || cmd.Size > entities.MaxBrandingAssetBytes {
		return nil, xerrors.BrandingAssetTooLargeError()
	}

	contentType := entities.NormalizeBrandingContentType(cmd.ContentType)
	if contentType == "" {
		contentType = inferContentType(cmd.Filename)
	}

	branding, err := uc.load(ctx)
	if err != nil {
		return nil, err
	}
	if err := branding.SetAsset(cmd.Kind, &entities.BrandingAsset{
		ContentType: contentType,
		Data:        append([]byte(nil), cmd.Body...),
	}); err != nil {
		return nil, err
	}
	return uc.save(ctx, branding)
}

func (uc *useCase) ClearAsset(ctx context.Context, kind entities.BrandingAssetKind) (*common.BrandingResult, error) {
	if kind != entities.BrandingAssetLogo && kind != entities.BrandingAssetFavicon {
		return nil, xerrors.BrandingAssetKindInvalidError()
	}
	branding, err := uc.load(ctx)
	if err != nil {
		return nil, err
	}
	if err := branding.ClearAsset(kind); err != nil {
		return nil, err
	}
	return uc.save(ctx, branding)
}

func (uc *useCase) load(ctx context.Context) (*entities.InstanceBranding, error) {
	branding, err := uc.repo.Get(ctx)
	if err != nil {
		if errors.Is(err, xerrors.ErrNotFound) {
			return entities.DefaultInstanceBranding(), nil
		}
		return nil, err
	}
	if branding == nil {
		return entities.DefaultInstanceBranding(), nil
	}
	return branding, nil
}

func (uc *useCase) save(ctx context.Context, branding *entities.InstanceBranding) (*common.BrandingResult, error) {
	validated, err := entities.NewValidated(branding)
	if err != nil {
		return nil, err
	}
	saved, err := uc.repo.Save(ctx, validated)
	if err != nil {
		return nil, fmt.Errorf("save branding: %w", err)
	}
	return common.BrandingFromEntity(saved), nil
}

func inferContentType(filename string) string {
	name := strings.ToLower(strings.TrimSpace(filename))
	switch {
	case strings.HasSuffix(name, ".png"):
		return "image/png"
	case strings.HasSuffix(name, ".jpg"), strings.HasSuffix(name, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(name, ".gif"):
		return "image/gif"
	case strings.HasSuffix(name, ".webp"):
		return "image/webp"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".ico"):
		return "image/x-icon"
	default:
		return ""
	}
}

var _ interfaces.BrandingUseCase = (*useCase)(nil)

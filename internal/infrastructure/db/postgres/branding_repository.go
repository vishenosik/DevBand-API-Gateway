package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
	"github.com/vishenosik/devband-api-gateway/internal/domain/repositories"
	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	db "github.com/vishenosik/devband-api-gateway/internal/infrastructure/db/sqlc"
)

type brandingRepository struct {
	queries *db.Queries
}

func NewBrandingRepository(queries *db.Queries) repositories.BrandingRepository {
	return &brandingRepository{queries: queries}
}

func (r *brandingRepository) q(ctx context.Context) *db.Queries {
	return queriesOr(ctx, r.queries)
}

func (r *brandingRepository) Get(ctx context.Context) (*entities.InstanceBranding, error) {
	row, err := r.q(ctx).GetInstanceBranding(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, xerrors.ErrNotFound
		}
		return nil, err
	}
	return fromDBInstanceBranding(row), nil
}

func (r *brandingRepository) Save(
	ctx context.Context,
	branding entities.ValidatedInstanceBranding,
) (*entities.InstanceBranding, error) {
	value := branding.Value
	row, err := r.q(ctx).UpsertInstanceBranding(ctx, db.UpsertInstanceBrandingParams{
		ServiceName:        value.ServiceName(),
		LogoContentType:    textFromAssetContentType(value.Logo()),
		LogoBytes:          bytesFromAsset(value.Logo()),
		FaviconContentType: textFromAssetContentType(value.Favicon()),
		FaviconBytes:       bytesFromAsset(value.Favicon()),
	})
	if err != nil {
		return nil, err
	}
	return fromDBInstanceBranding(row), nil
}

func fromDBInstanceBranding(row db.InstanceBranding) *entities.InstanceBranding {
	return entities.NewInstanceBranding(entities.InstanceBrandingVariants{
		ServiceName: row.ServiceName,
		Logo:        assetFromDB(row.LogoContentType, row.LogoBytes),
		Favicon:     assetFromDB(row.FaviconContentType, row.FaviconBytes),
		UpdatedAt:   timeFromTimestamptz(row.UpdatedAt),
	})
}

func assetFromDB(contentType pgtype.Text, data []byte) *entities.BrandingAsset {
	if len(data) == 0 {
		return nil
	}
	return &entities.BrandingAsset{
		ContentType: stringFromText(contentType),
		Data:        append([]byte(nil), data...),
	}
}

func textFromAssetContentType(asset *entities.BrandingAsset) pgtype.Text {
	if asset.Empty() {
		return pgtype.Text{}
	}
	return textFromString(asset.ContentType)
}

func bytesFromAsset(asset *entities.BrandingAsset) []byte {
	if asset.Empty() {
		return nil
	}
	return append([]byte(nil), asset.Data...)
}

var _ repositories.BrandingRepository = (*brandingRepository)(nil)

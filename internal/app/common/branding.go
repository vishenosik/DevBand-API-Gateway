package common

import (
	"strconv"
	"time"

	"github.com/vishenosik/devband-api-gateway/internal/domain/entities"
)

type BrandingResult struct {
	ServiceName string
	LogoURL     *string
	LogoDarkURL *string
	UpdatedAt   time.Time
}

type BrandingAssetResult struct {
	Kind        entities.BrandingAssetKind
	ContentType string
	Data        []byte
	UpdatedAt   time.Time
}

func BrandingFromEntity(branding *entities.InstanceBranding) *BrandingResult {
	if branding == nil {
		branding = entities.DefaultInstanceBranding()
	}
	result := &BrandingResult{
		ServiceName: branding.ServiceName(),
		UpdatedAt:   branding.UpdatedAt(),
	}
	if !branding.Logo().Empty() {
		url := versionedURL(entities.BrandingLogoURLPath, branding.UpdatedAt())
		result.LogoURL = &url
	}
	if !branding.LogoDark().Empty() {
		url := versionedURL(entities.BrandingLogoDarkURLPath, branding.UpdatedAt())
		result.LogoDarkURL = &url
	}
	return result
}

func versionedURL(path string, updatedAt time.Time) string {
	if updatedAt.IsZero() {
		return path
	}
	return path + "?v=" + strconv.FormatInt(updatedAt.UTC().Unix(), 10)
}

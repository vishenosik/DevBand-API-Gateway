package entities

import (
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hashicorp/go-multierror"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

const (
	DefaultServiceName      = "DevBand"
	MaxServiceNameLen       = 80
	MaxBrandingAssetBytes   = 1 << 20
	BrandingLogoURLPath     = "/api/service/branding/logo"
	BrandingLogoDarkURLPath = "/api/service/branding/logo-dark"
)

type BrandingAssetKind string

const (
	BrandingAssetLogo     BrandingAssetKind = "logo"
	BrandingAssetLogoDark BrandingAssetKind = "logo_dark"
)

func (k BrandingAssetKind) Valid() bool {
	return k == BrandingAssetLogo || k == BrandingAssetLogoDark
}

type BrandingAsset struct {
	ContentType string
	Data        []byte
}

func (a *BrandingAsset) Clone() *BrandingAsset {
	if a == nil {
		return nil
	}
	return &BrandingAsset{
		ContentType: a.ContentType,
		Data:        cloneBytes(a.Data),
	}
}

func (a *BrandingAsset) Empty() bool {
	return a == nil || len(a.Data) == 0
}

type InstanceBranding struct {
	serviceName string
	logo        *BrandingAsset
	logoDark    *BrandingAsset
	updatedAt   time.Time
}

type InstanceBrandingVariants struct {
	ServiceName string
	Logo        *BrandingAsset
	LogoDark    *BrandingAsset
	UpdatedAt   time.Time
}

func NewInstanceBranding(variants InstanceBrandingVariants) *InstanceBranding {
	name := strings.TrimSpace(variants.ServiceName)
	if name == "" {
		name = DefaultServiceName
	}
	updatedAt := variants.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	return &InstanceBranding{
		serviceName: name,
		logo:        variants.Logo.Clone(),
		logoDark:    variants.LogoDark.Clone(),
		updatedAt:   updatedAt.UTC(),
	}
}

func DefaultInstanceBranding() *InstanceBranding {
	return NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: DefaultServiceName,
	})
}

func (b *InstanceBranding) ServiceName() string { return b.serviceName }

func (b *InstanceBranding) Logo() *BrandingAsset { return b.logo.Clone() }

func (b *InstanceBranding) LogoDark() *BrandingAsset { return b.logoDark.Clone() }

func (b *InstanceBranding) UpdatedAt() time.Time { return b.updatedAt }

func (b *InstanceBranding) Asset(kind BrandingAssetKind) *BrandingAsset {
	switch kind {
	case BrandingAssetLogo:
		return b.Logo()
	case BrandingAssetLogoDark:
		return b.LogoDark()
	default:
		return nil
	}
}

func (b *InstanceBranding) SetServiceName(name string) {
	b.serviceName = strings.TrimSpace(name)
	if b.serviceName == "" {
		b.serviceName = DefaultServiceName
	}
	b.updatedAt = time.Now().UTC()
}

func (b *InstanceBranding) SetAsset(kind BrandingAssetKind, asset *BrandingAsset) error {
	switch kind {
	case BrandingAssetLogo:
		b.logo = asset.Clone()
	case BrandingAssetLogoDark:
		b.logoDark = asset.Clone()
	default:
		return xerrors.BrandingAssetKindInvalidError()
	}
	b.updatedAt = time.Now().UTC()
	return nil
}

func (b *InstanceBranding) ClearAsset(kind BrandingAssetKind) error {
	return b.SetAsset(kind, nil)
}

type ValidatedInstanceBranding = *Validated[*InstanceBranding]

func (b InstanceBranding) validate() error {
	var err *multierror.Error

	name := strings.TrimSpace(b.serviceName)
	if name == "" {
		err = multierror.Append(err, xerrors.BrandingServiceNameRequiredError())
	}
	if utf8.RuneCountInString(name) > MaxServiceNameLen {
		err = multierror.Append(err, xerrors.BrandingServiceNameTooLongError())
	}

	if assetErr := validateBrandingAsset(b.logo); assetErr != nil {
		err = multierror.Append(err, assetErr)
	}
	if assetErr := validateBrandingAsset(b.logoDark); assetErr != nil {
		err = multierror.Append(err, assetErr)
	}

	return err.ErrorOrNil()
}

func validateBrandingAsset(asset *BrandingAsset) error {
	if asset == nil {
		return nil
	}
	if len(asset.Data) == 0 {
		return xerrors.BrandingAssetRequiredError()
	}
	if int64(len(asset.Data)) > MaxBrandingAssetBytes {
		return xerrors.BrandingAssetTooLargeError()
	}
	if !isAllowedBrandingContentType(asset.ContentType) {
		return xerrors.BrandingAssetTypeInvalidError()
	}
	return nil
}

func isAllowedBrandingContentType(raw string) bool {
	contentType := strings.TrimSpace(raw)
	if contentType == "" {
		return false
	}
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil {
		contentType = mediaType
	}
	switch strings.ToLower(contentType) {
	case "image/png",
		"image/jpeg",
		"image/gif",
		"image/webp",
		"image/svg+xml",
		"image/x-icon",
		"image/vnd.microsoft.icon":
		return true
	default:
		return false
	}
}

func NormalizeBrandingContentType(raw string) string {
	contentType := strings.TrimSpace(raw)
	if contentType == "" {
		return ""
	}
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil {
		return mediaType
	}
	return contentType
}

type brandingSettingsDocument struct {
	ServiceName string                 `json:"service_name"`
	Logo        *brandingAssetDocument `json:"logo,omitempty"`
	LogoDark    *brandingAssetDocument `json:"logo_dark,omitempty"`
}

type brandingAssetDocument struct {
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"`
}

func (b *InstanceBranding) MarshalSettings() (json.RawMessage, error) {
	if b == nil {
		return json.Marshal(brandingSettingsDocument{ServiceName: DefaultServiceName})
	}
	payload, err := json.Marshal(brandingSettingsDocument{
		ServiceName: b.serviceName,
		Logo:        assetDocument(b.logo),
		LogoDark:    assetDocument(b.logoDark),
	})
	if err != nil {
		return nil, fmt.Errorf("marshal branding settings: %w", err)
	}
	return payload, nil
}

func UnmarshalInstanceBranding(settings json.RawMessage, updatedAt time.Time) (*InstanceBranding, error) {
	if len(settings) == 0 {
		return NewInstanceBranding(InstanceBrandingVariants{UpdatedAt: updatedAt}), nil
	}
	var doc brandingSettingsDocument
	if err := json.Unmarshal(settings, &doc); err != nil {
		return nil, fmt.Errorf("unmarshal branding settings: %w", err)
	}
	return NewInstanceBranding(InstanceBrandingVariants{
		ServiceName: doc.ServiceName,
		Logo:        assetFromDocument(doc.Logo),
		LogoDark:    assetFromDocument(doc.LogoDark),
		UpdatedAt:   updatedAt,
	}), nil
}

func assetDocument(asset *BrandingAsset) *brandingAssetDocument {
	if asset.Empty() {
		return nil
	}
	return &brandingAssetDocument{
		ContentType: asset.ContentType,
		Data:        cloneBytes(asset.Data),
	}
}

func assetFromDocument(doc *brandingAssetDocument) *BrandingAsset {
	if doc == nil || len(doc.Data) == 0 {
		return nil
	}
	return &BrandingAsset{
		ContentType: doc.ContentType,
		Data:        cloneBytes(doc.Data),
	}
}

func cloneBytes(in []byte) []byte {
	if in == nil {
		return nil
	}
	out := make([]byte, len(in))
	copy(out, in)
	return out
}

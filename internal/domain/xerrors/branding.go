package xerrors

import "github.com/vishenosik/xerrors"

func BrandingServiceNameRequiredError() error {
	return xerrors.Validation("branding.service_name_required", nil)
}

func BrandingServiceNameTooLongError() error {
	return xerrors.Validation("branding.service_name_too_long", nil)
}

func BrandingAssetRequiredError() error {
	return xerrors.Validation("branding.asset_required", nil)
}

func BrandingAssetTooLargeError() error {
	return xerrors.Validation("branding.asset_too_large", nil)
}

func BrandingAssetTypeInvalidError() error {
	return xerrors.Validation("branding.asset_type_invalid", nil)
}

func BrandingAssetKindInvalidError() error {
	return xerrors.Validation("branding.asset_kind_invalid", nil)
}

package xerrors

import "github.com/vishenosik/xerrors"

func MediaStorageNotConfiguredError() error {
	return xerrors.Validation("media.storage_not_configured", nil)
}

func MediaRequiredError() error {
	return xerrors.Validation("media.required", nil)
}

func MediaTooLargeError() error {
	return xerrors.Validation("media.too_large", nil)
}

func MediaFilenameInvalidError() error {
	return xerrors.Validation("media.filename_invalid", nil)
}

func MediaKeyInvalidError() error {
	return xerrors.Validation("media.key_invalid", nil)
}

func MediaKindInvalidError() error {
	return xerrors.Validation("media.kind_invalid", nil)
}

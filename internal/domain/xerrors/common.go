package xerrors

import libxerrors "github.com/vishenosik/xerrors"

var (
	ErrValidation = libxerrors.ErrValidation
	ErrNotFound   = libxerrors.ErrNotFound
	ErrAuth       = libxerrors.ErrAuth
	ErrPermission = libxerrors.ErrPermission
	ErrConflict   = libxerrors.ErrConflict
	ErrDependency = libxerrors.ErrDependency
	ErrRateLimit  = libxerrors.ErrRateLimit
	ErrTimeout    = libxerrors.ErrTimeout
	ErrInternal   = libxerrors.ErrInternal
)

var (
	InvalidIDError   = libxerrors.InvalidIDError
	InvalidNameError = libxerrors.InvalidNameError
)

func CreatedAtRequiredError() error {
	return libxerrors.Validation("base.created_at_required", nil)
}

func UpdatedAtRequiredError() error {
	return libxerrors.Validation("base.updated_at_required", nil)
}

func CreatedAtAfterUpdatedAtError() error {
	return libxerrors.Validation("base.created_at_after_updated_at", nil)
}

func InvalidRequestBodyError() error {
	return libxerrors.Validation("common.invalid_request_body", nil)
}

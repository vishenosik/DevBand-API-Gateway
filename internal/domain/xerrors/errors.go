package xerrors

import (
	"errors"

	libxerrors "github.com/vishenosik/xerrors"
)

var (
	ToHTTPStatus = libxerrors.ToHTTPStatus
	ToI18nID     = libxerrors.ToI18nID
)

func ToGQLCode(err error) string {
	switch {
	case errors.Is(err, ErrValidation):
		return "VALIDATION_ERROR"
	case errors.Is(err, ErrNotFound):
		return "NOT_FOUND"
	case errors.Is(err, ErrAuth):
		return "AUTH_ERROR"
	case errors.Is(err, ErrPermission):
		return "PERMISSION_ERROR"
	case errors.Is(err, ErrConflict):
		return "CONFLICT_ERROR"
	case errors.Is(err, ErrDependency):
		return "DEPENDENCY_ERROR"
	case errors.Is(err, ErrRateLimit):
		return "RATE_LIMIT_ERROR"
	case errors.Is(err, ErrTimeout):
		return "TIMEOUT_ERROR"
	default:
		return "INTERNAL_ERROR"
	}
}

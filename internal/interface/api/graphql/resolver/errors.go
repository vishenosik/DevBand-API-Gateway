package resolver

import (
	"errors"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

// nilIfNotFound maps domain not-found errors to nil so nullable GraphQL fields
// resolve as null instead of propagating a top-level error.
func nilIfNotFound(err error) error {
	if errors.Is(err, xerrors.ErrNotFound) {
		return nil
	}
	return err
}

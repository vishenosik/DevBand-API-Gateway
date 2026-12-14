package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
)

func mapPgError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return xerrors.ErrConflict
	}
	return err
}

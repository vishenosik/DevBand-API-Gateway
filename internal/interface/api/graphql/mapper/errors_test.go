//nolint:containedctx
package gqlmapper

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/internal/interface/api/graphql/generated"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

func TestUserErrors(t *testing.T) {
	t.Parallel()

	uuidErr := mustUUIDParseError()
	multi := multierror.Append(nil, xerrors.InvalidIDError(), xerrors.PathRequiredError())

	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want []*generated.UserError
	}{
		{
			name: "nil error",
			ctx:  context.Background(),
			err:  nil,
			want: nil,
		},
		{
			name: "not found russian",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			err:  xerrors.ErrNotFound,
			want: []*generated.UserError{{
				Message: "Ресурс не найден",
				Code:    "NOT_FOUND",
			}},
		},
		{
			name: "not found english",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  xerrors.ErrNotFound,
			want: []*generated.UserError{{
				Message: "Resource not found",
				Code:    "NOT_FOUND",
			}},
		},
		{
			name: "wrapped conflict",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  fmt.Errorf("save: %w", xerrors.ErrConflict),
			want: []*generated.UserError{{
				Message: "Resource conflict",
				Code:    "CONFLICT_ERROR",
			}},
		},
		{
			name: "invalid id",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  xerrors.InvalidIDError(),
			want: []*generated.UserError{{
				Message: "Invalid identifier",
				Code:    "VALIDATION_ERROR",
			}},
		},
		{
			name: "uuid parse error normalized in resolver layer",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			err:  uuidErr,
			want: []*generated.UserError{{
				Message: "Внутренняя ошибка",
				Code:    "INTERNAL_ERROR",
			}},
		},
		{
			name: "host value required",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			err:  xerrors.HostValueRequiredError(),
			want: []*generated.UserError{{
				Message: "Значение хоста не может быть пустым",
				Code:    "VALIDATION_ERROR",
			}},
		},
		{
			name: "path required",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  xerrors.PathRequiredError(),
			want: []*generated.UserError{{
				Message: "Path is required",
				Code:    "VALIDATION_ERROR",
			}},
		},
		{
			name: "validation sentinel",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			err:  xerrors.ErrValidation,
			want: []*generated.UserError{{
				Message: "Ошибка валидации",
				Code:    "VALIDATION_ERROR",
			}},
		},
		{
			name: "duty on vacation",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  xerrors.DutyMemberOnVacationError(),
			want: []*generated.UserError{{
				Message: "Duty member is on vacation",
				Code:    "VALIDATION_ERROR",
			}},
		},
		{
			name: "multi error",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  multi,
			want: []*generated.UserError{
				{Message: "Invalid identifier", Code: "VALIDATION_ERROR"},
				{Message: "Path is required", Code: "VALIDATION_ERROR"},
			},
		},
		{
			name: "internal fallback",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			err:  errors.New("boom"),
			want: []*generated.UserError{{
				Message: "Internal error",
				Code:    "INTERNAL_ERROR",
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, UserErrors(tc.ctx, tc.err))
		})
	}
}

func mustUUIDParseError() error {
	_, err := uuid.Parse("not-a-uuid")
	return err
}

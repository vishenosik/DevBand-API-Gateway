//nolint:containedctx
package dto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	xerrors "github.com/vishenosik/devband-api-gateway/internal/domain/xerrors"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

func TestFromError(t *testing.T) {
	t.Parallel()

	en := i18n.WithLocale(context.Background(), language.English)
	ru := i18n.WithLocale(context.Background(), language.Russian)
	uuidErr := mustUUIDParseError()
	syntaxErr := mustJSONSyntaxError()
	multi := multierror.Append(nil, xerrors.InvalidIDError(), xerrors.PathRequiredError())

	tests := []struct {
		name       string
		ctx        context.Context
		err        error
		wantStatus int
		want       ErrorResponse
	}{
		{
			name:       "nil is internal default locale",
			ctx:        context.Background(),
			err:        nil,
			wantStatus: http.StatusInternalServerError,
			want: ErrorResponse{
				Code:    http.StatusInternalServerError,
				Message: "Внутренняя ошибка",
				Details: "Внутренняя ошибка",
			},
		},
		{
			name:       "invalid request body english",
			ctx:        en,
			err:        ErrInvalidRequestBody,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Invalid request body",
				Details: "Invalid request body",
			},
		},
		{
			name:       "json syntax error",
			ctx:        ru,
			err:        syntaxErr,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Некорректное тело запроса",
				Details: "Некорректное тело запроса",
			},
		},
		{
			name:       "unexpected eof",
			ctx:        en,
			err:        io.ErrUnexpectedEOF,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Invalid request body",
				Details: "Invalid request body",
			},
		},
		{
			name:       "invalid id",
			ctx:        ru,
			err:        ErrInvalidID,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Некорректный идентификатор",
				Details: "Некорректный идентификатор",
			},
		},
		{
			name:       "uuid parse error",
			ctx:        en,
			err:        uuidErr,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Invalid identifier",
				Details: "Invalid identifier",
			},
		},
		{
			name:       "not found",
			ctx:        ru,
			err:        xerrors.ErrNotFound,
			wantStatus: http.StatusNotFound,
			want: ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "Ресурс не найден",
				Details: "Ресурс не найден",
			},
		},
		{
			name:       "conflict english",
			ctx:        en,
			err:        xerrors.ErrConflict,
			wantStatus: http.StatusConflict,
			want: ErrorResponse{
				Code:    http.StatusConflict,
				Message: "Resource conflict",
				Details: "Resource conflict",
			},
		},
		{
			name:       "validation",
			ctx:        ru,
			err:        xerrors.ErrValidation,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Ошибка валидации",
				Details: "Ошибка валидации",
			},
		},
		{
			name:       "path required english",
			ctx:        en,
			err:        xerrors.PathRequiredError(),
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Path is required",
				Details: "Path is required",
			},
		},
		{
			name:       "wrapped path required russian",
			ctx:        ru,
			err:        fmt.Errorf("validate: %w", xerrors.PathRequiredError()),
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Путь эндпоинта не может быть пустым",
				Details: "Путь эндпоинта не может быть пустым",
			},
		},
		{
			name:       "multierror",
			ctx:        en,
			err:        multi,
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Invalid identifier",
				Details: "Invalid identifier; Path is required",
			},
		},
		{
			name:       "wrapped multierror",
			ctx:        en,
			err:        fmt.Errorf("entity: %w", multi),
			wantStatus: http.StatusBadRequest,
			want: ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: "Invalid identifier",
				Details: "Invalid identifier; Path is required",
			},
		},
		{
			name:       "unknown is internal english",
			ctx:        en,
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
			want: ErrorResponse{
				Code:    http.StatusInternalServerError,
				Message: "Internal error",
				Details: "Internal error",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			status, got := FromError(tc.ctx, tc.err)
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, tc.want, got)
		})
	}
}

func mustUUIDParseError() error {
	_, err := uuid.Parse("not-a-uuid")
	return err
}

func mustJSONSyntaxError() error {
	return json.Unmarshal([]byte("{"), &struct{}{})
}

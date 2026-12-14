//nolint:containedctx
package i18n_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
	locales "github.com/vishenosik/devband-api-gateway/pkg/i18n/test/locales"
)

func TestTranslate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ctx  context.Context
		key  string
		want string
	}{
		{
			name: "default locale is english",
			ctx:  context.Background(),
			key:  "error.not_found",
			want: "Resource not found",
		},
		{
			name: "nil context uses english",
			ctx:  nil,
			key:  "error.internal",
			want: "Internal error",
		},
		{
			name: "russian not found",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			key:  "error.not_found",
			want: "Ресурс не найден",
		},
		{
			name: "english not found",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			key:  "error.not_found",
			want: "Resource not found",
		},
		{
			name: "russian validation",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			key:  "error.validation",
			want: "Ошибка валидации",
		},
		{
			name: "english validation",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			key:  "error.validation",
			want: "Validation error",
		},
		{
			name: "russian invalid request body",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			key:  "error.invalid_request_body",
			want: "Некорректное тело запроса",
		},
		{
			name: "english invalid request body",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			key:  "error.invalid_request_body",
			want: "Invalid request body",
		},
		{
			name: "missing key returns key",
			ctx:  i18n.WithLocale(context.Background(), language.English),
			key:  "error.unknown_key",
			want: "error.unknown_key",
		},
		{
			name: "missing key in russian returns key",
			ctx:  i18n.WithLocale(context.Background(), language.Russian),
			key:  "error.unknown_key",
			want: "error.unknown_key",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, i18n.Translate(tc.ctx, locales.GetBundle(), tc.key))
		})
	}
}

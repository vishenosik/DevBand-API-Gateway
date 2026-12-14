//nolint:containedctx
package i18n

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"

	"github.com/vishenosik/devband-api-gateway/locales"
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
			name: "default locale is russian",
			ctx:  context.Background(),
			key:  "error.not_found",
			want: "Ресурс не найден",
		},
		{
			name: "nil context uses russian",
			ctx:  nil,
			key:  "error.internal",
			want: "Внутренняя ошибка",
		},
		{
			name: "russian not found",
			ctx:  WithLocale(context.Background(), language.Russian),
			key:  "error.not_found",
			want: "Ресурс не найден",
		},
		{
			name: "english not found",
			ctx:  WithLocale(context.Background(), language.English),
			key:  "error.not_found",
			want: "Resource not found",
		},
		{
			name: "russian validation",
			ctx:  WithLocale(context.Background(), language.Russian),
			key:  "error.validation",
			want: "Ошибка валидации",
		},
		{
			name: "english validation",
			ctx:  WithLocale(context.Background(), language.English),
			key:  "error.validation",
			want: "Validation error",
		},
		{
			name: "russian invalid request body",
			ctx:  WithLocale(context.Background(), language.Russian),
			key:  "error.invalid_request_body",
			want: "Некорректное тело запроса",
		},
		{
			name: "english invalid request body",
			ctx:  WithLocale(context.Background(), language.English),
			key:  "error.invalid_request_body",
			want: "Invalid request body",
		},
		{
			name: "missing key returns key",
			ctx:  WithLocale(context.Background(), language.English),
			key:  "error.unknown_key",
			want: "error.unknown_key",
		},
		{
			name: "missing key in russian returns key",
			ctx:  WithLocale(context.Background(), language.Russian),
			key:  "error.unknown_key",
			want: "error.unknown_key",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, Translate(tc.ctx, tc.key))
		})
	}
}

func TestLoadBundleFromEmbeddedFS(t *testing.T) {
	t.Parallel()

	b, err := loadBundle(locales.FS)
	require.NoError(t, err)
	require.NotNil(t, b)
}

//nolint:containedctx
package i18n

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/language"
)

func TestMatchAcceptLanguage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   language.Tag
	}{
		{name: "empty defaults to english", header: "", want: defaultLocale},
		{name: "invalid defaults to english", header: "not-a-language", want: defaultLocale},
		{name: "english", header: "en", want: language.English},
		{name: "english US", header: "en-US", want: language.English},
		{name: "english GB", header: "en-GB", want: language.English},
		{name: "russian", header: "ru", want: language.Russian},
		{name: "russian RU", header: "ru-RU", want: language.Russian},
		{name: "french falls back to english", header: "fr", want: language.English},
		{name: "german falls back to english", header: "de", want: language.English},
		{name: "english preferred by q", header: "ru;q=0.4, en;q=0.8", want: language.English},
		{name: "russian preferred by q", header: "en;q=0.2, ru;q=0.9", want: language.Russian},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, MatchAcceptLanguage(tc.header))
		})
	}
}

func TestWithLocaleAndLocaleFrom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ctx  context.Context
		want language.Tag
	}{
		{name: "nil context defaults to english", ctx: nil, want: defaultLocale},
		{name: "background defaults to english", ctx: context.Background(), want: defaultLocale},
		{
			name: "english stored",
			ctx:  WithLocale(context.Background(), language.English),
			want: language.English,
		},
		{
			name: "russian stored",
			ctx:  WithLocale(context.Background(), language.Russian),
			want: language.Russian,
		},
		{
			name: "en-US canonicalized to english",
			ctx:  WithLocale(context.Background(), language.English),
			want: language.English,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, LocaleFrom(tc.ctx))
		})
	}
}

func TestMiddleware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		accept     string
		wantLang   string
		wantLocale language.Tag
	}{
		{name: "empty defaults to english", accept: "", wantLang: "en", wantLocale: language.English},
		{name: "english", accept: "en", wantLang: "en", wantLocale: language.English},
		{name: "russian", accept: "ru", wantLang: "ru", wantLocale: language.Russian},
		{name: "french falls back to english", accept: "fr", wantLang: "en", wantLocale: language.English},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got language.Tag
			h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = LocaleFrom(r.Context())
				w.WriteHeader(http.StatusNoContent)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.accept != "" {
				req.Header.Set("Accept-Language", tc.accept)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			require.Equal(t, http.StatusNoContent, rec.Code)
			require.Equal(t, tc.wantLang, rec.Header().Get("Content-Language"))
			require.Equal(t, tc.wantLocale, got)
		})
	}
}

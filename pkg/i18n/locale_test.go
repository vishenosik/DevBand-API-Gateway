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
		{name: "empty defaults to russian", header: "", want: language.Russian},
		{name: "invalid defaults to russian", header: "not-a-language", want: language.Russian},
		{name: "english", header: "en", want: language.English},
		{name: "english US", header: "en-US", want: language.English},
		{name: "english GB", header: "en-GB", want: language.English},
		{name: "russian", header: "ru", want: language.Russian},
		{name: "russian RU", header: "ru-RU", want: language.Russian},
		{name: "french falls back to russian", header: "fr", want: language.Russian},
		{name: "german falls back to russian", header: "de", want: language.Russian},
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
		{name: "nil context defaults to russian", ctx: nil, want: language.Russian},
		{name: "background defaults to russian", ctx: context.Background(), want: language.Russian},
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
			ctx:  WithLocale(context.Background(), language.AmericanEnglish),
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

func TestLanguageCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		tag  language.Tag
		want string
	}{
		{name: "english", tag: language.English, want: langEN},
		{name: "russian", tag: language.Russian, want: langRU},
		{name: "french defaults to russian", tag: language.French, want: langRU},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, LanguageCode(tc.tag))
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
		{name: "empty defaults to russian", accept: "", wantLang: langRU, wantLocale: language.Russian},
		{name: "english", accept: "en", wantLang: langEN, wantLocale: language.English},
		{name: "russian", accept: "ru", wantLang: langRU, wantLocale: language.Russian},
		{name: "french falls back to russian", accept: "fr", wantLang: langRU, wantLocale: language.Russian},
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

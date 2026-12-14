package i18n

import (
	"context"
	"net/http"

	"golang.org/x/text/language"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tag := MatchAcceptLanguage(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Language", LanguageCode(tag))
		next.ServeHTTP(w, r.WithContext(WithLocale(r.Context(), tag)))
	})
}

func WithLocale(ctx context.Context, tag language.Tag) context.Context {
	return context.WithValue(ctx, localeKey{}, canonicalize(tag))
}

func LocaleFrom(ctx context.Context) language.Tag {
	if ctx == nil {
		return language.Russian
	}
	tag, ok := ctx.Value(localeKey{}).(language.Tag)
	if !ok {
		return language.Russian
	}
	return canonicalize(tag)
}

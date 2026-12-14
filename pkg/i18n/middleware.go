package i18n

import (
	"net/http"
)

const (
	headerAcceptLanguage  = "Accept-Language"
	headerContentLanguage = "Content-Language"
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tag := MatchAcceptLanguage(r.Header.Get(headerAcceptLanguage))
		w.Header().Set(headerContentLanguage, tag.String())
		next.ServeHTTP(w, r.WithContext(WithLocale(r.Context(), tag)))
	})
}

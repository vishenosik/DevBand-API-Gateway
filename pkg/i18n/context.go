package i18n

import (
	"context"

	"golang.org/x/text/language"
)

type localeKey struct{}

func WithLocale(ctx context.Context, tag language.Tag) context.Context {
	return context.WithValue(ctx, localeKey{}, tag)
}

func LocaleFrom(ctx context.Context) language.Tag {
	if ctx == nil {
		return defaultLocale
	}
	tag, ok := ctx.Value(localeKey{}).(language.Tag)
	if !ok {
		return defaultLocale
	}
	return tag
}

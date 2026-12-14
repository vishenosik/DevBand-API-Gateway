package xerrors

import (
	"context"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	libxerrors "github.com/vishenosik/xerrors"

	"github.com/vishenosik/devband-api-gateway/internal/domain/xerrors/locales"
	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

type LocalizableError = libxerrors.LocalizableError

type goI18nLocalizer struct{}

func (goI18nLocalizer) Localize(ctx context.Context, messageID string, fields map[string]any) (string, error) {
	loc := goi18n.NewLocalizer(locales.GetBundle(), i18n.LocaleFrom(ctx).String())
	return loc.Localize(&goi18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: fields,
	})
}

// Localize renders a domain error using embedded go-i18n catalogs.
func Localize(ctx context.Context, err *libxerrors.LocalizableError) string {
	return err.Localize(ctx, goI18nLocalizer{})
}

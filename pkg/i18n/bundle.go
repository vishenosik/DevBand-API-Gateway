package i18n

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/BurntSushi/toml"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pkg/errors"
	"golang.org/x/text/language"
)

type Bundle = goi18n.Bundle

type Localizer struct {
	*goi18n.Localizer
}

func GetBundle(fsys fs.FS, files []string) (*Bundle, error) {
	loaded, err := loadBundle(fsys, files)
	if err != nil {
		return nil, errors.Wrap(err, "load i18n catalogs")
	}
	return loaded, nil
}

func NewLocalizer(bundle *Bundle, lang language.Tag) *Localizer {
	return &Localizer{
		Localizer: goi18n.NewLocalizer(bundle, lang.String()),
	}
}

func newEmptyBundle() *goi18n.Bundle {
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	return b
}

func loadBundle(fsys fs.FS, files []string) (*Bundle, error) {
	b := newEmptyBundle()
	for _, name := range files {
		if _, err := b.LoadMessageFileFS(fsys, name); err != nil {
			return nil, fmt.Errorf("load locale catalog %s: %w", name, err)
		}
	}
	return b, nil
}

func Translate(ctx context.Context, bundle *Bundle, key string, args ...any) string {
	return NewLocalizer(bundle, LocaleFrom(ctx)).Translate(key, args...)
}

func (l *Localizer) Translate(key string, args ...any) string {
	translated, err := l.Localize(&goi18n.LocalizeConfig{
		MessageID: key,
		DefaultMessage: &goi18n.Message{
			ID: key,
		},
		TemplateData: makeArgsMap(args),
	})
	if err != nil {
		return key
	}
	return translated
}

func Any(key string, value any) Arg {
	return Arg{
		key:   key,
		value: value,
	}
}

type Arg struct {
	key   string
	value any
}

func makeArgsMap(args []any) map[string]any {
	argsMap := make(map[string]any)
	for _, arg := range args {
		if arg, ok := arg.(Arg); ok {
			argsMap[arg.key] = arg.value
		}
	}
	return argsMap
}

package i18n

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"

	"github.com/BurntSushi/toml"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"

	"github.com/vishenosik/devband-api-gateway/locales"
)

// Bundle is a go-i18n message catalog (e.g. app locales or xerrors catalogs).
type Bundle = goi18n.Bundle

const (
	langEN = "en"
	langRU = "ru"
)

var (
	bundleOnce sync.Once
	bundle     *goi18n.Bundle
)

func getBundle() *goi18n.Bundle {
	bundleOnce.Do(func() {
		loaded, err := loadBundle(locales.FS)
		if err != nil {
			slog.Error("load i18n catalogs", "err", err)
			bundle = newEmptyBundle()
			return
		}
		bundle = loaded
	})
	return bundle
}

func newEmptyBundle() *goi18n.Bundle {
	b := goi18n.NewBundle(language.English)
	b.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	return b
}

func loadBundle(fsys fs.FS) (*goi18n.Bundle, error) {
	return loadBundleFiles(fsys, []string{"active.en.toml", "active.ru.toml"})
}

// GetBundle loads the given TOML catalogs from fsys (used by domain error locales).
func GetBundle(fsys fs.FS, files []string) (*Bundle, error) {
	return loadBundleFiles(fsys, files)
}

func loadBundleFiles(fsys fs.FS, files []string) (*goi18n.Bundle, error) {
	b := newEmptyBundle()
	for _, name := range files {
		if _, err := b.LoadMessageFileFS(fsys, name); err != nil {
			return nil, fmt.Errorf("load locale catalog %s: %w", name, err)
		}
	}
	return b, nil
}

type Localizer struct {
	*goi18n.Localizer
}

func NewLocalizer(lang language.Tag) *Localizer {
	return NewBundleLocalizer(getBundle(), lang)
}

// NewBundleLocalizer builds a localizer for an arbitrary message bundle.
func NewBundleLocalizer(bundle *Bundle, lang language.Tag) *Localizer {
	return &Localizer{
		Localizer: goi18n.NewLocalizer(bundle, lang.String()),
	}
}

func Translate(ctx context.Context, key string, args ...Arg) string {
	return NewLocalizer(LocaleFrom(ctx)).Translate(ctx, key, args...)
}

// TranslateBundle localizes key using bundle and Accept-Language from ctx.
func TranslateBundle(ctx context.Context, bundle *Bundle, key string, args ...any) string {
	return NewBundleLocalizer(bundle, LocaleFrom(ctx)).TranslateMessage(key, args...)
}

func (l *Localizer) Translate(
	ctx context.Context,
	key string,
	args ...Arg,
) string {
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

func makeArgsMap(args []Arg) map[string]any {
	argsMap := make(map[string]any)
	for _, arg := range args {
		argsMap[arg.key] = arg.value
	}
	return argsMap
}

// TranslateMessage localizes key without requiring context (bundle-localizer API).
func (l *Localizer) TranslateMessage(key string, args ...any) string {
	translated, err := l.Localize(&goi18n.LocalizeConfig{
		MessageID: key,
		DefaultMessage: &goi18n.Message{
			ID: key,
		},
		TemplateData: makeAnyArgsMap(args),
	})
	if err != nil {
		return key
	}
	return translated
}

func makeAnyArgsMap(args []any) map[string]any {
	argsMap := make(map[string]any)
	for _, arg := range args {
		if arg, ok := arg.(Arg); ok {
			argsMap[arg.key] = arg.value
		}
	}
	return argsMap
}

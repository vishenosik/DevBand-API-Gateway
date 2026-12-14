package locales

import (
	"embed"
	"fmt"
	"sync"

	"github.com/vishenosik/devband-api-gateway/pkg/i18n"
)

// FS is the embedded go-i18n TOML catalogs (en/ru).
//
//go:embed *.toml
var fsys embed.FS

var (
	bundleOnce sync.Once
	bundle     *i18n.Bundle
)

func GetBundle() *i18n.Bundle {
	bundleOnce.Do(func() {
		b, err := i18n.GetBundle(fsys, fileNames())
		if err != nil {
			panic(err)
		}
		bundle = b
	})
	return bundle
}

func fileNames() []string {
	langs := i18n.SupportedLocaleStrings()
	names := make([]string, 0, len(langs))
	for _, lang := range langs {
		names = append(names, fileName(lang))
	}
	return names
}

func fileName(lang string) string {
	return fmt.Sprintf("errors.%s.toml", lang)
}

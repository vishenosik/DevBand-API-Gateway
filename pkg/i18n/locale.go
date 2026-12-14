package i18n

import (
	"golang.org/x/text/language"
)

var defaultLocale = language.English

var supportedLocales = [...]language.Tag{
	language.English,
	language.Russian,
}

var matcher = language.NewMatcher(SupportedLocales())

func SupportedLocales() []language.Tag {
	return supportedLocales[:]
}

func SupportedLocaleStrings() []string {
	bases := make([]string, 0, len(SupportedLocales()))
	for _, locale := range SupportedLocales() {
		bases = append(bases, locale.String())
	}
	return bases
}

func MatchAcceptLanguage(header string) language.Tag {
	if header == "" {
		return defaultLocale
	}
	tags, _, err := language.ParseAcceptLanguage(header)
	if err != nil || len(tags) == 0 {
		return defaultLocale
	}
	tag, _, conf := matcher.Match(tags...)
	if conf < language.High {
		return defaultLocale
	}
	for _, locale := range SupportedLocales() {
		lbase, _ := locale.Base()
		tbase, _ := tag.Base()

		if lbase.String() == tbase.String() {
			return locale
		}
	}
	return defaultLocale
}

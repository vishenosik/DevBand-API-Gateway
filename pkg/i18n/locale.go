package i18n

import (
	"golang.org/x/text/language"
)

type localeKey struct{}

var matcher = language.NewMatcher([]language.Tag{
	language.Russian,
	language.English,
})

func MatchAcceptLanguage(header string) language.Tag {
	if header == "" {
		return language.Russian
	}
	tags, _, err := language.ParseAcceptLanguage(header)
	if err != nil || len(tags) == 0 {
		return language.Russian
	}
	tag, _, conf := matcher.Match(tags...)
	if conf < language.High {
		return language.Russian
	}
	return canonicalize(tag)
}

func LanguageCode(tag language.Tag) string {
	base, conf := tag.Base()
	if conf == language.No {
		return langRU
	}
	if base.String() == langEN {
		return langEN
	}
	return langRU
}

func canonicalize(tag language.Tag) language.Tag {
	if LanguageCode(tag) == langEN {
		return language.English
	}
	return language.Russian
}

// SupportedLocaleStrings returns base language codes for embedded catalogs (en, ru).
func SupportedLocaleStrings() []string {
	return []string{langEN, langRU}
}

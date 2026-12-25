// Package i18n resolves the desktop language independently of the database
// connection, engine locale, and the shell used to start an MCP client.
package i18n

import "strings"

type Language struct {
	Preference string `json:"preference"`
	Locale     string `json:"locale"`
}

func Parse(preference, system string) Language {
	switch preference {
	case "zh", "en":
		return Language{Preference: preference, Locale: preference}
	}
	language, _, _ := strings.Cut(strings.NewReplacer("_", "-", ".", "-", ":", "-", "@", "-").Replace(strings.ToLower(system)), "-")
	locale := "en"
	if language == "zh" || language == "yue" || language == "cmn" {
		locale = "zh"
	}
	return Language{Preference: "auto", Locale: locale}
}

func Resolve(preference string) Language {
	if preference == "zh" || preference == "en" {
		return Language{Preference: preference, Locale: preference}
	}
	return Parse("auto", systemLanguage())
}

func (l Language) Text(zh, en string) string {
	if l.Locale == "zh" {
		return zh
	}
	return en
}

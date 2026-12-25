package store

import (
	"errors"

	"dbbridge/internal/i18n"
)

// Language reads the small shared preference on demand so even previously
// launched MCP subprocesses use the new locale for future error responses.
func (s *Store) Language() i18n.Language {
	var pref string
	if s.db.QueryRow("SELECT value FROM settings WHERE key='language'").Scan(&pref) != nil {
		pref = "auto"
	}
	return i18n.Resolve(pref)
}

func (s *Store) SetLanguage(preference string) (i18n.Language, error) {
	if preference != "auto" && preference != "zh" && preference != "en" {
		return s.Language(), errors.New("无效的语言选项")
	}
	if _, err := s.db.Exec("INSERT INTO settings(key,value) VALUES('language',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", preference); err != nil {
		return s.Language(), errors.New("无法保存语言设置，请稍后重试")
	}
	return i18n.Resolve(preference), nil
}

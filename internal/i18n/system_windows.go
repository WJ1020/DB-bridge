package i18n

import "syscall"

// Primary LANGID for all Chinese UI variants is 0x04.
var getUILanguage = syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")

func systemLanguage() string {
	id, _, _ := getUILanguage.Call()
	if id&0x3ff == 4 {
		return "zh"
	}
	return "en"
}

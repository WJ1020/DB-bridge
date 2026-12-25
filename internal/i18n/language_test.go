package i18n

import "testing"

func TestFallbackAndOverride(t *testing.T) {
	for _, tc := range []struct{ pref, system, want string }{
		{"auto", "zh-Hans-CN", "zh"}, {"auto", "zh_TW.UTF-8", "zh"}, {"auto", "en-GB", "en"},
		{"auto", "fr-FR", "en"}, {"auto", "C", "en"}, {"auto", "", "en"}, {"en", "zh-Hans", "en"}, {"zh", "en_US", "zh"},
	} {
		if got := Parse(tc.pref, tc.system); got.Locale != tc.want || got.Preference != tc.pref {
			t.Errorf("got %+v for %+v", got, tc)
		}
	}
	if Resolve("en").Text("中文", "English") != "English" || Resolve("zh").Text("中文", "English") != "中文" {
		t.Fatal("incorrect translation")
	}
}

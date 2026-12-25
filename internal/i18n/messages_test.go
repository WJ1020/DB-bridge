package i18n

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestTranslate(t *testing.T) {
	if Translate("en", nil) != nil {
		t.Fatal("nil should remain nil")
	}
	for zh, en := range english {
		if strings.TrimSpace(en) == "" || containsHan(en) {
			t.Errorf("missing English translation for %q", zh)
		}
		err := errors.New(zh)
		for locale, want := range map[string]string{"en": en, "zh": zh, "": zh} {
			got := Translate(locale, err)
			if got.Error() != want || !errors.Is(got, err) {
				t.Errorf("unexpected %s translation for %q", locale, zh)
			}
		}
	}
}

func TestUnknownErrorsStayPrivate(t *testing.T) {
	cause := errors.New("请输入数据库密码")
	raw := fmt.Errorf("private-token: %w", cause)
	for _, locale := range []string{"zh", "en", "other"} {
		got := Translate(locale, raw)
		if strings.Contains(got.Error(), "private-token") || !errors.Is(got, cause) || containsHan(got.Error()) == (locale == "en") {
			t.Fatalf("unsafe or incorrect fallback for %q", locale)
		}
	}
}

func containsHan(text string) bool {
	return strings.IndexFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) }) >= 0
}

// Inspect static error constructors in the desktop and internal packages.
// A new public message must have a translation before it can ship.
func TestErrorTranslationsComplete(t *testing.T) {
	files := token.NewFileSet()
	for _, pattern := range []string{"../../*.go", "../../internal/*/*.go"} {
		names, err := filepath.Glob(filepath.FromSlash(pattern))
		if err != nil || len(names) == 0 {
			t.Fatalf("cannot enumerate %s: %v", pattern, err)
		}
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(files, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}
				fn, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || fn.Sel.Name != "New" && fn.Sel.Name != "Errorf" {
					return true
				}
				lit, ok := call.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				msg, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Error(err)
				}
				if containsHan(msg) && english[msg] == "" {
					t.Errorf("%s: missing translation for %q", files.Position(lit.Pos()), msg)
				}
				return true
			})
		}
	}
}

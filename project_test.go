package main

import (
	"errors"
	"strings"
	"testing"
)

func TestProjectPages(t *testing.T) {
	for page, want := range map[string]string{
		"details": "https://github.com/WJ1020/DB-bridge/blob/main/README.md",
		"issue":   "https://github.com/WJ1020/DB-bridge/issues/new",
	} {
		var opened []string
		err := openProjectPage(page, func(url string) error {
			opened = append(opened, url)
			return nil
		})
		if err != nil || len(opened) != 1 || opened[0] != want {
			t.Errorf("%s opened %v, error %v", page, opened, err)
		}
	}
}

func TestRejectUntrustedProjectPages(t *testing.T) {
	for _, page := range []string{"", "https://example.org", "file:///tmp/test", "issue?body=secret", "details#other", "../issues"} {
		if err := openProjectPage(page, func(string) error {
			t.Fatal("unexpected browser launch")
			return nil
		}); err == nil {
			t.Error("unexpected page accepted")
		}
	}
}

func TestProjectBrowserFailure(t *testing.T) {
	err := openProjectPage("issue", func(string) error {
		return errors.New("private browser path")
	})
	if err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("expected a safe launch error")
	}
}

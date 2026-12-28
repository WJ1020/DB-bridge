package main

import (
	"errors"

	"github.com/pkg/browser"
)

const projectURL = "https://github.com/WJ1020/DB-bridge"

// Only desktop UI actions can reach this binding. Do not accept a URL or
// include connection data, client names, logs or error text in a public issue.
func (a *App) OpenProjectPage(page string) error {
	return openProjectPage(page, browser.OpenURL)
}

func openProjectPage(page string, open func(string) error) error {
	var target string
	switch page {
	case "details":
		target = projectURL + "/blob/main/README.md"
	case "issue":
		target = projectURL + "/issues/new"
	default:
		return errors.New("不支持的项目页面")
	}
	if err := open(target); err != nil {
		return errors.New("无法在默认浏览器中打开 GitHub")
	}
	return nil
}

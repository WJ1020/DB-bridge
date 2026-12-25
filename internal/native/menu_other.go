//go:build !darwin

// Package native handles platform-specific desktop controls outside the webview.
package native

// Windows and Linux have no Wails application menu in DB Bridge.
func LocalizeMenu(locale string) {}

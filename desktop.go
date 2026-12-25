package main

import (
	"context"
	"embed"
	"os"
	"time"

	"dbbridge/internal/clients"
	"dbbridge/internal/db"
	"dbbridge/internal/i18n"
	"dbbridge/internal/model"
	"dbbridge/internal/native"
	"dbbridge/internal/server"
	"dbbridge/internal/store"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// App is the complete desktop API. Never expose a method returning a secret.
type App struct {
	ctx        context.Context
	repo       *store.Store
	executable string
}

func desktop(repo *store.Store) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	a := &App{repo: repo, executable: executable}
	return wails.Run(&options.App{
		Title: "DB Bridge", Width: 1040, Height: 720, MinWidth: 840, MinHeight: 570,
		BackgroundColour: options.NewRGB(248, 250, 251),
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { a.ctx = ctx },
		OnDomReady:       func(context.Context) { native.LocalizeMenu(repo.Language().Locale) },
		ErrorFormatter:   func(err error) any { return i18n.Translate(repo.Language().Locale, err).Error() },
		Bind:             []any{a},
	})
}

func (a *App) Language() i18n.Language { return a.repo.Language() }

func (a *App) SetLanguage(preference string) (i18n.Language, error) {
	lang, err := a.repo.SetLanguage(preference)
	if err == nil {
		native.LocalizeMenu(lang.Locale)
	}
	return lang, err
}

func (a *App) ListConnections() ([]model.Connection, error) { return a.repo.List() }
func (a *App) SaveConnection(c model.Connection, password string) (model.Connection, error) {
	return a.repo.Save(c, password)
}
func (a *App) DeleteConnection(id string) error { return a.repo.Delete(id) }
func (a *App) TestConnection(c model.Connection, password string) error {
	start := time.Now()
	pw, err := a.repo.ForTest(c, password)
	if err != nil {
		return err
	}
	err = db.Test(a.ctx, c, pw)
	_ = a.repo.Record(c.Name, "test_connection", err == nil, 0, start)
	return err
}
func (a *App) ListActivity() ([]model.Activity, error) { return a.repo.Activity() }
func (a *App) Clients() ([]clients.Client, error)      { return clients.List(a.executable) }
func (a *App) TestMCP() (int, error)                   { return server.Probe(a.ctx, a.executable, version) }
func (a *App) SetClient(id string, enabled bool) error { return clients.Set(a.executable, id, enabled) }
func (a *App) CopyText(text string) error              { return runtime.ClipboardSetText(a.ctx, text) }

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"dbbridge/internal/i18n"
	"dbbridge/internal/server"
	"dbbridge/internal/store"
	"dbbridge/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const version = "0.2.0"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("DB Bridge", version)
		return
	}
	mcpMode := len(os.Args) == 2 && os.Args[1] == "--mcp"
	if len(os.Args) > 1 && !mcpMode {
		fmt.Fprintln(os.Stderr, i18n.Resolve("auto").Text("用法", "Usage"), "db-bridge [--mcp | --version]")
		os.Exit(2)
	}
	if err := start(mcpMode); err != nil {
		fmt.Fprintln(os.Stderr, i18n.Resolve("auto").Text("DB Bridge 启动失败，请检查用户目录权限、桌面环境或 MCP 客户端。", "DB Bridge could not start. Check permissions, the desktop session or your MCP client."))
		os.Exit(1)
	}
}

func start(mcpMode bool) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	repo, err := store.Open(filepath.Join(dir, "DB Bridge"), vault.System{})
	if err != nil {
		return err
	}
	defer repo.Close()
	if mcpMode {
		return server.New(repo, version).Run(context.Background(), &mcp.StdioTransport{})
	}
	return desktop(repo)
}

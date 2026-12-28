package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dbbridge/internal/model"
	"dbbridge/internal/store"
	"dbbridge/internal/vault"
)

// Guard the entire public Wails surface. In particular no password retrieval,
// arbitrary command execution or generic file access is bound to JavaScript.
func TestDesktopBindings(t *testing.T) {
	typ := reflect.TypeOf(&App{})
	names := []string{"ChooseSSHKey", "Clients", "CopyText", "DeleteConnection", "Language", "ListActivity", "ListConnections", "OpenProjectPage", "SSHHostFingerprint", "SaveConnection", "SetClient", "SetLanguage", "TestConnection", "TestMCP"}
	if typ.NumMethod() != len(names) {
		t.Fatal("review new desktop bindings")
	}
	for _, name := range names {
		if _, ok := typ.MethodByName(name); !ok {
			t.Fatal("missing method", name)
		}
	}
	repo, err := store.Open(t.TempDir(), vault.System{})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	app := App{ctx: context.Background(), repo: repo}
	if got, err := app.ListConnections(); err != nil || len(got) != 0 {
		t.Fatal(err)
	}
	if got, err := app.ListActivity(); err != nil || len(got) != 0 {
		t.Fatal(err)
	}
	if _, err := app.SSHHostFingerprint("invalid:host", 22); err == nil {
		t.Fatal("invalid SSH address")
	}
	if _, err := app.SaveConnection(model.Connection{}, "", ""); err == nil {
		t.Fatal("empty profile")
	}
	if err := app.TestConnection(model.Connection{}, "", ""); err == nil {
		t.Fatal("empty profile")
	}
	if err := app.DeleteConnection("absent"); err == nil {
		t.Fatal("unknown profile")
	}
}

// Re-enter the test binary as the real stdio server. The parent has already
// moved all config paths to its own temporary directory.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--mcp" && os.Getenv("DBBRIDGE_CHILD_TEST") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestMCPProbe(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(key, home)
	}
	t.Setenv("DBBRIDGE_CHILD_TEST", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app := App{ctx: context.Background(), executable: exe}
	if n, err := app.TestMCP(); err != nil || n != 6 {
		t.Fatal("stdio probe", n, err)
	}
	app.executable = filepath.Join(home, "missing")
	if n, err := app.TestMCP(); err == nil || n != 0 || strings.Contains(err.Error(), home) {
		t.Fatal("unexpected error for missing executable", n, err)
	}
}

// Verify the real installed CLI can parse our generated entry without reading
// or editing the developer's client configuration.
func TestIsolatedCodex(t *testing.T) {
	if os.Getenv("DBBRIDGE_TEST_CODEX") != "1" {
		t.Skip("requires Codex CLI")
	}
	path, err := exec.LookPath("codex")
	if err != nil {
		t.Fatal(err)
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	exe := filepath.Join(home, "中文 路径", "db-bridge")
	a := App{executable: exe}
	if err := a.SetClient("codex", true); err != nil {
		t.Fatal(err)
	}
	list, err := a.Clients()
	if err != nil || !list[0].Configured {
		t.Fatal("registration", err)
	}
	cmd := exec.Command(path, "mcp", "get", "db_bridge", "--json")
	cmd.Dir = home
	data, err := cmd.Output()
	if err != nil || !json.Valid(data) || !strings.Contains(string(data), "--mcp") {
		t.Fatal("Codex did not recognize MCP configuration", err)
	}
	if err := a.SetClient("codex", false); err != nil {
		t.Fatal(err)
	}
}

// Use a packaged DB Bridge and a real Qwen Code CLI. Both processes run with
// an empty home and a minimal environment, without API keys or any profiles.
func TestIsolatedQwen(t *testing.T) {
	bin := os.Getenv("DBBRIDGE_TEST_QWEN_BINARY")
	if bin == "" {
		t.Skip("requires Qwen Code and the path of a release binary")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	cli, err := exec.LookPath("qwen")
	if err != nil {
		t.Fatal(err)
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)
	a := App{executable: bin}
	if err := a.SetClient("qwen", true); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "mcp", "list")
	cmd.Dir = home
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "USERPROFILE=" + home,
		"APPDATA=" + home, "XDG_CONFIG_HOME=" + home, "LANG=en_US.UTF-8", "NO_COLOR=1"}
	if root := os.Getenv("SYSTEMROOT"); root != "" {
		cmd.Env = append(cmd.Env, "SYSTEMROOT="+root)
	}
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "db_bridge:") || !strings.Contains(string(output), "Connected") {
		t.Fatalf("Qwen Code MCP status: %v\n%.500s", err, output)
	}
	if err := a.SetClient("qwen", false); err != nil {
		t.Fatal(err)
	}
}

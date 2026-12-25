package clients

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// Isolate every client, even if the caller already has custom config locations.
func isolated(t *testing.T) (string, string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "Roaming"))
	t.Setenv("CODEX_HOME", "")
	return home, filepath.Join(home, "程序", "DB Bridge.app", "DB Bridge")
}

func get(t *testing.T, exe, id string) Client {
	t.Helper()
	list, err := List(exe)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("missing client %q", id)
	return Client{}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFirstLaunch(t *testing.T) {
	home, exe := isolated(t)
	all, err := List(exe)
	if err != nil || len(all) < 3 {
		t.Fatal(err, all)
	}
	if files, err := os.ReadDir(home); err != nil || len(files) != 0 {
		t.Fatalf("List wrote files: %v, %v", files, err)
	}
	for _, c := range all {
		if c.Configured || c.Conflict {
			t.Fatal(c)
		}
		if c.Command != exe {
			t.Fatal("unexpected command", c.ID)
		}
		if c.Path == "" {
			if c.ID != "deepseek" && !json.Valid([]byte(c.Config)) || Set(exe, c.ID, true) == nil {
				t.Fatal(c)
			}
			continue
		}
		if !strings.HasPrefix(c.Path, home+string(os.PathSeparator)) {
			t.Fatalf("unisolated client: %q", c.Path)
		}
		if err := Set(exe, c.ID, false); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(c.Path); !os.IsNotExist(err) {
			t.Fatal("remove created file")
		}
		if err := Set(exe, c.ID, true); err != nil {
			t.Fatal(err)
		}
		body := read(t, c.Path)
		if !get(t, exe, c.ID).Configured || strings.TrimSpace(body) != c.Config {
			t.Fatal(body)
		}
		cfg := map[string]map[string]struct {
			Command string   `json:"command" toml:"command"`
			Args    []string `json:"args" toml:"args"`
		}{}
		key := "mcpServers"
		if c.ID == "codex" {
			key = "mcp_servers"
			err = toml.Unmarshal([]byte(body), &cfg)
		} else {
			err = json.Unmarshal([]byte(body), &cfg)
		}
		v := cfg[key][service]
		if err != nil || v.Command != exe || len(v.Args) != 1 || v.Args[0] != "--mcp" {
			t.Fatal(v, err)
		}
		if err := Set(exe, c.ID, false); err != nil {
			t.Fatal(err)
		}
		if get(t, exe, c.ID).Configured {
			t.Fatal("still registered")
		}
	}
	if runtime.GOOS != "linux" {
		get(t, exe, "claude")
	}
	if _, err := List("relative"); err == nil {
		t.Fatal("expected absolute path")
	}
	if err := Set(exe, "../other", true); err == nil {
		t.Fatal("expected client allowlist")
	}
}

func TestLocalConnectors(t *testing.T) {
	home, exe := isolated(t)
	exe += " '中文' \"folder\" & \\ path"
	qwen := get(t, exe, "qwen")
	if qwen.Path != filepath.Join(home, ".qwen", "settings.json") {
		t.Fatal(qwen.Path)
	}
	for _, id := range []string{"doubao", "qwenwork", "generic"} {
		c := get(t, exe, id)
		if c.Path != "" || c.Config != qwen.Config {
			t.Fatal(c)
		}
	}
	h := get(t, exe, "deepseek")
	if h.Path != "" || !strings.HasPrefix(h.Config, "- insert:\n") ||
		!strings.Contains(h.Config, "serverName: db_bridge\n        transport: stdio\n") ||
		!strings.Contains(h.Config, `args: ["--mcp"]`) {
		t.Fatal(h)
	}
	_, tail, _ := strings.Cut(h.Config, "command: ")
	quoted, _, _ := strings.Cut(tail, "\n")
	var cmd string
	if err := json.Unmarshal([]byte(quoted), &cmd); err != nil || cmd != exe {
		t.Fatal("command path did not round trip", err)
	}
}

func TestPreserveUnrelatedSettings(t *testing.T) {
	home, exe := isolated(t)
	t.Setenv("CODEX_HOME", filepath.Join(home, "另一个位置"))
	if runtime.GOOS != "windows" {
		exe += " \"test\" & \\ path"
	}
	for _, test := range []struct{ id, original string }{
		{"codex", "# first comment\nmodel = 'abc'\n\n[mcp_servers.other]\ncommand = \"other\" # comment\n"},
		{"codex", "[a]\r\nsecret = 'hidden'\r\n"},
		{"codex", "# an existing file with no final newline"},
		{"cursor", "  { \"mcpServers\": {},  \"a\":1.000000000000000000001 }  \n"},
		{"cursor", "\n{\"x\":\"hidden\",\"mcpServers\": {\"other\": {\"args\": [1,2]}}}"},
		{"cursor", "{\n  \"prefs\": { \"foo\": 1, \"bar\": true }\n}\n"},
		{"cursor", "{}\n"},
		{"qwen", "{\"model\": {\"name\": \"test\"}, \"mcpServers\":{\"other\":{\"command\":\"hidden\"}}}"},
	} {
		c := get(t, exe, test.id)
		if c.ID == "codex" && filepath.Dir(c.Path) != os.Getenv("CODEX_HOME") {
			t.Fatal("CODEX_HOME ignored")
		}
		write(t, c.Path, test.original)
		for _, enabled := range []bool{true, true, false, false} {
			if err := Set(exe, c.ID, enabled); err != nil {
				t.Fatal(err)
			}
			got := get(t, exe, c.ID)
			if got.Configured != enabled || got.Conflict || strings.Contains(got.Config, "hidden") {
				t.Fatal(got)
			}
		}
		if got := read(t, c.Path); got != test.original {
			t.Errorf("restore mismatch: %q want %q", got, test.original)
		}
	}
}

func TestRefuseConflicts(t *testing.T) {
	_, exe := isolated(t)
	for _, test := range []struct{ id, original string }{
		{"codex", "[broken\nsecret='hidden'"},
		{"codex", "[mcp_servers.db_bridge]\ncommand='hidden'"},
		{"codex", get(t, exe, "codex").Config + "\nenabled = false\n"},
		{"codex", "mcp_servers=123"},
		{"cursor", "{\"mcpServers\":{\"db_bridge\":{\"command\":\"hidden\"}}}"},
		{"cursor", "{\"mcpServers\":{},\"mcpServers\":{}}"},
		{"cursor", "{\"mcpServers\":{\"db_bridge\":null,\"db_bridge\":{}}}"},
		{"cursor", "{\"mcpServers\":null}"},
		{"cursor", "[]"},
		{"cursor", "{}{}"},
		{"cursor", "{wrong:\"hidden\"}"},
	} {
		c := get(t, exe, test.id)
		write(t, c.Path, test.original)
		if got := get(t, exe, c.ID); !got.Conflict || got.Configured {
			t.Fatal(got)
		}
		for _, enabled := range []bool{true, false} {
			err := Set(exe, c.ID, enabled)
			if err == nil || strings.Contains(err.Error(), "hidden") || read(t, c.Path) != test.original {
				t.Fatal(test, err)
			}
		}
	}
}

func TestChangesAfterInstall(t *testing.T) {
	_, exe := isolated(t)
	c := get(t, exe, "codex")
	if err := Set(exe, c.ID, true); err != nil {
		t.Fatal(err)
	}
	other := "[mcp_servers.another]\ncommand = 'hello'\n"
	write(t, c.Path, read(t, c.Path)+other)
	if err := Set(exe, c.ID, false); err != nil || read(t, c.Path) != other {
		t.Fatal("edited another configuration", err)
	}

	c = get(t, exe, "cursor")
	if err := Set(exe, c.ID, true); err != nil {
		t.Fatal(err)
	}
	// A client may move our key to the middle of its own list on save.
	var fields map[string]map[string]json.RawMessage
	if err := json.Unmarshal([]byte(read(t, c.Path)), &fields); err != nil {
		t.Fatal(err)
	}
	before := `{"mcpServers":{"first":{"command":"hi"}`
	after := `,"last":{"command":"hi"}}}`
	write(t, c.Path, before+`, "db_bridge":`+string(fields["mcpServers"][service])+after)
	if err := Set(exe, c.ID, false); err != nil || read(t, c.Path) != before+after {
		t.Fatal("changed neighboring fields", err)
	}
}

func TestConcurrentEdit(t *testing.T) {
	_, exe := isolated(t)
	c := get(t, exe, "cursor")
	write(t, c.Path, "{}")
	if err := replaceConfig(c.Path, []byte("old"), []byte("new")); err == nil || read(t, c.Path) != "{}" {
		t.Fatal("lost concurrent update")
	}
	files, err := os.ReadDir(filepath.Dir(c.Path))
	if err != nil || len(files) != 1 {
		t.Fatal("leftover temp file", err)
	}
}

func TestSymlink(t *testing.T) {
	home, exe := isolated(t)
	c := get(t, exe, "codex")
	dest := filepath.Join(home, "elsewhere")
	write(t, filepath.Join(dest, "config.toml"), "x = 1")
	if err := os.Symlink(dest, filepath.Dir(c.Path)); err != nil {
		t.Skip(err)
	}
	if !errors.Is(Set(exe, c.ID, true), errAccess) || !get(t, exe, c.ID).Conflict {
		t.Fatal("followed directory symlink")
	}
	p := get(t, exe, "cursor").Path
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dest, "missing"), p); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(Set(exe, "cursor", true), errAccess) {
		t.Fatal("followed file symlink")
	}
}

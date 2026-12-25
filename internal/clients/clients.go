// Package clients manages only the db_bridge entry in local MCP client files.
// Unrelated file contents and parser errors never cross the desktop binding.
package clients

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"
)

type Client struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
	Conflict   bool   `json:"conflict"`
	Config     string `json:"config"`
	Path       string `json:"path"`
	Command    string `json:"command"`
}

const (
	service = "db_bridge"
	maxSize = 8 << 20
)

var (
	errConflict = errors.New("配置中已有不同的 db_bridge 服务，请检查原配置")
	errInvalid  = errors.New("配置文件格式不支持或已损坏，未作修改")
	errAccess   = errors.New("无法安全访问配置文件，请检查文件权限、大小和符号链接")
	errWrite    = errors.New("无法保存配置，请检查目录权限和磁盘空间")
	mu          sync.Mutex
)

func targets(executable string) ([]Client, error) {
	if !filepath.IsAbs(executable) || !utf8.ValidString(executable) || strings.ContainsAny(executable, "\r\n\x00") {
		return nil, errors.New("请从本机固定路径启动 DB Bridge")
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil, errAccess
	}
	codex := os.Getenv("CODEX_HOME")
	if codex == "" {
		codex = filepath.Join(home, ".codex")
	}

	cmd, _ := json.Marshal(executable)
	tomlConfig := "[mcp_servers.db_bridge]\ncommand = " + string(cmd) + "\nargs = [\"--mcp\"]"
	entry := map[string]any{"command": executable, "args": []string{"--mcp"}}
	data, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{service: entry}}, "", "  ")
	jsonConfig := string(data)

	all := []Client{
		{ID: "codex", Name: "Codex", Path: filepath.Join(codex, "config.toml"), Config: tomlConfig},
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		config, _ := os.UserConfigDir()
		all = append(all, Client{ID: "claude", Name: "Claude Desktop", Path: filepath.Join(config, "Claude", "claude_desktop_config.json"), Config: jsonConfig})
	}
	all = append(all,
		Client{ID: "cursor", Name: "Cursor", Path: filepath.Join(home, ".cursor", "mcp.json"), Config: jsonConfig},
		Client{ID: "qwen", Name: "Qwen Code", Path: filepath.Join(home, ".qwen", "settings.json"), Config: jsonConfig},
		Client{ID: "doubao", Name: "豆包工作", Config: jsonConfig},
		Client{ID: "deepseek", Name: "DeepSeek Harness", Config: harnessPatch(string(cmd))},
		Client{ID: "qwenwork", Name: "千问办公", Config: jsonConfig},
		Client{ID: "generic", Name: "其他 MCP 客户端", Config: jsonConfig},
	)
	for i := range all {
		all[i].Command = executable
	}
	return all, nil
}

// Harness patches are YAML sequences. Insert one standalone server row to
// preserve inherited servers. A JSON-quoted command is also a YAML scalar.
func harnessPatch(quotedCommand string) string {
	return `- insert:
    - id: mcp-server-db-bridge
      name: '@deepseek-ai/dsh-mcp-manager/server'
      config:
        serverName: db_bridge
        transport: stdio
        command: ` + quotedCommand + `
        args: ["--mcp"]
        toolCallTimeoutMs: 130000`
}

// List is read-only even on first launch. A bad file blocks only its own client.
func List(executable string) ([]Client, error) {
	all, err := targets(executable)
	if err != nil {
		return nil, err
	}
	for i := range all {
		c := &all[i]
		if c.Path == "" {
			continue
		}
		original, err := readConfig(c.Path)
		if err == nil {
			_, c.Configured, err = c.edit(original, true)
		}
		c.Conflict = err != nil
	}
	return all, nil
}

// Set accepts no caller-supplied configuration path or config content.
func Set(executable, id string, enabled bool) error {
	mu.Lock()
	defer mu.Unlock()
	all, err := targets(executable)
	if err != nil {
		return err
	}
	for _, c := range all {
		if c.ID != id || c.Path == "" {
			continue
		}
		original, err := readConfig(c.Path)
		if err != nil {
			return err
		}
		next, configured, err := c.edit(original, enabled)
		if err != nil || configured == enabled {
			return err
		}
		// Check the proposed result before even creating the temporary file.
		if _, present, e := c.edit(next, enabled); e != nil || present != enabled || len(next) > maxSize {
			return errInvalid
		}
		return replaceConfig(c.Path, original, next)
	}
	return errors.New("此客户端仅支持复制配置或尚未支持")
}

// Reject symbolic links in the path, including links to missing files.
func readConfig(path string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, errAccess
	}
	for p := path; ; p = filepath.Dir(p) {
		st, err := os.Lstat(p)
		if err == nil {
			if st.Mode()&os.ModeSymlink != 0 || (p == path && !st.Mode().IsRegular()) {
				return nil, errAccess
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, errAccess
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errAccess
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err != nil || len(b) > maxSize || !utf8.Valid(b) {
		return nil, errAccess
	}
	return b, nil
}

// Prepare and sync a private file in the same directory. Recheck for external
// edits before publishing. For a new file Link also refuses concurrent creates.
func replaceConfig(path string, original, next []byte) error {
	dir, name := filepath.Dir(path), filepath.Base(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errWrite
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return errWrite
	}
	defer root.Close()
	tmp := ".db-bridge-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errWrite
	}
	defer root.Remove(tmp)
	if _, err = f.Write(next); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errWrite
	}
	b, err := readConfig(path)
	if err != nil || (b == nil) != (original == nil) || !bytes.Equal(b, original) {
		return errors.New("配置文件已变化，请刷新后再试")
	}
	if original == nil {
		err = root.Link(tmp, name)
	} else {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errWrite
	}
	return nil
}

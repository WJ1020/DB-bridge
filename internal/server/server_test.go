package server

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"dbbridge/internal/model"
	"dbbridge/internal/store"
	"dbbridge/internal/vault"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Only test binaries can select a disposable data directory.
func TestChildServer(t *testing.T) {
	dir := os.Getenv("DBBRIDGE_CHILD_DIR")
	if dir == "" {
		t.Skip("stdio child only")
	}
	s, err := store.Open(dir, vault.System{})
	if err != nil {
		os.Exit(1)
	}
	err = New(s, "test").Run(context.Background(), &mcp.StdioTransport{})
	s.Close()
	if err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestStdio(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestChildServer$")
	cmd.Env = []string{"DBBRIDGE_CHILD_DIR=" + dir}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "DBBRIDGE_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Stderr = os.Stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "smoke", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 6 {
		t.Fatal("tool catalog", err)
	}
	call := func(tool string, args map[string]any, expectError bool) string {
		t.Helper()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil || res.IsError != expectError {
			t.Fatal("unexpected tool result", tool, err)
		}
		b, _ := json.Marshal(res)
		return string(b)
	}
	call("list_connections", map[string]any{}, false)
	call("execute_query", map[string]any{"connection": "none", "sql": "SELECT 1"}, true)

	engine := os.Getenv("DBBRIDGE_TEST_ENGINE")
	if engine == "" || os.Getenv("DBBRIDGE_TEST_VAULT") != "1" {
		return
	}
	port, _ := strconv.Atoi(os.Getenv("DBBRIDGE_TEST_PORT"))
	profile := model.Connection{Name: "localdemo", Engine: engine, Host: "127.0.0.1", Port: port, Database: os.Getenv("DBBRIDGE_TEST_DATABASE"), User: os.Getenv("DBBRIDGE_TEST_USER"), ReadOnly: true, Enabled: true, MaxRows: 10, Timeout: 5}
	keys := vault.System{}
	s, err := store.Open(dir, keys)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pw := os.Getenv("DBBRIDGE_TEST_PASSWORD")
	c, err := s.Save(profile, pw)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Delete(c.ID); err != nil {
			t.Error("test entry cleanup", c.ID, err)
		}
	}()
	b := call("list_connections", map[string]any{}, false)
	if !strings.Contains(b, "localdemo") || strings.Contains(b, c.Host) || strings.Contains(b, pw) || strings.Contains(b, c.User) {
		t.Fatal("alias metadata")
	}
	b = call("execute_query", map[string]any{"connection": c.Name, "sql": "SELECT 42 AS answer"}, false)
	if !strings.Contains(b, "42") || strings.Contains(b, pw) {
		t.Fatal("missing result or unsafe response")
	}
	call("execute_query", map[string]any{"connection": c.Name, "sql": "DELETE FROM t"}, true)
	call("list_tables", map[string]any{"connection": c.Name}, false)
	call("list_databases", map[string]any{"connection": c.Name}, false)
	call("describe_table", map[string]any{"connection": c.Name, "table": "sample"}, false)
	call("explain_query", map[string]any{"connection": c.Name, "sql": "SELECT 1"}, false)
	if log, err := s.Activity(); err != nil || len(log) != 6 {
		t.Fatal("incomplete activity", err)
	}
	if second := os.Getenv("DBBRIDGE_TEST_DATABASE2"); second != "" {
		c.AdditionalDatabases = []string{second}
		if _, err = s.Save(c, ""); err != nil {
			t.Fatal(err)
		}
		info := call("list_connections", map[string]any{}, false)
		if !strings.Contains(info, second) || !strings.Contains(info, `"allDatabases":false`) {
			t.Fatal("missing multi-database scope")
		}
		sql := "SELECT DATABASE()"
		if c.Engine == "postgres" {
			sql = "SELECT current_database()"
		}
		args := map[string]any{"connection": c.Name, "sql": sql}
		call("execute_query", args, true)
		args["database"] = "outside_scope"
		call("execute_query", args, true)
		args["database"] = second
		if !strings.Contains(call("execute_query", args, false), second) {
			t.Fatal("request reached the wrong database")
		}
		call("explain_query", args, false)
		meta := map[string]any{"connection": c.Name, "database": second}
		if !strings.Contains(call("list_tables", meta, false), "bridge_marker") {
			t.Fatal("missing marker table")
		}
		meta["table"] = "bridge_marker"
		if !strings.Contains(call("describe_table", meta, false), "marker_id") {
			t.Fatal("missing marker column")
		}
		c.Database, c.AdditionalDatabases = "", nil
		if _, err = s.Save(c, ""); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(call("list_connections", map[string]any{}, false), `"allDatabases":true`) ||
			!strings.Contains(call("list_databases", map[string]any{"connection": c.Name}, false), second) {
			t.Fatal("could not discover visible databases")
		}
		if !strings.Contains(call("execute_query", args, false), second) {
			t.Fatal("all-databases profile did not switch")
		}
	}
	c.Enabled = false
	if _, err = s.Save(c, ""); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(call("list_connections", map[string]any{}, false), c.Name) {
		t.Fatal("revoked profile listed")
	}
	call("execute_query", map[string]any{"connection": c.Name, "sql": "SELECT 1"}, true)
}

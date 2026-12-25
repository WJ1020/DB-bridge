package server

import (
	"context"
	"errors"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errProbe = errors.New("本地 MCP 检测失败，请检查程序位置和执行权限")

// Probe repeats a client's stdio handshake against the running app's own
// executable. No scripts, user-supplied arguments, tool calls or credentials.
func Probe(parent context.Context, executable, version string) (int, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "db-bridge-check", Version: version}, nil)
	transport := &mcp.CommandTransport{
		Command:           exec.CommandContext(ctx, executable, "--mcp"),
		TerminateDuration: 2 * time.Second,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return 0, errProbe
	}
	defer session.Close()
	list, err := session.ListTools(ctx, nil)
	if err != nil {
		return 0, errProbe
	}
	required := map[string]bool{
		"list_connections": true, "list_databases": true, "list_tables": true,
		"describe_table": true, "execute_query": true, "explain_query": true,
	}
	for _, tool := range list.Tools {
		delete(required, tool.Name)
	}
	if len(required) != 0 {
		return 0, errProbe
	}
	return len(list.Tools), nil
}

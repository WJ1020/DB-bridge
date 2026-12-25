package server

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dbbridge/internal/i18n"
	"dbbridge/internal/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fixtureRepo struct {
	c     model.Connection
	creds model.Credentials
}

func (r fixtureRepo) Language() i18n.Language           { return i18n.Parse("en", "en") }
func (r fixtureRepo) List() ([]model.Connection, error) { return []model.Connection{r.c}, nil }
func (r fixtureRepo) ResolveCredentials(string) (model.Connection, model.Credentials, error) {
	return r.c, r.creds, nil
}
func (r fixtureRepo) Record(string, string, bool, int, time.Time) error { return nil }

// Use the MCP wire format. A missing local key must stop the query without
// revealing the jump host, the file path or either credential to the client.
func TestMCPKeepsSSHPrivate(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	profile := model.Connection{
		Name: "reports", Host: "db.internal", Port: 5432, User: "db-reader", Engine: "postgres",
		Database: "sales", Enabled: true, ReadOnly: true, MaxRows: 12, Timeout: 2,
		SSH: &model.SSH{Host: "jump.internal", Port: 22, User: "ssh-user", Auth: "key",
			KeyPath: filepath.Join(t.TempDir(), "missing_key_fixture"), Fingerprint: "SHA256:" + strings.Repeat("A", 43)},
	}
	creds := model.Credentials{Password: "db-value-example", SSHSecret: "key-value-example"}
	ct, st := mcp.NewInMemoryTransports()
	s, err := New(fixtureRepo{profile, creds}, "test").Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "privacy", Version: "test"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	for _, tc := range []struct {
		op        string
		args      map[string]any
		expect    string
		wantError bool
	}{
		{"list_connections", map[string]any{}, "reports", false},
		{"execute_query", map[string]any{"connection": "reports", "sql": "SELECT 1"}, "Cannot read the SSH private key", true},
	} {
		out, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.op, Arguments: tc.args})
		if err != nil || out.IsError != tc.wantError {
			t.Fatal("unexpected MCP response", tc.op, err)
		}
		b, err := json.Marshal(out)
		if err != nil || !strings.Contains(string(b), tc.expect) {
			t.Fatal("missing expected MCP response", tc.op)
		}
		for _, secret := range []string{profile.Host, profile.User, profile.SSH.Host, profile.SSH.User, profile.SSH.Fingerprint, "missing_key_fixture", creds.Password, creds.SSHSecret} {
			if strings.Contains(string(b), secret) {
				t.Fatal("private connection details in MCP response", tc.op)
			}
		}
	}
}

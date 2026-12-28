package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dbbridge/internal/i18n"
	"dbbridge/internal/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestInstallationCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db-bridge")
	if err := installationCheck(path)(); err != errInstallation {
		t.Fatal("missing initial path", err)
	}
	write := func(file, contents string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "old")
	check := installationCheck(path)
	if err := check(); err != nil {
		t.Fatal(err)
	}
	// Copies of the same version may have matching timestamps and sizes.
	stamp := time.Unix(1700000000, 0)
	replacement := filepath.Join(dir, "replacement")
	write(replacement, "new")
	for _, file := range []string{path, replacement} {
		if err := os.Chtimes(file, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	check = installationCheck(path)
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	if check() != errReplaced {
		t.Fatal("missed replacement")
	}
	check = installationCheck(path)
	if err := check(); err != nil {
		t.Fatal("a fresh process should see the updated file", err)
	}
	write(path, "edited in place")
	if check() != errReplaced {
		t.Fatal("missed in-place update")
	}
	check = installationCheck(path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if check() != errReplaced {
		t.Fatal("missed removal")
	}
}

type guardedRepo struct {
	fixtureRepo
	lang  string
	reads atomic.Int32
}

func (r *guardedRepo) Language() i18n.Language { return i18n.Parse(r.lang, r.lang) }
func (r *guardedRepo) List() ([]model.Connection, error) {
	r.reads.Add(1)
	return nil, nil
}
func (r *guardedRepo) ResolveCredentials(string) (model.Connection, model.Credentials, error) {
	r.reads.Add(1)
	return model.Connection{}, model.Credentials{}, errInstallation
}

func TestReplacedProcessBlocksAllToolsBeforeReadingCredentials(t *testing.T) {
	for _, lang := range []string{"zh", "en"} {
		t.Run(lang, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			repo := &guardedRepo{lang: lang}
			file := filepath.Join(t.TempDir(), "private-install-path")
			if err := os.WriteFile(file, []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
			ct, st := mcp.NewInMemoryTransports()
			s, err := newServer(repo, "test", installationCheck(file)).Connect(ctx, st, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
			session, err := client.Connect(ctx, ct, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			if err := os.Rename(file, file+".old"); err != nil {
				t.Fatal(err)
			}
			for op, args := range map[string]map[string]string{
				"list_connections": {},
				"list_databases":   {"connection": "example"},
				"list_tables":      {"connection": "example"},
				"describe_table":   {"connection": "example", "table": "sample"},
				"execute_query":    {"connection": "example", "sql": "SELECT 1"},
				"explain_query":    {"connection": "example", "sql": "SELECT 1"},
			} {
				out, err := session.CallTool(ctx, &mcp.CallToolParams{Name: op, Arguments: args})
				if err != nil || !out.IsError {
					t.Fatal("expected stale process rejection", op, err)
				}
				b, err := json.Marshal(out)
				want := i18n.Translate(lang, errReplaced).Error()
				if err != nil || !strings.Contains(string(b), want) || strings.Contains(string(b), "private-install-path") {
					t.Fatal("incorrect recovery message", op)
				}
			}
			if repo.reads.Load() != 0 {
				t.Fatal("read a profile or credential after upgrade")
			}
		})
	}
}

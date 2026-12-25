package db

import (
	"context"
	"os"
	"slices"
	"strconv"
	"testing"

	"dbbridge/internal/model"
)

// The disposable clusters in scripts/test-{mysql,postgres}.sh put bridge_marker
// only in the second database. Its presence checks metadata routing independently
// of the SQL path. A third visible database tests allow-list filtering.
func TestIntegrationMultipleDatabases(t *testing.T) {
	second := os.Getenv("DBBRIDGE_TEST_DATABASE2")
	if second == "" {
		t.Skip("multi-database fixture not configured")
	}
	port, err := strconv.Atoi(os.Getenv("DBBRIDGE_TEST_PORT"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pw := os.Getenv("DBBRIDGE_TEST_PASSWORD")
	single := model.Connection{
		Name: "scope", Engine: os.Getenv("DBBRIDGE_TEST_ENGINE"), Host: "127.0.0.1", Port: port,
		Database: os.Getenv("DBBRIDGE_TEST_DATABASE"), User: os.Getenv("DBBRIDGE_TEST_USER"),
		Enabled: true, ReadOnly: true, Timeout: 5, MaxRows: 100,
	}
	first := single.Database
	current, other := "SELECT DATABASE()", "information_schema"
	if single.Engine == "postgres" {
		current, other = "SELECT current_database()", "bridge_fixture_other"
	}
	multi := single
	multi.AdditionalDatabases = []string{second}
	all := single
	all.Database = ""

	must := func(t *testing.T, c model.Connection, tool, target, query, schema string) Result {
		t.Helper()
		r, err := RunOn(ctx, c, pw, tool, target, query, schema, "bridge_marker")
		if err != nil {
			t.Fatalf("%s(%q, %q): %v", tool, target, schema, err)
		}
		return r
	}
	reject := func(t *testing.T, c model.Connection, tool, target, query, schema string) {
		t.Helper()
		if _, err := RunOn(ctx, c, pw, tool, target, query, schema, "bridge_marker"); err == nil {
			t.Errorf("unexpected success for %s(%q, %q)", tool, target, schema)
		}
	}
	checkTarget := func(t *testing.T, c model.Connection, target, expected string) {
		t.Helper()
		r := must(t, c, "execute_query", target, current, "")
		if len(r.Rows) != 1 || len(r.Rows[0]) != 1 || r.Rows[0][0] != expected {
			t.Fatalf("wrong database, want %q", expected)
		}
	}
	checkList := func(t *testing.T, c model.Connection, expected ...string) {
		t.Helper()
		r := must(t, c, "list_databases", "", "", "")
		var names []string
		for _, row := range r.Rows {
			name, ok := row[0].(string)
			if !ok {
				t.Fatal("expected database names")
			}
			names = append(names, name)
		}
		for _, name := range expected {
			if !slices.Contains(names, name) {
				t.Errorf("missing database %q", name)
			}
		}
		if c.Database != "" && len(names) != len(expected) {
			t.Error("database list exceeds the configured scope")
		}
	}

	t.Run("single", func(t *testing.T) {
		limited := single
		limited.MaxRows = 1 // Filter first, even if the selected name sorts last.
		checkList(t, limited, first)
		checkTarget(t, single, "", first)
		reject(t, single, "execute_query", second, current, "")
		if single.Engine == "mysql" {
			reject(t, single, "list_tables", "", "", second)
			reject(t, single, "describe_table", first, "", second)
			query := "SELECT marker_id FROM `bridge_fixture_extra`.`bridge_marker`"
			reject(t, single, "execute_query", first, query, "")
			reject(t, single, "explain_query", first, query, "")
			must(t, multi, "execute_query", first, query, "")
			must(t, all, "execute_query", first, query, "")
		}
	})
	t.Run("probe", func(t *testing.T) {
		invalid := multi
		invalid.AdditionalDatabases = []string{"dbbridge_missing_database"}
		if err := Test(ctx, invalid, pw); err == nil {
			t.Fatal("connection test skipped an unavailable secondary database")
		}
		missing := single
		missing.Database = "dbbridge_missing_database"
		missing.AdditionalDatabases = []string{second}
		checkList(t, missing, second)
		if err := Test(ctx, all, pw+"-incorrect"); err == nil {
			t.Fatal("unrestricted profile skipped authentication")
		}
	})
	for _, tc := range []struct {
		name    string
		profile model.Connection
	}{{"multiple", multi}, {"all", all}} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.profile
			c.Enabled = false
			if err := Test(ctx, c, pw); err != nil {
				t.Fatalf("connection test before granting AI access: %v", err)
			}
			reject(t, c, "execute_query", second, current, "")
			c.Enabled = true
			if tc.name == "multiple" {
				checkList(t, c, first, second)
				reject(t, c, "execute_query", other, current, "")
				reject(t, c, "list_tables", other, "", "")
			} else {
				checkList(t, c, first, second, other)
			}
			for _, tool := range []string{"execute_query", "explain_query", "list_tables", "describe_table"} {
				reject(t, c, tool, "", current, "")
			}
			checkTarget(t, c, second, second)
			checkTarget(t, c, first, first)
			if r := must(t, c, "explain_query", second, "SELECT * FROM bridge_marker", ""); len(r.Rows) == 0 {
				t.Error("missing plan in the second database")
			}
			if r := must(t, c, "list_tables", second, "", ""); len(r.Rows) != 1 || r.Rows[0][0] != "bridge_marker" {
				t.Error("metadata resolved against the wrong database")
			}
			if r := must(t, c, "describe_table", second, "", ""); len(r.Rows) != 1 || r.Rows[0][0] != "marker_id" {
				t.Error("wrong table definition")
			}
			if c.Engine == "mysql" {
				if r := must(t, c, "describe_table", "", "", second); len(r.Rows) != 1 || r.Rows[0][0] != "marker_id" {
					t.Error("MySQL schema-only routing failed")
				}
				reject(t, c, "list_tables", first, "", second)
			}
			reject(t, c, "execute_query", second, "DELETE FROM bridge_marker WHERE 1=0", "")
		})
	}
}

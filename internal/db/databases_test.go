package db

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"dbbridge/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestTargetChoice(t *testing.T) {
	for _, engine := range []string{"mysql", "postgres"} {
		c := model.Connection{Engine: engine, Database: "sales", User: "reader"}
		got, err := targets(c, "execute_query", "", "")
		if err != nil || !slices.Equal(got, []string{"sales"}) {
			t.Fatal("single", engine, got, err)
		}
		c.AdditionalDatabases = []string{"events"}
		for _, op := range []string{"execute_query", "explain_query", "list_tables", "describe_table"} {
			for _, name := range []string{"other", " events", "EVENTS", "events\x00"} {
				if _, err := targets(c, op, name, ""); err != errScope {
					t.Fatal("scope", op, name, err)
				}
			}
			got, err := targets(c, op, "events", "")
			if err != nil || !slices.Equal(got, []string{"events"}) {
				t.Fatal(op, got, err)
			}
			if _, err := targets(c, op, "", ""); err != errChoose {
				t.Fatal("ambiguous database", op, err)
			}
			if _, err := targets(model.Connection{Engine: engine}, op, "", ""); err != errChoose {
				t.Fatal("all requires a target", op, err)
			}
		}
		if _, err := targets(c, "list_databases", "other", ""); err != errScope {
			t.Fatal("invalid catalog target", err)
		}
		if _, err := targets(c, "list_tables", "events", "public"); (err == nil) != (engine == "postgres") {
			t.Fatal(engine, err)
		}
		all := model.Connection{Engine: engine, User: "reader"}
		got, err = targets(all, "list_databases", "", "")
		want := []string{""}
		if engine == "postgres" {
			want = []string{"postgres", "reader", "template1"}
		}
		if err != nil || !slices.Equal(got, want) {
			t.Fatal("discovery", got, err)
		}
		if _, err = targets(all, "execute_query", "db,with,commas", ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDiscoveryStartupFailures(t *testing.T) {
	for _, e := range []error{errors.New("offline"), &pgconn.PgError{Code: "28P01"}, &pgconn.PgError{Code: "28000"}} {
		if discoveryUnavailable(e) {
			t.Fatal("credentials or network error retried")
		}
	}
	for _, code := range []string{"3D000", "42501"} {
		if !discoveryUnavailable(&pgconn.PgError{Code: code}) {
			t.Fatal(code)
		}
	}
}

func TestBoundDatabaseFilter(t *testing.T) {
	for _, engine := range []string{"mysql", "postgres"} {
		c := model.Connection{Engine: engine, Database: "a'b", AdditionalDatabases: []string{"a,b", "%"}}
		st := catalogStatement(c)
		if len(st.args) != 3 || !strings.Contains(st.text, " IN (") {
			t.Fatal("missing filter")
		}
		for i, name := range c.Databases() {
			if st.args[i] != name || strings.Contains(st.text, name) {
				t.Fatal("unbound name", i)
			}
		}
	}
}

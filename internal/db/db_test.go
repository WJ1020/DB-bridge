package db

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"dbbridge/internal/model"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPolicy(t *testing.T) {
	for _, q := range []string{
		"SELECT * FROM orders;", "  select count(*), avg(price) from 订单",
		"WITH recent AS (SELECT 1) SELECT * FROM recent", "SELECT 'a; b', 'it''s correct', 'DROP TABLE', \"update\"",
		"SELECT replace(name, 'a', 'b') FROM people", "SELECT 1+2, NOW()",
	} {
		text, write, err := validateSQL(q, true)
		if err != nil || write || strings.HasSuffix(text, ";") {
			t.Errorf("拒绝正常查询 %s: %v", q, err)
		}
	}
	for _, q := range []string{"INSERT INTO t(v) VALUES(1)", "INSERT INTO \"t\" (v) VALUES(1)", "DELETE FROM t WHERE id=3", "UPDATE t SET v=1 WHERE id=3"} {
		if _, _, err := validateSQL(q, true); err == nil {
			t.Errorf("只读模式允许 %s", q)
		}
		if _, write, err := validateSQL(q, false); err != nil || !write {
			t.Errorf("写模式拒绝 %s", q)
		}
	}
	for _, q := range []string{
		"", "DROP TABLE t", "TRUNCATE t", "SELECT 1; SELECT 2", "SELECT 1;;", "SELECT 1 -- hi", "SELECT 1 /*! into outfile 'x' */",
		"WITH x AS (DELETE FROM t RETURNING *) SELECT * FROM x", "WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x",
		"SELECT * FROM t FOR UPDATE", "SELECT * FROM t INTO OUTFILE 'bad'", "SELECT @x:=1", "SELECT $$a$$", "SELECT 'a\\b'",
		"SELECT pg_sleep(1)", "SELECT pg_catalog.pg_read_file('a')", "SELECT \"pg_sleep\"(1)", "SELECT SLEEP (1)", "SELECT LOAD_FILE('abc')",
		"INSERT INTO \"t\"(v) VALUES(\"pg_sleep\"(1))", "SELECT query_to_xml('text', true, true, '')",
		"SELECT set_config('a','b',false)", "SELECT dblink_exec('','')", "SELECT 'unfinished", "SELECT 1\x00", "SELECT 1 # comment",
		"SELECT * FROM t ORDER BY 1 LOCK IN SHARE MODE", "SELECT 1 UNION SELECT 2 INTO x", "SELECT 1" + strings.Repeat(" ", maxSQL),
	} {
		if _, _, err := validateSQL(q, false); err == nil {
			t.Errorf("策略放行危险语句 %.90s", q)
		}
	}
}

func TestPreparation(t *testing.T) {
	for _, engine := range []string{"mysql", "postgres"} {
		c := model.Connection{Engine: engine, Database: "mysql_db"}
		name := "a'; DROP TABLE t;--"
		st, err := prepare(c, "describe_table", "", "", name)
		if err != nil || strings.Contains(st.text, name) || len(st.args) != 2 || st.args[1] != name {
			t.Fatalf("unsafe metadata %v", st)
		}
		if engine == "postgres" && st.args[0] != "public" || engine == "mysql" && st.args[0] != c.Database {
			t.Fatal("wrong default schema")
		}
		if _, err = prepare(c, "explain_query", "UPDATE t SET n=2", "", ""); err == nil {
			t.Fatal("EXPLAIN allowed UPDATE")
		}
		if _, err = prepare(c, "describe_table", "", "", ""); err == nil {
			t.Fatal("missing table")
		}
		if _, err = prepare(c, "unknown", "", "", ""); err == nil {
			t.Fatal("invalid tool")
		}
	}
}

func TestSafeErrors(t *testing.T) {
	for _, err := range []error{errors.New("secret"), &mysql.MySQLError{Number: 1045, Message: "secret"}, &pgconn.PgError{Code: "42601", Message: "secret"}} {
		if strings.Contains(safeError(context.Background(), err).Error(), "secret") {
			t.Fatal("raw error exposed")
		}
	}
	if _, err := Run(context.Background(), model.Connection{}, "secret", "execute_query", "SELECT 1", "", ""); err == nil {
		t.Fatal("disabled connection")
	}
}

// Opt in only with a disposable local database. Credentials are for the test
// fixture alone. The shipping application uses the system credential provider.
func TestIntegration(t *testing.T) {
	engine := os.Getenv("DBBRIDGE_TEST_ENGINE")
	if engine == "" {
		t.Skip("temporary local database not configured")
	}
	port, _ := strconv.Atoi(os.Getenv("DBBRIDGE_TEST_PORT"))
	c := model.Connection{Name: "temp", Engine: engine, Host: "127.0.0.1", Port: port, User: os.Getenv("DBBRIDGE_TEST_USER"), Database: os.Getenv("DBBRIDGE_TEST_DATABASE"), ReadOnly: true, MaxRows: 2, Timeout: 5}
	pw := os.Getenv("DBBRIDGE_TEST_PASSWORD")
	ctx := context.Background()
	if err := Test(ctx, c, pw); err != nil {
		t.Fatalf("test connection: %v", err)
	}
	c.Enabled = true
	must := func(tool, query string) Result {
		t.Helper()
		r, err := Run(ctx, c, pw, tool, query, "", "")
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		return r
	}
	if len(must("list_databases", "").Rows) == 0 {
		t.Fatal("empty database list")
	}
	must("list_tables", "")
	r := must("execute_query", "SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3")
	if len(r.Rows) != 2 || !r.Truncated {
		t.Fatalf("bad truncation %v", r)
	}
	if len(must("explain_query", "SELECT 1").Rows) == 0 {
		t.Fatal("empty EXPLAIN")
	}
	r = must("execute_query", "SELECT '你好' AS greeting, NULL AS empty_value")
	if len(r.Rows) != 1 || r.Rows[0][0] != "你好" || r.Rows[0][1] != nil {
		t.Fatalf("bad data: %v", r)
	}
	if _, err := Run(ctx, c, pw, "execute_query", "DELETE FROM t", "", ""); err == nil {
		t.Fatal("read only allowed write")
	}
	if engine == "postgres" {
		r = must("execute_query", "SELECT current_setting('transaction_read_only')")
		if r.Rows[0][0] != "on" {
			t.Fatal("missing read-only transaction")
		}
		r = must("execute_query", "SELECT repeat('x', 1200000)")
		if len(r.Rows) != 0 || !r.Truncated {
			t.Fatal("missing byte cap")
		}
	}
	if os.Getenv("DBBRIDGE_TEST_WRITES") != "1" {
		return
	}
	// Opt-in fixture with an isolated, random table on the disposable instance.
	testDB, err := open(c, pw, 5*time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer testDB.Close()
	table := "dbbridge_" + strings.ToLower(rand.Text())
	if _, err := testDB.ExecContext(ctx, "CREATE TABLE "+table+" (id INT PRIMARY KEY, label VARCHAR(30))"); err != nil {
		t.Fatal(safeError(ctx, err))
	}
	defer func() {
		if _, err := testDB.ExecContext(ctx, "DROP TABLE "+table); err != nil {
			t.Error(safeError(ctx, err))
		}
	}()
	meta, err := Run(ctx, c, pw, "describe_table", "", "", table)
	if err != nil || len(meta.Rows) != 2 || meta.Rows[0][0] != "id" || meta.Rows[1][0] != "label" {
		t.Fatalf("unexpected metadata: %v %v", meta, err)
	}
	c.ReadOnly = false
	for _, q := range []string{
		"INSERT INTO " + table + " (id,label) VALUES (1,'first')",
		"UPDATE " + table + " SET label='second' WHERE id=1",
		"DELETE FROM " + table + " WHERE label='second'",
	} {
		if r := must("execute_query", q); r.Affected != 1 {
			t.Fatalf("affected rows: %v", r)
		}
	}
	if r := must("execute_query", "SELECT * FROM "+table); len(r.Rows) != 0 {
		t.Fatal("write transaction not committed")
	}
	if err := Test(ctx, c, pw+"-incorrect"); err == nil || strings.Contains(err.Error(), pw) {
		t.Fatal("credential check failed")
	}
	if os.Getenv("DBBRIDGE_TEST_NO_TLS") == "1" {
		c.TLS = true
		if err := Test(ctx, c, pw); err == nil {
			t.Fatal("TLS was silently downgraded")
		}
	}
}

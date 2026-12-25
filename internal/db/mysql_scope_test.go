package db

import (
	"strings"
	"testing"
)

func TestMySQLScopeAllowsLocalSQL(t *testing.T) {
	allowed := []string{"app", "reports", "报表", "odd`name"}
	for _, q := range []string{
		"SELECT 1",
		"SELECT 1., 0.34, .5, -.1e-8, 1.0e2, 1. FROM app.items",
		"SELECT u.id, o.*, round(o.price * 0.5, 2) FROM users AS u JOIN orders o ON u.id = o.uid",
		"SELECT app.users.id, reports.logs.* FROM app.users, reports.logs",
		"SELECT s.id, SUM(s.cost) FROM app.sales s GROUP BY s.id, s.date ORDER BY s.id, s.date",
		"SELECT EXTRACT(YEAR FROM o.updated), TRIM(LEADING 'x' FROM o.name) FROM app.orders o",
		"SELECT 'FROM secret.logs', 'I''m reading secret.logs', \"JOIN secret.logs\", '`secret`.logs()'",
		"SELECT t.`from`, t.where, `fake FROM secret.logs` FROM `app` . `records` AS t",
		"SELECT reports.total(1.5), u.id FROM \"app\".\"users\" u",
		"SELECT * FROM `odd``name`.`orders` JOIN `报表`.记录 ON 1",
		"WITH x AS (SELECT * FROM app.x), y AS (SELECT * FROM reports.y) SELECT x.c,y.c FROM x JOIN y USING(id)",
		"SELECT a.*, b.id FROM (app.users AS a, reports.accounts AS b) WHERE a.id=b.id",
		"SELECT t.id, (SELECT MAX(o.price) FROM reports.orders o WHERE o.uid=t.id) FROM app.users t",
		"SELECT * FROM app.users u WHERE (u.id,u.name) IN ((1,'bob'),(2,'alice'))",
		"UPDATE LOW_PRIORITY IGNORE app.t AS a JOIN reports.v AS b ON b.id=a.id SET a.x=b.x, a.y=b.y",
		"INSERT INTO app.t (val) SELECT s.val FROM reports.s s",
		"INSERT IGNORE app.t VALUES (1), (2)",
		"DELETE a FROM app.users AS a JOIN reports.old o ON o.id=a.id",
		"DELETE FROM app.history WHERE id IN (SELECT id FROM reports.old)",
	} {
		clean, _, err := validateSQL(q, false)
		if err != nil {
			t.Errorf("test query did not pass outer policy: %q %v", q, err)
			continue
		}
		if err = checkMySQLScope(clean, allowed); err != nil {
			t.Errorf("rejected %q: %v", q, err)
		}
	}
}

func TestMySQLScopeRejectsExternalNames(t *testing.T) {
	allowed := []string{"app", "reports"}
	for _, q := range []string{
		"SELECT * FROM hidden.users",
		"SELECT * FROM App.users",
		"SELECT * FROM information_schema.tables",
		"SELECT 1. FROM hidden.items",
		"SELECT .5 FROM hidden.items",
		"SELECT * FROM hidden.123items",
		"SELECT * FROM `hidden` \n . \t `t`",
		"SELECT * FROM \"hidden\".\"users\"",
		"SELECT * FROM `app``hidden`.logs",
		"SELECT * FROM 数据库.表",
		"SELECT * FROM app.users hidden JOIN hidden.logs AS x ON x.user_id=hidden.id",
		"SELECT * FROM app.orders o LEFT OUTER JOIN hidden.items i ON i.id=o.id",
		"SELECT * FROM app.orders o STRAIGHT_JOIN hidden.items i ON o.id=i.id",
		"SELECT * FROM app.users, hidden.orders",
		"SELECT * FROM app.users t JOIN reports.users u USING(id), hidden.logs",
		"SELECT * FROM app.users t JOIN reports.users u ON t.id=u.id AND t.n IN (1,2), hidden.logs",
		"SELECT * FROM app.users t JOIN reports.users u ON t.id=VALUES(u.id), hidden.logs",
		"SELECT * FROM app.users window, hidden.logs",
		"SELECT * FROM app.users t JOIN reports.users u ON t.where=u.where, hidden.logs",
		"SELECT * FROM (app.users t JOIN (reports.xyz z, hidden.logs a) ON 1)",
		"SELECT * FROM ((hidden.users t))",
		"SELECT * FROM (SELECT * FROM app.users) u, (SELECT * FROM hidden.items) i",
		"SELECT * FROM app.users WHERE EXISTS(SELECT 1 FROM hidden.events e WHERE e.user_id=users.id)",
		"SELECT * FROM app.users UNION ALL SELECT * FROM hidden.users",
		"SELECT * FROM app.users UNION TABLE hidden.users",
		"WITH x AS (SELECT * FROM app.users), y AS (SELECT * FROM hidden.t) SELECT * FROM y",
		"SELECT hidden.table_name.col FROM app.users",
		"SELECT `hidden` . `t` . * FROM app.users",
		"SELECT `hidden` . total ( 1 )",
		"SELECT IFNULL(hidden.123fn(1), 0)",
		"SELECT COUNT(*) FROM app.t GROUP BY hidden.r.id",
		"UPDATE LOW_PRIORITY IGNORE hidden.t SET v=3",
		"UPDATE app.t a, hidden.t b SET b.x=a.x",
		"UPDATE app.t a JOIN hidden.t b ON b.id=a.id SET a.x=b.x",
		"UPDATE app.t SET x=hidden.myfunc(v)",
		"INSERT INTO hidden.t(v) VALUES (1)",
		"INSERT LOW_PRIORITY IGNORE hidden.t SELECT * FROM app.t",
		"INSERT INTO app.t (v) SELECT v FROM hidden.t",
		"DELETE FROM hidden.t WHERE id=1",
		"DELETE FROM app.t USING app.t INNER JOIN hidden.t ON 1",
		"DELETE FROM app.t USING hidden.t",
		"DELETE t FROM hidden.t t JOIN app.users u ON t.id=u.id",
	} {
		clean, _, err := validateSQL(q, false)
		if err != nil {
			t.Errorf("test query did not pass outer policy: %q %v", q, err)
			continue
		}
		if err := checkMySQLScope(clean, allowed); err != errPolicy {
			t.Errorf("allowed %q: %v", q, err)
		}
		if err := checkMySQLScope(clean, nil); err != nil {
			t.Errorf("account-wide blocked %q", q)
		}
	}
}

func TestMySQLScopeMalformedAndDeep(t *testing.T) {
	for _, q := range []string{"SELECT (1", "SELECT 2)", "SELECT * FROM `hidden", "SELECT * FROM hidden..users", "SELECT * FROM .hidden.users"} {
		if err := checkMySQLScope(q, []string{"app"}); err != errPolicy {
			t.Errorf("malformed %q returned %v", q, err)
		}
	}
	q := "SELECT * FROM " + strings.Repeat("(", 10000) + "hidden.users" + strings.Repeat(")", 10000)
	if err := checkMySQLScope(q, []string{"app"}); err != errPolicy {
		t.Fatal("deep nesting not checked")
	}
}

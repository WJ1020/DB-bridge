package db

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"dbbridge/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	errChoose    = errors.New("请先调用 list_databases，再用 database 指定一个数据库")
	errScope     = errors.New("数据库名无效或不在此连接的范围内")
	errDiscovery = errors.New("无法进入 PostgreSQL 默认库，请指定一个有权连接的数据库")
)

// Resolve each call independently. A client cannot switch a later call's
// database with session state. Only single-database profiles have a default.
func targets(c model.Connection, tool, database, schema string) ([]string, error) {
	allowed := c.Databases()
	if c.Engine == "mysql" && schema != "" && (tool == "list_tables" || tool == "describe_table") {
		if database != "" && database != schema {
			return nil, errors.New("MySQL 的 schema 必须与 database 一致")
		}
		database = schema
	}
	if database != "" {
		if !model.ValidDatabase(database) || (len(allowed) != 0 && !slices.Contains(allowed, database)) {
			return nil, errScope
		}
		return []string{database}, nil
	}
	if tool != "list_databases" {
		if len(allowed) == 1 {
			return allowed, nil
		}
		return nil, errChoose
	}
	if c.Engine == "mysql" {
		return []string{""}, nil // MySQL allows a connection without a default database.
	}
	if len(allowed) > 0 {
		return allowed, nil
	}
	// A PostgreSQL catalog query must run in an actual database. No ordinary
	// query can fall back to these discovery targets.
	choices := []string{"postgres"}
	for _, name := range []string{c.User, "template1"} {
		if !slices.Contains(choices, name) {
			choices = append(choices, name)
		}
	}
	return choices, nil
}

// Apply the filter in the database before maxRows or the payload limit.
// Database names are bound values, never concatenated identifiers or patterns.
func catalogStatement(c model.Connection) statement {
	pg := c.Engine == "postgres"
	query := "SELECT schema_name FROM information_schema.schemata"
	field := "CAST(schema_name AS BINARY)"
	if pg {
		query = "SELECT datname FROM pg_catalog.pg_database WHERE datallowconn AND NOT datistemplate AND pg_catalog.has_database_privilege(oid, 'CONNECT')"
		field = "datname"
	}
	names := c.Databases()
	args := make([]any, len(names))
	if len(names) != 0 {
		placeholders := make([]string, len(names))
		for i, name := range names {
			args[i] = name
			placeholders[i] = "?"
			if pg {
				placeholders[i] = "$" + strconv.Itoa(i+1)
			}
		}
		if pg {
			query += " AND "
		} else {
			query += " WHERE "
		}
		query += field + " IN (" + strings.Join(placeholders, ",") + ")"
	}
	return statement{text: query + " ORDER BY 1", args: args}
}

// A test checks every explicit target, or catalog discovery when unrestricted.
// The entire check shares a deadline even for a long list of databases.
func Test(ctx context.Context, c model.Connection, password string) error {
	return TestWithCredentials(ctx, c, model.Credentials{Password: password})
}

func TestWithCredentials(ctx context.Context, c model.Connection, creds model.Credentials) error {
	c.Enabled, c.ReadOnly = true, true
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := c.Validate(); err != nil {
		return err
	}
	if c.Database == "" {
		_, err := RunWithCredentials(ctx, c, creds, "list_databases", "", "", "", "")
		return err
	}
	_, err := runTargets(ctx, c, creds, c.Databases(), statement{text: "SELECT 1"}, false)
	return err
}

// Only a missing database or denied CONNECT during PostgreSQL startup permits
// retrying discovery. Never retry a query, auth failure, TLS error or write.
func discoveryUnavailable(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && (pg.Code == "3D000" || pg.Code == "42501")
}

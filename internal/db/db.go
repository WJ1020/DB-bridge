// Package db executes isolated, bounded database requests. No driver error,
// connection string or credential may be returned to an MCP client or the UI.
package db

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"dbbridge/internal/model"
	"dbbridge/internal/tunnel"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

const maxResultBytes = 1 << 20

type Result struct {
	Columns   []string `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated"`
	Affected  int64    `json:"affected"`
}

func Run(ctx context.Context, c model.Connection, password, tool, query, schema, table string) (Result, error) {
	return RunOn(ctx, c, password, tool, "", query, schema, table)
}

// RunOn keeps the saved profile separate from each request's chosen database.
func RunOn(ctx context.Context, c model.Connection, password, tool, database, query, schema, table string) (Result, error) {
	return RunWithCredentials(ctx, c, model.Credentials{Password: password}, tool, database, query, schema, table)
}

// RunWithCredentials opens SSH only after checking authorization, target and SQL.
func RunWithCredentials(ctx context.Context, c model.Connection, creds model.Credentials, tool, database, query, schema, table string) (Result, error) {
	if !c.Enabled {
		return Result{}, errors.New("此连接未开放给 AI")
	}
	if err := c.Validate(); err != nil {
		return Result{}, err
	}
	names, err := targets(c, tool, database, schema)
	if err != nil {
		return Result{}, err
	}
	if c.Engine == "mysql" && schema == "" {
		schema = names[0]
	}
	s, err := prepare(c, tool, query, schema, table)
	if err != nil {
		return Result{}, err
	}
	discover := tool == "list_databases" && c.Engine == "postgres" && database == ""
	return runTargets(ctx, c, creds, names, s, discover)
}

// A request and its deadline span all PostgreSQL discovery attempts or the
// desktop connection test. Each database gets a separate driver connection
// over the same authenticated SSH session, never reused by another request.
func runTargets(ctx context.Context, c model.Connection, creds model.Credentials, names []string, s statement, discover bool) (Result, error) {
	if len(names) == 0 || (s.write && len(names) != 1) {
		return Result{}, errScope
	}
	if creds.Password == "" || strings.ContainsRune(creds.Password, 0) {
		return Result{}, errBadConfig
	}
	timeout := time.Duration(c.Timeout) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var link *tunnel.Tunnel
	var err error
	if c.SSH != nil {
		link, err = tunnel.Open(ctx, *c.SSH, creds.SSHSecret, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
		if err != nil {
			return Result{}, err
		}
		defer link.Close()
	}
	var result Result
	for _, name := range names {
		target := c
		target.Database, target.AdditionalDatabases = name, nil
		result, err = runStatement(ctx, cancel, target, creds.Password, link, s, timeout, discover)
		if discover && err == errDiscovery {
			continue
		}
		if err != nil || discover {
			break
		}
	}
	if err == errDiscovery && len(c.Databases()) > 0 {
		return Result{}, errors.New("目标数据库不存在或不可访问")
	}
	return result, err
}

func runStatement(ctx context.Context, cancel context.CancelFunc, c model.Connection, password string, link *tunnel.Tunnel, s statement, timeout time.Duration, discover bool) (Result, error) {
	conn, err := open(c, password, timeout, link)
	if err != nil {
		return Result{}, err
	}
	defer conn.Close()

	// Even on a write-enabled profile, reads and EXPLAIN use READ ONLY and
	// are rolled back. A refused read-only transaction must never fall back.
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{ReadOnly: !s.write})
	if err != nil {
		if discover && ctx.Err() == nil && discoveryUnavailable(err) {
			return Result{}, errDiscovery
		}
		return Result{}, safeError(ctx, err)
	}
	defer tx.Rollback()

	// Use the driver's prepare protocol, which also rejects multiple SQL statements.
	st, err := tx.PrepareContext(ctx, s.text)
	if err != nil {
		return Result{}, safeError(ctx, err)
	}
	defer st.Close()
	if s.write {
		out, err := st.ExecContext(ctx, s.args...)
		if err != nil {
			return Result{}, safeError(ctx, err)
		}
		n, err := out.RowsAffected()
		if err != nil {
			return Result{}, safeError(ctx, err)
		}
		if err := tx.Commit(); err != nil {
			return Result{}, errors.New("提交未确认，请核对数据后再操作，勿自动重试")
		}
		return Result{Columns: []string{}, Rows: [][]any{}, Affected: n}, nil
	}
	rows, err := st.QueryContext(ctx, s.args...)
	if err != nil {
		return Result{}, safeError(ctx, err)
	}
	defer rows.Close()
	result, err := collect(rows, c.MaxRows)
	if err != nil {
		return Result{}, safeError(ctx, err)
	}
	if result.Truncated {
		// Stop the dedicated query before Close, which would otherwise drain
		// the entire server response for a connection we won't reuse.
		cancel()
	}
	return result, nil
}

var errBadConfig = errors.New("连接信息无效，请检查主机、端口、数据库、账号和密码")

func open(c model.Connection, password string, timeout time.Duration, link *tunnel.Tunnel) (*sql.DB, error) {
	if (c.SSH != nil) != (link != nil) {
		return nil, errBadConfig
	}
	var secure *tls.Config
	if c.TLS {
		secure = &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}
	}
	switch c.Engine {
	case "mysql":
		cfg := mysql.NewConfig()
		cfg.Net = "tcp"
		cfg.Addr = net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
		if link != nil {
			cfg.DialFunc = link.DialContext
		}
		cfg.User, cfg.Passwd, cfg.DBName = c.User, password, c.Database
		cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = timeout, timeout, timeout
		cfg.TLS = secure
		cfg.Logger = &mysql.NopLogger{}
		cfg.MultiStatements = false
		cfg.AllowAllFiles = false
		if err := cfg.Apply(mysql.Charset("utf8mb4", "")); err != nil {
			return nil, errBadConfig
		}
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			return nil, errBadConfig
		}
		return sql.OpenDB(connector), nil
	case "postgres":
		// pgx requires a parsed base config. Parse only constant values,
		// disable service file lookup, passfile fallback and TLS downgrade,
		// and replace environment-derived parameters before dialing.
		if os.Getenv("PGSERVICE") != "" {
			return nil, errors.New("为防止连接被重定向，请移除进程环境中的 PGSERVICE")
		}
		cfg, err := pgx.ParseConfig("host=localhost port=5432 user=unused password=unused dbname=unused sslmode=disable sslcertmode=disable sslnegotiation=postgres target_session_attrs=any connect_timeout=0")
		if err != nil {
			return nil, errBadConfig
		}
		cfg.Host, cfg.Port, cfg.User, cfg.Database, cfg.Password = c.Host, uint16(c.Port), c.User, c.Database, password
		if link != nil {
			// Leave internal DNS to the jump host and validate the database
			// certificate against its original name, not the SSH endpoint.
			cfg.LookupFunc = func(_ context.Context, host string) ([]string, error) {
				return []string{host}, nil
			}
			cfg.DialFunc = link.DialContext
		}
		cfg.TLSConfig, cfg.Fallbacks, cfg.ConnectTimeout = secure, nil, timeout
		cfg.MaxProtocolMessageBodyLen = 16 << 20
		cfg.RuntimeParams = map[string]string{
			"application_name":            "DB Bridge",
			"statement_timeout":           strconv.FormatInt(timeout.Milliseconds(), 10),
			"client_encoding":             "UTF8",
			"standard_conforming_strings": "on",
		}
		return stdlib.OpenDB(*cfg), nil
	default:
		return nil, errors.New("仅支持 MySQL 和 PostgreSQL")
	}
}

func collect(rows *sql.Rows, maxRows int) (Result, error) {
	columns, err := rows.Columns()
	if err != nil {
		return Result{}, err
	}
	result := Result{Columns: columns, Rows: [][]any{}}
	header, err := json.Marshal(columns)
	if err != nil || len(header) > maxResultBytes {
		return Result{}, errors.New("oversized header")
	}
	remaining := maxResultBytes - len(header)
	for rows.Next() {
		if len(result.Rows) >= maxRows {
			result.Truncated = true
			break
		}
		row := make([]any, len(columns))
		args := make([]any, len(columns))
		for i := range row {
			args[i] = &row[i]
		}
		if err := rows.Scan(args...); err != nil {
			return Result{}, err
		}
		for i, v := range row {
			switch value := v.(type) {
			case []byte:
				if len(value) > remaining {
					result.Truncated = true
					return result, nil
				}
				// Binary values that are not UTF-8 are base64 encoded by JSON.
				if utf8.Valid(value) {
					row[i] = string(value)
				}
			case string:
				if len(value) > remaining {
					result.Truncated = true
					return result, nil
				}
			case float64:
				if math.IsNaN(value) || math.IsInf(value, 0) {
					row[i] = strconv.FormatFloat(value, 'g', -1, 64)
				}
			case int64:
				// Retain exact identifiers in clients with JavaScript numbers.
				if value > 1<<53-1 || value < -(1<<53-1) {
					row[i] = strconv.FormatInt(value, 10)
				}
			}
		}
		buf, err := json.Marshal(row)
		if err != nil {
			return Result{}, err
		}
		remaining -= len(buf) + 1
		if remaining < 0 {
			result.Truncated = true
			break
		}
		result.Rows = append(result.Rows, row)
	}
	return result, rows.Err()
}

func safeError(ctx context.Context, err error) error {
	var ssl *tls.CertificateVerificationError
	var netErr net.Error
	var pg *pgconn.PgError
	var my *mysql.MySQLError
	var state string
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return errors.New("请求已取消")
	case errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
		return errors.New("连接或查询超时")
	case errors.Is(err, tunnel.ErrForward):
		return tunnel.ErrForward
	case errors.As(err, &ssl) || errors.Is(err, mysql.ErrNoTLS):
		return errors.New("TLS 验证失败，请检查服务端证书、主机名和系统信任设置")
	case errors.As(err, &pg):
		state = pg.Code
	case errors.As(err, &my):
		state = string(my.SQLState[:])
		switch my.Number {
		case 1044, 1045:
			state = "28000"
		case 1049:
			state = "3D000"
		case 1142:
			state = "42501"
		case 1146:
			state = "42P01"
		case 1054:
			state = "42703"
		case 1064:
			state = "42601"
		case 3024:
			state = "57014"
		}
	case errors.As(err, &netErr):
		if netErr.Timeout() {
			return errors.New("连接或查询超时")
		}
		return errors.New("无法连接数据库，请检查地址、端口及网络")
	}
	switch state {
	case "28000", "28P01":
		return errors.New("认证失败，请检查账号、密码和数据库访问策略")
	case "3D000":
		return errors.New("目标数据库不存在或不可访问")
	case "42501", "25006":
		return errors.New("权限不足或数据库只读")
	case "42P01", "42S02":
		return errors.New("找不到表或视图，请先列出可用表并检查模式名")
	case "42703", "42S22":
		return errors.New("找不到字段，请先查看表结构")
	case "42601":
		return errors.New("SQL 语法错误，请检查数据库方言")
	case "57014":
		return errors.New("查询超时或已取消")
	case "23505", "23000":
		return errors.New("写入违反数据约束")
	}
	return errors.New("数据库操作失败，请检查连接、TLS 设置、权限和 SQL")
}

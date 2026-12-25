package db

import (
	"errors"
	"strings"
	"unicode/utf8"

	"dbbridge/internal/model"
)

const maxSQL = 100 << 10

type statement struct {
	text  string
	args  []any
	write bool
}

func prepare(c model.Connection, tool, query, schema, table string) (statement, error) {
	pg := c.Engine == "postgres"
	schemaArg, nameArg := "?", "?"
	if pg {
		schemaArg, nameArg = "$1", "$2"
	}
	if len(schema) > 256 || len(table) > 256 || strings.ContainsAny(schema+table, "\x00") {
		return statement{}, errors.New("表名或模式名无效")
	}
	if schema == "" {
		schema = c.Database
		if pg {
			schema = "public"
		}
	}
	switch tool {
	case "list_databases":
		query = "SELECT schema_name FROM information_schema.schemata ORDER BY schema_name"
		if pg {
			query = "SELECT datname FROM pg_catalog.pg_database WHERE datallowconn AND NOT datistemplate AND pg_catalog.has_database_privilege(datname, 'CONNECT') ORDER BY datname"
		}
	case "list_tables":
		return statement{
			text: "SELECT table_name, table_type FROM information_schema.tables WHERE table_schema = " + schemaArg + " ORDER BY table_name",
			args: []any{schema},
		}, nil
	case "describe_table":
		if strings.TrimSpace(table) == "" {
			return statement{}, errors.New("请指定表名")
		}
		return statement{
			text: "SELECT column_name, data_type, is_nullable, column_default, character_maximum_length, numeric_precision, numeric_scale FROM information_schema.columns WHERE table_schema = " + schemaArg + " AND table_name = " + nameArg + " ORDER BY ordinal_position",
			args: []any{schema, table},
		}, nil
	case "execute_query", "explain_query":
		text, write, err := validateSQL(query, c.ReadOnly || tool == "explain_query")
		if err != nil {
			return statement{}, err
		}
		if tool == "explain_query" {
			text = "EXPLAIN " + text
		}
		return statement{text: text, write: write}, nil
	default:
		return statement{}, errors.New("不支持的数据库操作")
	}
	return statement{text: query}, nil
}

var (
	errSQL      = errors.New("只支持单条 SQL，请移除注释、转义反斜杠、变量或多余分号")
	errPolicy   = errors.New("该 SQL 包含不允许的操作或函数，请使用普通查询")
	errReadOnly = errors.New("只读模式仅允许 SELECT 查询")
)

// Additional guardrails. The database account must also enforce least privilege,
// especially for views, triggers, routines and non-transactional MySQL tables.
func validateSQL(query string, readOnly bool) (string, bool, error) {
	if len(query) > maxSQL || !utf8.ValidString(query) {
		return "", false, errors.New("SQL 必须是有效的 UTF-8，长度不超过 100 KiB")
	}
	q := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	if q == "" || strings.ContainsAny(q, "\x00\\") {
		return "", false, errSQL
	}
	var first string
	insertTarget := false
	for i := 0; i < len(q); {
		ch := q[i]
		if whitespace(ch) {
			i++
			continue
		}
		if first == "" && !asciiLetter(ch) {
			return "", false, errSQL
		}
		switch ch {
		case ';', '#', '$', '@':
			return "", false, errSQL
		case '-', '/':
			if strings.HasPrefix(q[i:], "--") || strings.HasPrefix(q[i:], "/*") {
				return "", false, errSQL
			}
		case '\'', '"', '`':
			// Doubled delimiters are the only supported escape syntax. Do not
			// skip comments or dollar quotes: their semantics vary by engine.
			closed := false
			for i++; i < len(q); i++ {
				if q[i] != ch {
					continue
				}
				i++
				if i == len(q) || q[i] != ch {
					closed = true
					break
				}
			}
			if !closed {
				return "", false, errSQL
			}
			if ch != '\'' && followedByParen(q[i:]) && !insertTarget {
				return "", false, errPolicy
			}
			continue
		}
		if !wordChar(ch) {
			if ch != '.' {
				insertTarget = false
			}
			if ch < ' ' || ch == 127 {
				return "", false, errSQL
			}
			i++
			continue
		}
		start := i
		for i < len(q) && wordChar(q[i]) {
			i++
		}
		word := strings.ToUpper(q[start:i])
		if first == "" {
			first = word
			switch first {
			case "SELECT", "WITH":
			case "INSERT", "DELETE", "UPDATE":
				if readOnly {
					return "", false, errReadOnly
				}
			default:
				return "", false, errPolicy
			}
			continue
		}
		switch word {
		case "INSERT", "UPDATE", "DELETE", "MERGE", "REPLACE", "TRUNCATE", "CREATE", "ALTER", "DROP",
			"CALL", "EXEC", "EXECUTE", "DO", "COPY", "LOAD", "IMPORT", "EXPORT", "INFILE", "OUTFILE", "DUMPFILE",
			"GRANT", "REVOKE", "RETURNING", "PROCEDURE", "LOCK", "UNLOCK", "FOR", "TEMPORARY", "COMMIT",
			"ROLLBACK", "SLEEP", "BENCHMARK", "GET_LOCK", "RELEASE_LOCK", "LOAD_FILE", "SET_CONFIG", "NEXTVAL",
			"SETVAL", "DBLINK", "DBLINK_EXEC", "LO_IMPORT", "LO_EXPORT", "LOWRITE", "LOPUT", "LO_PUT", "LO_UNLINK",
			"SYS_EVAL", "SYS_EXEC", "QUERY_TO_XML", "QUERY_TO_XMLSCHEMA", "QUERY_TO_XML_AND_XMLSCHEMA":
			// REPLACE() is a common string function, distinct from REPLACE INTO.
			if word != "REPLACE" || !followedByParen(q[i:]) {
				return "", false, errPolicy
			}
		case "INTO":
			if first != "INSERT" {
				return "", false, errPolicy
			}
			insertTarget = true
		case "SELECT", "VALUES", "SET":
			insertTarget = false
		}
		if followedByParen(q[i:]) && (strings.HasPrefix(word, "PG_") || strings.HasPrefix(word, "DBLINK_") || strings.HasPrefix(word, "LO_")) {
			return "", false, errPolicy
		}
	}
	write := first == "INSERT" || first == "DELETE" || first == "UPDATE"
	return q, write, nil
}

func followedByParen(s string) bool {
	return strings.HasPrefix(strings.TrimLeft(s, " \t\n\r\f\v"), "(")
}

func whitespace(c byte) bool {
	return c == ' ' || c >= '\t' && c <= '\r'
}

func asciiLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func wordChar(c byte) bool {
	return asciiLetter(c) || c >= '0' && c <= '9' || c == '_' || c >= 128
}

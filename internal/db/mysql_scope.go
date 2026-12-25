package db

import "strings"

// checkMySQLScope is a second guard for explicit database qualifiers in SQL
// already accepted by validateSQL. Views, triggers and routines can reference
// other objects indirectly. Database grants must enforce the actual boundary.
func checkMySQLScope(sql string, allowed []string) error {
	if len(allowed) == 0 {
		return nil
	}
	names := make(map[string]bool, len(allowed))
	for _, name := range allowed {
		names[name] = true // MySQL database names may be case-sensitive.
	}
	tokens, err := mysqlTokens(sql)
	if err != nil {
		return errPolicy
	}
	// Keep table lists separate from SELECT lists, function arguments and
	// nested statements. In FROM (t1, t2) the parentheses inherit table mode.
	type scope struct {
		query, tables, expectTable bool
	}
	var parents []scope
	var s scope
	for i := 0; i < len(tokens); i++ {
		word := tokens[i]
		switch strings.ToUpper(word) {
		case "(":
			group := s.expectTable
			s.expectTable = false
			parents = append(parents, s)
			s = scope{tables: group, expectTable: group}
		case ")":
			if len(parents) == 0 {
				return errPolicy
			}
			s = parents[len(parents)-1]
			parents = parents[:len(parents)-1]
		case ",":
			s.expectTable = s.tables
		case "SELECT":
			s = scope{query: true}
		case "FROM":
			// EXTRACT(YEAR FROM alias.col) and TRIM(... FROM alias.col)
			// are expressions, not table references.
			if s.query {
				s.tables, s.expectTable = true, true
			}
		case "INSERT", "UPDATE", "DELETE", "INTO", "TABLE", "JOIN", "STRAIGHT_JOIN", "USING":
			s = scope{query: true, tables: true, expectTable: true}
		case "WHERE", "HAVING", "GROUP", "ORDER", "LIMIT", "SET", "UNION":
			s.tables, s.expectTable = false, false
		case "LOW_PRIORITY", "HIGH_PRIORITY", "DELAYED", "IGNORE", "QUICK", "LATERAL":
			// DML modifiers do not consume the target table.
		case ".":
			// A leading decimal point is valid only in an expression.
			if s.expectTable || i+1 >= len(tokens) || tokens[i+1][0] < '0' || tokens[i+1][0] > '9' {
				return errPolicy
			}
		default:
			// Keep comma mode through ON conditions, even when they call
			// VALUES(col) or use aliases that resemble unreserved keywords.
			if i+2 < len(tokens) && tokens[i+1] == "." {
				// In expressions a.b normally means alias.column. A third part
				// or opening parenthesis makes the left name a database instead.
				explicit := s.expectTable || (i+3 < len(tokens) && (tokens[i+3] == "." || tokens[i+3] == "("))
				if explicit && !names[mysqlName(word)] {
					return errPolicy
				}
				// Qualified names can contain otherwise reserved words. Do not
				// interpret any of their components as new clauses.
				i += 2
				if i+2 < len(tokens) && tokens[i+1] == "." {
					i += 2
				}
			}
			s.expectTable = false
		}
	}
	if len(parents) != 0 {
		return errPolicy
	}
	return nil
}

// Keep quoted strings and identifiers opaque, including doubled delimiters.
// Treat double-quoted names as potential identifiers under ANSI_QUOTES.
func mysqlTokens(sql string) ([]string, error) {
	var tokens []string
	for i := 0; i < len(sql); {
		ch := sql[i]
		if whitespace(ch) {
			i++
			continue
		}
		start := i
		i++
		switch {
		case ch == '`' || ch == '"' || ch == '\'':
			for {
				if i >= len(sql) {
					return nil, errPolicy
				}
				i++
				if sql[i-1] != ch {
					continue
				}
				if i == len(sql) || sql[i] != ch {
					break
				}
				i++
			}
		case wordChar(ch):
			for i < len(sql) && wordChar(sql[i]) {
				i++
			}
			// Keep a trailing dot on a numeric literal (SELECT 1. FROM t).
			if i < len(sql) && sql[i] == '.' && strings.Trim(sql[start:i], "0123456789") == "" {
				i++
				for i < len(sql) && sql[i] >= '0' && sql[i] <= '9' {
					i++
				}
			}
		}
		tokens = append(tokens, sql[start:i])
	}
	return tokens, nil
}

func mysqlName(token string) string {
	if len(token) >= 2 && (token[0] == '`' || token[0] == '"') {
		quote := token[:1]
		return strings.ReplaceAll(token[1:len(token)-1], quote+quote, quote)
	}
	return token
}

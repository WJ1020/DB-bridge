// Package model defines the non-secret values exchanged by DB Bridge components.
package model

import (
	"errors"
	"net"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Connection is safe to persist. Credentials never enter this type.
type Connection struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Engine   string `json:"engine"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	User     string `json:"user"`
	TLS      bool   `json:"tls"`
	Enabled  bool   `json:"enabled"`
	ReadOnly bool   `json:"readOnly"`
	MaxRows  int    `json:"maxRows"`
	Timeout  int    `json:"timeout"`
	// Leave the legacy database field and serialized single-database profiles
	// intact. Their exact JSON is bound to the entry in the OS credential store.
	AdditionalDatabases []string `json:"additionalDatabases,omitempty"`
	SSH                 *SSH     `json:"ssh,omitempty"`
}

type Activity struct {
	At         string `json:"at"`
	Name       string `json:"name"`
	Tool       string `json:"tool"`
	Success    bool   `json:"success"`
	Rows       int    `json:"rows"`
	DurationMs int64  `json:"durationMs"`
}

var hostname = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9._-]*$`)

func (c Connection) Validate() error {
	if c.Engine != "mysql" && c.Engine != "postgres" {
		return errors.New("仅支持 MySQL 和 PostgreSQL")
	}
	for _, field := range []string{c.Name, c.Host, c.User} {
		if field == "" || strings.TrimSpace(field) != field || len(field) > 255 || strings.IndexFunc(field, unicode.IsControl) >= 0 {
			return errors.New("请输入有效的连接名称、主机和用户名，首尾不能包含空格")
		}
	}
	if err := c.validateDatabases(); err != nil {
		return err
	}
	if utf8.RuneCountInString(c.Name) > 64 {
		return errors.New("连接名称最长 64 个字符")
	}
	if !hostname.MatchString(c.Host) && net.ParseIP(c.Host) == nil {
		return errors.New("主机只能填写域名或 IP 地址，端口请单独填写")
	}
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("端口范围为 1–65535")
	}
	if c.Timeout < 1 || c.Timeout > 120 || c.MaxRows < 1 || c.MaxRows > 5000 {
		return errors.New("超时范围为 1–120 秒，行数限制为 1–5000")
	}
	if c.SSH != nil {
		return c.SSH.Validate()
	}
	return nil
}

// Databases returns exact identifiers. An empty list means account-wide access.
// A legacy name containing a comma always remains a single literal identifier.
func (c Connection) Databases() []string {
	if c.Database == "" && len(c.AdditionalDatabases) == 0 {
		return []string{}
	}
	return append([]string{c.Database}, c.AdditionalDatabases...)
}

func ValidDatabase(name string) bool {
	return name != "" && len(name) <= 255 && utf8.ValidString(name) &&
		name == strings.TrimSpace(name) && strings.IndexFunc(name, unicode.IsControl) < 0
}

func (c Connection) validateDatabases() error {
	if len(c.AdditionalDatabases) >= 128 {
		return errors.New("每个连接最多指定 128 个数据库")
	}
	seen := make(map[string]bool)
	for _, name := range c.Databases() {
		if !ValidDatabase(name) || seen[name] {
			return errors.New("数据库名无效或重复，请检查名称和分隔符")
		}
		seen[name] = true
	}
	return nil
}

func (c Connection) SameTarget(other Connection) bool {
	return c.Host == other.Host && c.Port == other.Port && c.Engine == other.Engine && c.User == other.User && (!other.TLS || c.TLS) && c.SameSSH(other)
}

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
	for _, field := range []string{c.Name, c.Host, c.User, c.Database} {
		if field == "" || strings.TrimSpace(field) != field || len(field) > 255 || strings.IndexFunc(field, unicode.IsControl) >= 0 {
			return errors.New("请输入有效的连接名称、主机、用户名和数据库名，首尾不能包含空格")
		}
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
	return nil
}

func (c Connection) SameTarget(other Connection) bool {
	return c.Host == other.Host && c.Port == other.Port && c.Engine == other.Engine && c.User == other.User && (!other.TLS || c.TLS)
}

package model

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	c := Connection{Name: "财务只读", Engine: "postgres", Host: "192.0.2.1", Database: "reporting", User: "reader", Port: 5432, MaxRows: 500, Timeout: 30}
	for _, v := range []string{"::1", "localhost", "127.0.0.1", "db-01.example.com"} {
		c.Host = v
		if err := c.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []func(*Connection){
		func(c *Connection) { c.Name = strings.Repeat("库", 65) },
		func(c *Connection) { c.Port = 65536 },
		func(c *Connection) { c.Host = "localhost:3306" },
		func(c *Connection) { c.Database = "none\x00" },
		func(c *Connection) { c.User = " " },
		func(c *Connection) { c.Engine = "other" },
		func(c *Connection) { c.MaxRows = 5001 },
		func(c *Connection) { c.Timeout = 0 },
	} {
		x := c
		bad(&x)
		if x.Validate() == nil {
			t.Error("invalid connection accepted", x)
		}
	}
}

func TestSameTarget(t *testing.T) {
	c := Connection{Host: "db", Port: 3306, Engine: "mysql", User: "a", TLS: false}
	upgrade := c
	upgrade.TLS = true
	if !upgrade.SameTarget(c) || c.SameTarget(upgrade) {
		t.Fatal("TLS downgrade allowed or upgrade rejected")
	}
}

func TestDatabaseNames(t *testing.T) {
	c := Connection{Engine: "mysql", Name: "dev", Host: "localhost", User: "reader", Port: 3306, Timeout: 5, MaxRows: 5}
	if err := c.Validate(); err != nil || len(c.Databases()) != 0 {
		t.Fatal("empty scope", err)
	}
	c.AdditionalDatabases = []string{"a"}
	if c.Validate() == nil {
		t.Fatal("accepted missing first name")
	}
	c.Database = "orders"
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"", " ", "invalid\n", " a", "orders", strings.Repeat("x", 256)} {
		c.AdditionalDatabases = []string{invalid}
		if c.Validate() == nil {
			t.Fatal("accepted invalid list")
		}
	}
}

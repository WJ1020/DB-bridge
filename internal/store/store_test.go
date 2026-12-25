package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"dbbridge/internal/model"
	"dbbridge/internal/vault"
)

type memoryVault struct {
	m    map[string]string
	fail bool
}

func (v memoryVault) Get(k string) (string, error) {
	if s, ok := v.m[k]; ok {
		return s, nil
	}
	return "", vault.ErrMissing
}
func (v memoryVault) Set(k, s string) error {
	if v.fail {
		return vault.ErrLocked
	}
	v.m[k] = s
	return nil
}
func (v memoryVault) Delete(k string) error {
	if v.fail {
		return vault.ErrLocked
	}
	delete(v.m, k)
	return nil
}

func sample() model.Connection {
	return model.Connection{Name: "开发库", Engine: "mysql", Host: "localhost", Port: 3306, Database: "db", User: "test", TLS: true, ReadOnly: true, MaxRows: 500, Timeout: 30}
}

func TestLegacyAndMultiDatabaseProfiles(t *testing.T) {
	keys := &memoryVault{m: map[string]string{}}
	repo, err := Open(t.TempDir(), keys)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	legacy := sample()
	legacy.Database = "old,one"
	legacy.Enabled = true
	data, err := json.Marshal(legacy)
	if err != nil || string(data) != `{"id":"","name":"开发库","engine":"mysql","host":"localhost","port":3306,"database":"old,one","user":"test","tls":true,"enabled":true,"readOnly":true,"maxRows":500,"timeout":30}` {
		t.Fatal("legacy credential binding changed")
	}
	c, err := repo.Save(legacy, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	c.AdditionalDatabases = []string{"另一个库"}
	if _, err = repo.Save(c, ""); err != nil {
		t.Fatal(err)
	}
	saved, pw, err := repo.Resolve(c.Name)
	if err != nil || pw != "fixture" || !reflect.DeepEqual(saved, c) {
		t.Fatal("did not preserve names", err)
	}
	// An out-of-band edit to the local config must not broaden access.
	c.Database, c.AdditionalDatabases = "", nil
	data, _ = json.Marshal(c)
	if _, err = repo.db.Exec("UPDATE connections SET profile=?", string(data)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = repo.Resolve(c.Name); err != errMismatch {
		t.Fatal("tampered database scope accepted", err)
	}
}

func TestProfileLifecycle(t *testing.T) {
	dir := t.TempDir()
	keys := &memoryVault{m: map[string]string{}}
	open := func() *Store {
		s, err := Open(dir, keys)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	desktop, agent := open(), open()
	const secret = "db-test-secret 🔑"
	c, err := desktop.Save(sample(), secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = agent.Resolve(c.Name); err != ErrUnavailable {
		t.Fatal("disabled alias resolved")
	}
	if _, err = desktop.Save(sample(), "other"); err == nil || len(keys.m) != 1 {
		t.Fatal("duplicate profile created")
	}
	for _, edit := range []func(*model.Connection){
		func(c *model.Connection) { c.User = "other" }, func(c *model.Connection) { c.Host = "example.com" },
		func(c *model.Connection) { c.Port = 3307 }, func(c *model.Connection) { c.TLS = false },
		func(c *model.Connection) { c.Engine = "postgres" },
	} {
		next := c
		edit(&next)
		if _, err = desktop.ForTest(next, ""); err == nil {
			t.Fatal("reused password at new target")
		}
		if _, err = desktop.Save(next, ""); err == nil {
			t.Fatal("persisted changed target without reauthentication")
		}
	}
	c.Enabled = true
	if _, err = desktop.Save(c, ""); err != nil {
		t.Fatal(err)
	}
	got, pw, err := agent.Resolve(c.Name)
	if err != nil || !reflect.DeepEqual(got, c) || pw != secret {
		t.Fatal("cross-process reload failed", err)
	}
	keys.fail = true
	if _, err = desktop.Save(c, "rotated"); err != vault.ErrLocked {
		t.Fatal(err)
	}
	if err = desktop.Delete(c.ID); err != vault.ErrLocked {
		t.Fatal(err)
	}
	keys.fail = false
	if _, pw, err = agent.Resolve(c.Name); err != nil || pw != secret {
		t.Fatal("failed edit lost profile")
	}
	if _, err = desktop.Save(c, "rotated"); err != nil {
		t.Fatal(err)
	}
	if _, pw, err = agent.Resolve(c.Name); err != nil || pw != "rotated" {
		t.Fatal("password did not rotate")
	}
	forged := c
	forged.ReadOnly = false
	b, _ := json.Marshal(forged)
	if _, err = desktop.db.Exec("UPDATE connections SET profile=?", string(b)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = agent.Resolve(c.Name); err != errMismatch {
		t.Fatal("tampered permission accepted")
	}
	if err = desktop.Delete(c.ID); err != nil || len(keys.m) > 0 {
		t.Fatal("delete failed", err)
	}
	if _, _, err = agent.Resolve(c.Name); err != ErrUnavailable {
		t.Fatal("deleted alias resolved")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "db-bridge.sqlite*"))
	if len(files) == 0 {
		t.Fatal("no config database")
	}
	for _, f := range files {
		buf, err := os.ReadFile(f)
		if err != nil || bytes.Contains(buf, []byte(secret)) || bytes.Contains(buf, []byte("rotated")) {
			t.Fatal("secret persisted in database", err)
		}
	}
}

func TestActivity(t *testing.T) {
	s, err := Open(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := 0; i < 505; i++ {
		if err = s.Record("dev", "execute_query", true, i, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	a, err := s.Activity()
	if err != nil || len(a) != 100 || a[0].Rows != 504 || !a[0].Success {
		t.Fatal("activity window", err)
	}
	var count int
	if err = s.db.QueryRow("SELECT COUNT(*) FROM activity").Scan(&count); err != nil || count != 500 {
		t.Fatal("retention", count, err)
	}
}

func TestValidation(t *testing.T) {
	s, err := Open(t.TempDir(), &memoryVault{m: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, c := range []model.Connection{{}, {Name: "a"}} {
		if _, err = s.Save(c, "secret"); err == nil {
			t.Fatal("invalid profile accepted")
		}
	}
	c := sample()
	c.Host = "localhost/other?x=y"
	if _, err = s.Save(c, "test"); err == nil {
		t.Fatal("accepted URL")
	}
	c = sample()
	if _, err = s.Save(c, ""); err == nil {
		t.Fatal("empty password")
	}
	if _, err = s.Save(c, "bad\x00pwd"); err == nil {
		t.Fatal("null byte")
	}
	if _, err = s.ForTest(c, "test"); err != nil {
		t.Fatal(err)
	}
	c.ID = "absent"
	if _, err = s.Save(c, "new"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
}

func TestLocalePreferences(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Language(); got.Preference != "auto" {
		t.Fatalf("initial preference: %+v", got)
	}
	for _, pref := range []string{"en", "zh", "auto"} {
		before, err := s.SetLanguage(pref)
		if err != nil || before.Preference != pref {
			t.Fatal(before, err)
		}
		if _, err := s.SetLanguage("unsupported"); err == nil {
			t.Fatal("invalid language persisted")
		}
		s.Close()
		s, err = Open(dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Language(); got != before {
			t.Fatal("lost language on restart", got)
		}
	}
	s.Close()
}

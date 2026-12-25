package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dbbridge/internal/model"
	"dbbridge/internal/vault"
)

func credentialStore(t *testing.T) (*Store, *memoryVault, string) {
	t.Helper()
	dir := t.TempDir()
	keys := &memoryVault{m: make(map[string]string)}
	s, err := Open(dir, keys)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, keys, dir
}

func sshProfile() model.Connection {
	c := sample()
	c.Enabled = true
	c.SSH = &model.SSH{
		Host: "jump.example.com", Port: 22, User: "fixture", Auth: "password",
		Fingerprint: "SHA256:" + strings.Repeat("A", 43),
	}
	return c
}

func rejectCredentials(t *testing.T, s *Store, c model.Connection, creds model.Credentials) {
	t.Helper()
	got, testErr := s.CredentialsForTest(c, creds)
	_, saveErr := s.SaveCredentials(c, creds)
	if testErr == nil || saveErr == nil || got != (model.Credentials{}) {
		t.Fatal("invalid input was accepted or credentials returned on failure")
	}
	for _, value := range []string{creds.Password, creds.SSHSecret} {
		if value != "" && (strings.Contains(testErr.Error(), value) || strings.Contains(saveErr.Error(), value)) {
			t.Fatal("secret included in error")
		}
	}
}

func TestSSHCredentialsLifecycle(t *testing.T) {
	s, keys, dir := credentialStore(t)
	c := sshProfile()
	both := model.Credentials{Password: "fixture-db-token : \"数据库\"\n", SSHSecret: " fixture-ssh-token : 🔑\n"}
	for _, invalid := range []model.Credentials{
		{}, {Password: both.Password}, {SSHSecret: both.SSHSecret},
		{Password: both.Password, SSHSecret: strings.Repeat("x", 2049)},
		{Password: both.Password, SSHSecret: "ssh\x00token"},
		{Password: "db\x00token", SSHSecret: both.SSHSecret},
	} {
		rejectCredentials(t, s, c, invalid)
	}
	if got, err := s.CredentialsForTest(c, both); err != nil || got != both || len(keys.m) != 0 {
		t.Fatal("new test should use supplied values without saving", err)
	}
	c.Enabled = false
	c, err := s.SaveCredentials(c, both)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys.m) != 1 || !strings.HasPrefix(keys.m[c.ID], "v2:") {
		t.Fatal("SSH secrets must share one entry incompatible with the old v1 reader")
	}
	if _, got, err := s.ResolveCredentials(c.Name); err != ErrUnavailable || got != (model.Credentials{}) {
		t.Fatal("disabled connection resolved")
	}
	c.Enabled = true
	if _, err = s.SaveCredentials(c, model.Credentials{}); err != nil {
		t.Fatal(err)
	}
	// Direct-only callers must never fall back to connecting without SSH.
	if _, pw, err := s.Resolve(c.Name); err == nil || pw != "" {
		t.Fatal("direct resolver returned SSH profile")
	}
	if pw, err := s.ForTest(c, both.Password); err == nil || pw != "" {
		t.Fatal("direct test accepted SSH profile")
	}
	if _, err = s.Save(c, both.Password); err == nil {
		t.Fatal("direct save accepted SSH profile")
	}

	for _, supplied := range []model.Credentials{{}, {Password: "fixture-db-change"}, {SSHSecret: "fixture-ssh-change"}} {
		if supplied.Password != "" {
			both.Password = supplied.Password
		}
		if supplied.SSHSecret != "" {
			both.SSHSecret = supplied.SSHSecret
		}
		before := keys.m[c.ID]
		if got, err := s.CredentialsForTest(c, supplied); err != nil || got != both || keys.m[c.ID] != before {
			t.Fatal("test changed stored credentials or returned the wrong pair", err)
		}
		if _, err = s.SaveCredentials(c, supplied); err != nil {
			t.Fatal(err)
		}
		if profile, got, err := s.ResolveCredentials(c.Name); err != nil || got != both || !reflect.DeepEqual(c, profile) {
			t.Fatal("password reuse or rotation failed", err)
		}
	}
	next := c
	next.Host = "other.example.com"
	rejectCredentials(t, s, next, model.Credentials{SSHSecret: both.SSHSecret})
	if got, err := s.CredentialsForTest(next, model.Credentials{Password: "fixture-db-new"}); err != nil || got.SSHSecret != both.SSHSecret {
		t.Fatal("SSH credentials should survive a database target change", err)
	}
	keys.fail = true
	if _, err = s.SaveCredentials(next, model.Credentials{Password: "fixture-db-new"}); err != vault.ErrLocked {
		t.Fatal("keychain error ignored", err)
	}
	keys.fail = false
	if profile, got, err := s.ResolveCredentials(c.Name); err != nil || got != both || !reflect.DeepEqual(c, profile) {
		t.Fatal("failed write lost prior credentials", err)
	}
	if err = s.Delete(c.ID); err != nil || len(keys.m) != 0 {
		t.Fatal("did not remove both credentials", err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "db-bridge.sqlite*"))
	if err != nil || len(files) == 0 {
		t.Fatal("no SQLite data to inspect")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil || bytes.Contains(data, []byte("fixture-db-")) || bytes.Contains(data, []byte("fixture-ssh-")) {
			t.Fatal("credentials written to SQLite", err)
		}
	}
}

func TestSSHSettingsChanges(t *testing.T) {
	s, keys, dir := credentialStore(t)
	both := model.Credentials{Password: "fixture-db-token", SSHSecret: "fixture-ssh-token"}
	c, err := s.SaveCredentials(sshProfile(), both)
	if err != nil {
		t.Fatal(err)
	}
	dbOnly := model.Credentials{Password: "fixture-db-new"}
	for field, edit := range map[string]func(*model.SSH){
		"host":        func(v *model.SSH) { v.Host = "other.example.com" },
		"port":        func(v *model.SSH) { v.Port++ },
		"user":        func(v *model.SSH) { v.User = "other" },
		"fingerprint": func(v *model.SSH) { v.Fingerprint = "SHA256:B" + strings.Repeat("A", 42) },
	} {
		t.Run(field, func(t *testing.T) {
			next, ssh := c, *c.SSH
			next.SSH = &ssh
			edit(next.SSH)
			rejectCredentials(t, s, next, model.Credentials{SSHSecret: "fixture-ssh-new"})
			rejectCredentials(t, s, next, dbOnly)
			if got, err := s.CredentialsForTest(next, both); err != nil || got != both {
				t.Fatal("new values should permit a different jump host", err)
			}
		})
	}

	c.SSH.Auth, c.SSH.KeyPath = "key", filepath.Join(dir, "id_fixture")
	rejectCredentials(t, s, c, model.Credentials{SSHSecret: "fixture-key-passphrase"})
	if got, err := s.CredentialsForTest(c, dbOnly); err != nil || got != dbOnly {
		t.Fatal("password was reused as key passphrase", err)
	}
	if _, err = s.SaveCredentials(c, dbOnly); err != nil {
		t.Fatal(err)
	}
	if _, got, err := s.ResolveCredentials(c.Name); err != nil || got != dbOnly {
		t.Fatal("key without passphrase failed", err)
	}
	if _, err = s.SaveCredentials(c, model.Credentials{SSHSecret: "fixture-key-passphrase"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveCredentials(c, model.Credentials{}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.CredentialsForTest(c, dbOnly); err != nil || got.SSHSecret != "fixture-key-passphrase" {
		t.Fatal("key passphrase not reused", err)
	}
	c.SSH.KeyPath = filepath.Join(dir, "other_key")
	rejectCredentials(t, s, c, model.Credentials{})
	if got, err := s.CredentialsForTest(c, dbOnly); err != nil || got != dbOnly {
		t.Fatal("key passphrase reused for a different key", err)
	}
	if _, err = s.SaveCredentials(c, dbOnly); err != nil {
		t.Fatal(err)
	}
	if _, got, err := s.ResolveCredentials(c.Name); err != nil || got != dbOnly {
		t.Fatal("stale key passphrase retained", err)
	}

	c.SSH = nil
	rejectCredentials(t, s, c, model.Credentials{})
	if got, err := s.CredentialsForTest(c, both); err != nil || got.SSHSecret != "" {
		t.Fatal("disabled SSH secret returned by test", err)
	}
	if _, err = s.SaveCredentials(c, both); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(c)
	if keys.m[c.ID] != fmt.Sprintf("v1:%x:", sha256.Sum256(b))+both.Password || len(keys.m) != 1 {
		t.Fatal("legacy entry changed format or retained an SSH secret")
	}
	if _, pw, err := s.Resolve(c.Name); err != nil || pw != both.Password {
		t.Fatal("direct connection did not recover", err)
	}
	c.SSH = sshProfile().SSH
	rejectCredentials(t, s, c, model.Credentials{SSHSecret: both.SSHSecret})
	rejectCredentials(t, s, c, dbOnly)
}

func TestSSHBindingAndCorruptCredentials(t *testing.T) {
	s, keys, _ := credentialStore(t)
	both := model.Credentials{Password: "fixture-db-token", SSHSecret: "fixture-ssh-token"}
	c, err := s.SaveCredentials(sshProfile(), both)
	if err != nil {
		t.Fatal(err)
	}
	previous := keys.m[c.ID]
	for _, payload := range []string{"", "fixture-db-token", "[]", `["db"]`, `["db","ssh","extra"]`, `["db",null]`, `["","ssh"]`, `["db",""]`, `["db","bad\u0000"]`} {
		keys.m[c.ID] = prefix(c) + payload
		if _, got, err := s.ResolveCredentials(c.Name); err != errMismatch || got != (model.Credentials{}) {
			t.Fatal("invalid credentials accepted")
		}
	}
	delete(keys.m, c.ID)
	rejectCredentials(t, s, c, model.Credentials{Password: both.Password})
	if _, err = s.SaveCredentials(c, both); err != nil || keys.m[c.ID] != previous {
		t.Fatal("could not replace missing item", err)
	}

	// Editing SQLite must never authorize reuse at the altered destination,
	// even if the desktop supplies one fresh secret.
	c.SSH.Host = "other.example.com"
	data, _ := json.Marshal(c)
	if _, err = s.db.Exec("UPDATE connections SET profile=?", string(data)); err != nil {
		t.Fatal(err)
	}
	if _, got, err := s.ResolveCredentials(c.Name); err != errMismatch || got != (model.Credentials{}) {
		t.Fatal("altered profile resolved")
	}
	rejectCredentials(t, s, c, model.Credentials{Password: both.Password})
	rejectCredentials(t, s, c, model.Credentials{SSHSecret: both.SSHSecret})
	if _, err = s.SaveCredentials(c, both); err != nil {
		t.Fatal("could not rebind using fresh credentials", err)
	}
}

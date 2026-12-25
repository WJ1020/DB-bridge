package model

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestSSHProfile(t *testing.T) {
	key := filepath.Join(t.TempDir(), "id_ed25519")
	valid := SSH{Host: "jump.example.org", Port: 22, User: "engineer", Auth: "key", KeyPath: key, Fingerprint: "SHA256:" + strings.Repeat("A", 43)}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(*SSH){
		func(s *SSH) { s.Host = "ssh://user@example.org" },
		func(s *SSH) { s.Port = 0 },
		func(s *SSH) { s.Port = 65536 },
		func(s *SSH) { s.User = "user\n" },
		func(s *SSH) { s.Fingerprint = "" },
		func(s *SSH) { s.Fingerprint += "=" },
		func(s *SSH) { s.Fingerprint = "SHA256:" + strings.Repeat("!", 43) },
		func(s *SSH) { s.Auth = "password" }, // stale private key path
		func(s *SSH) { s.Auth = "unknown" },
		func(s *SSH) { s.KeyPath = "relative" },
		func(s *SSH) { s.KeyPath += "\x00" },
	} {
		s := valid
		edit(&s)
		if s.Validate() == nil {
			t.Fatalf("accepted invalid SSH profile: %+v", s)
		}
	}
	valid.KeyPath, valid.Auth, valid.Host = "", "password", "::1"
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCredentialsDoNotSerialize(t *testing.T) {
	b, err := json.Marshal(Credentials{Password: "db-example", SSHSecret: "ssh-example"})
	if err != nil || string(b) != "{}" {
		t.Fatal("credentials must never be serialized as a profile")
	}
}

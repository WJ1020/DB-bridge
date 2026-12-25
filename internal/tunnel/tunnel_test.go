package tunnel

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dbbridge/internal/model"
	"golang.org/x/crypto/ssh"
)

func TestPrivateKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test-key")
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(key, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	signer, err := privateKey(path, "")
	if err != nil {
		t.Fatal(err)
	}
	want, err := ssh.NewPublicKey(pub)
	if err != nil || !bytes.Equal(signer.PublicKey().Marshal(), want.Marshal()) {
		t.Fatal("different signing key")
	}
	for _, name := range []string{dir, filepath.Join(dir, "missing"), os.DevNull} {
		if _, err := privateKey(name, ""); !errors.Is(err, errKeyFile) {
			t.Fatal("expected sanitized file error")
		}
	}
	for _, tc := range []struct {
		data []byte
		want error
	}{
		{nil, errKeyFile},
		{make([]byte, maxKeyBytes+1), errKeyFile},
		{[]byte("invalid test key"), errKey},
	} {
		if err := os.WriteFile(path, tc.data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := privateKey(path, ""); !errors.Is(err, tc.want) {
			t.Fatal("expected sanitized key error")
		}
	}
}

func TestRefuseMissingCredentials(t *testing.T) {
	var s model.SSH
	if _, err := Open(t.Context(), s, "", ""); err != errPin {
		t.Fatal("missing fingerprint accepted")
	}
	s.Fingerprint = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, auth := range []string{"password", "unknown"} {
		s.Auth = auth
		if _, err := Open(t.Context(), s, "", ""); err != errAuth {
			t.Fatal("missing or unsupported authentication accepted")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Fingerprint(ctx, "127.0.0.1", 22); err == nil || err.Error() != "请求已取消" {
		t.Fatal("probe ignored cancellation")
	}
}

func TestFingerprintCanceledDuringHandshake(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Fingerprint(ctx, "127.0.0.1", listener.Addr().(*net.TCPAddr).Port)
		done <- err
	}()
	listener.(*net.TCPListener).SetDeadline(time.Now().Add(2 * time.Second))
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	cancel()
	select {
	case err := <-done:
		if err == nil || err.Error() != "请求已取消" {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SSH handshake did not stop")
	}
}

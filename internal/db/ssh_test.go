package db

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dbbridge/internal/model"
	"dbbridge/internal/tunnel"
	"golang.org/x/crypto/ssh"
)

// This hostname deliberately can't be resolved by the local database drivers.
const remoteDB = "only-on-jump-host.invalid"

type jumpHost struct {
	profile      model.SSH
	secret       string
	authAttempts atomic.Int32
	sessions     atomic.Int32
	forwards     atomic.Int32
}

// Serve SSH on a random loopback port. Accept only a fixed destination and
// handle its bytes in the test; never provide a general-purpose TCP forward.
func newJumpHost(t *testing.T, key bool, port int, serve func(ssh.Channel)) *jumpHost {
	t.Helper()
	f := &jumpHost{secret: rand.Text()}
	f.profile = model.SSH{Host: "127.0.0.1", User: "testjump", Auth: "password"}
	cfg := &ssh.ServerConfig{}
	denied := errors.New("denied")
	if key {
		_, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "", []byte(f.secret))
		if err != nil {
			t.Fatal(err)
		}
		f.profile.Auth, f.profile.KeyPath = "key", filepath.Join(t.TempDir(), "id_ed25519")
		if err := os.WriteFile(f.profile.KeyPath, pem.EncodeToMemory(block), 0600); err != nil {
			t.Fatal(err)
		}
		public, err := ssh.NewPublicKey(private.Public())
		if err != nil {
			t.Fatal(err)
		}
		cfg.PublicKeyCallback = func(meta ssh.ConnMetadata, offered ssh.PublicKey) (*ssh.Permissions, error) {
			f.authAttempts.Add(1)
			if meta.User() == f.profile.User && bytes.Equal(offered.Marshal(), public.Marshal()) {
				return nil, nil
			}
			return nil, denied
		}
	} else {
		cfg.PasswordCallback = func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			f.authAttempts.Add(1)
			if meta.User() == f.profile.User && string(password) == f.secret {
				return nil, nil
			}
			return nil, denied
		}
	}
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	host, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AddHostKey(host)
	f.profile.Fingerprint = ssh.FingerprintSHA256(host.PublicKey())
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f.profile.Port = listener.Addr().(*net.TCPAddr).Port
	var group sync.WaitGroup
	t.Cleanup(func() { listener.Close(); group.Wait() })
	group.Go(func() {
		for {
			socket, err := listener.Accept()
			if err != nil {
				return
			}
			group.Go(func() {
				defer socket.Close()
				socket.SetDeadline(time.Now().Add(10 * time.Second))
				conn, channels, requests, err := ssh.NewServerConn(socket, cfg)
				if err != nil {
					return // expected for probes and failed authentication
				}
				defer conn.Close()
				f.sessions.Add(1)
				go ssh.DiscardRequests(requests)
				for request := range channels {
					var dest struct {
						Host       string
						Port       uint32
						Origin     string
						OriginPort uint32
					}
					if request.ChannelType() != "direct-tcpip" || ssh.Unmarshal(request.ExtraData(), &dest) != nil ||
						dest.Host != remoteDB || int(dest.Port) != port || serve == nil {
						request.Reject(ssh.Prohibited, "no forwarding")
						continue
					}
					channel, messages, err := request.Accept()
					if err != nil {
						return
					}
					f.forwards.Add(1)
					go ssh.DiscardRequests(messages)
					group.Go(func() {
						defer channel.Close()
						serve(channel)
					})
				}
			})
		}
	})
	return f
}

func (f *jumpHost) connection(engine string, port int) (model.Connection, model.Credentials) {
	return model.Connection{
		Engine: engine, Name: "local test", Host: remoteDB, Port: port, User: "reader", Database: "sample",
		SSH: &f.profile, MaxRows: 10, Timeout: 5, ReadOnly: true, Enabled: true,
	}, model.Credentials{Password: rand.Text(), SSHSecret: f.secret}
}

// The integration scripts opt into an actual database on loopback. Neither
// database nor SSH credentials come from a saved profile or a system key file.
func TestIntegrationSSH(t *testing.T) {
	engine := os.Getenv("DBBRIDGE_TEST_ENGINE")
	if engine == "" {
		t.Skip("temporary local database not configured")
	}
	port, err := strconv.Atoi(os.Getenv("DBBRIDGE_TEST_PORT"))
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"password", "key"} {
		t.Run(method, func(t *testing.T) {
			f := newJumpHost(t, method == "key", port, func(channel ssh.Channel) {
				db, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
				if err != nil {
					t.Error("cannot reach temporary loopback database")
					return
				}
				defer db.Close()
				go func() {
					io.Copy(db, channel)
					db.Close()
				}()
				io.Copy(channel, db)
			})
			c, creds := f.connection(engine, port)
			c.User, c.Database = os.Getenv("DBBRIDGE_TEST_USER"), os.Getenv("DBBRIDGE_TEST_DATABASE")
			creds.Password = os.Getenv("DBBRIDGE_TEST_PASSWORD")
			if other := os.Getenv("DBBRIDGE_TEST_DATABASE2"); other != "" {
				c.AdditionalDatabases = []string{other}
			}
			if err := TestWithCredentials(t.Context(), c, creds); err != nil {
				t.Fatal(err)
			}
			names := c.Databases()
			target := names[len(names)-1]
			r, err := RunWithCredentials(t.Context(), c, creds, "execute_query", target, "SELECT 'via ssh'", "", "")
			if err != nil || len(r.Rows) != 1 || r.Rows[0][0] != "via ssh" || int(f.forwards.Load()) < len(names)+1 {
				t.Fatalf("unexpected tunneled query result: %v", err)
			}
			if f.sessions.Load() != 2 {
				t.Fatal("expected one SSH session per request, independent of database count")
			}
		})
	}
}

func TestSSHFingerprintAndAuth(t *testing.T) {
	for _, method := range []string{"password", "key"} {
		t.Run(method, func(t *testing.T) {
			f := newJumpHost(t, method == "key", 5432, func(ch ssh.Channel) { io.Copy(ch, ch) })
			s := f.profile
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			pin, err := tunnel.Fingerprint(ctx, s.Host, s.Port)
			if err != nil || pin != s.Fingerprint || f.authAttempts.Load() != 0 {
				t.Fatalf("fingerprint lookup attempted authentication or failed: %v", err)
			}
			wrong := s
			wrong.Fingerprint = "SHA256:" + strings.Repeat("A", 43)
			target := net.JoinHostPort(remoteDB, "5432")
			if link, err := tunnel.Open(ctx, wrong, f.secret, target); link != nil || err == nil || !strings.Contains(err.Error(), "指纹") || f.authAttempts.Load() != 0 {
				t.Fatalf("incorrect host key accepted or sent credentials: %v", err)
			}
			if link, err := tunnel.Open(ctx, s, f.secret+"x", target); link != nil || err == nil || strings.Contains(err.Error(), f.secret) {
				t.Fatal("incorrect SSH secret accepted or disclosed")
			}
			link, err := tunnel.Open(ctx, s, f.secret, target)
			if err != nil {
				t.Fatal(err)
			}
			defer link.Close()
			conn, err := link.DialContext(ctx, "pipe", "ignored")
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
				t.Fatal(err)
			}
			data := []byte(rand.Text())
			if _, err := conn.Write(data); err != nil {
				t.Fatal(err)
			}
			out := make([]byte, len(data))
			if _, err := io.ReadFull(conn, out); err != nil || !bytes.Equal(out, data) {
				t.Fatalf("forwarded data mismatch: %v", err)
			}
			conn.SetReadDeadline(time.Now().Add(-time.Second))
			if _, err := conn.Read(out); !errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatal("deadline ignored")
			}
		})
	}
}

func TestSSHChecksBeforeDial(t *testing.T) {
	f := newJumpHost(t, false, 5432, nil)
	c, creds := f.connection("postgres", 5432)
	if db, err := open(c, creds.Password, time.Second, nil); db != nil || err != errBadConfig {
		t.Fatal("SSH profile allowed a direct driver connection")
	}
	for _, tc := range []struct {
		enabled       bool
		target, query string
	}{
		{false, "", "SELECT 1"},
		{true, "not_allowed", "SELECT 1"},
		{true, "", "DELETE FROM some_table"},
	} {
		c.Enabled = tc.enabled
		if _, err := RunWithCredentials(t.Context(), c, creds, "execute_query", tc.target, tc.query, "", ""); err == nil || f.authAttempts.Load() != 0 {
			t.Fatal("invalid or unauthorized request reached SSH")
		}
	}
}

// Stop after the driver's TLS ClientHello. A successful forward alone would
// not catch drivers resolving DNS locally or sending the jump host as SNI.
func clientHello(ch ssh.Channel, engine string) bool {
	if engine == "postgres" {
		var request [8]byte
		if _, err := io.ReadFull(ch, request[:]); err != nil || binary.BigEndian.Uint32(request[4:]) != 80877103 {
			return false
		}
		ch.Write([]byte("S"))
	} else {
		// MySQL protocol 10, CLIENT_PROTOCOL_41 and CLIENT_SSL.
		greeting := []byte("\x0a8.4\x00\x01\x00\x00\x0012345678\x00\x01\x0a")
		ch.Write(append([]byte{byte(len(greeting)), 0, 0, 0}, greeting...))
		var request [36]byte
		if _, err := io.ReadFull(ch, request[:]); err != nil || request[5]&8 == 0 {
			return false
		}
	}
	var header [5]byte
	if _, err := io.ReadFull(ch, header[:]); err != nil || header[0] != 22 {
		return false
	}
	data := make([]byte, binary.BigEndian.Uint16(header[3:]))
	_, err := io.ReadFull(ch, data)
	return err == nil && bytes.Contains(data, []byte(remoteDB))
}

func TestSSHDriverTLSAndTimeout(t *testing.T) {
	for _, engine := range []string{"mysql", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			hello := make(chan bool, 1)
			f := newJumpHost(t, false, 1234, func(ch ssh.Channel) {
				hello <- clientHello(ch, engine)
				io.Copy(io.Discard, ch) // Simulate a stuck TLS handshake.
			})
			c, creds := f.connection(engine, 1234)
			c.TLS = true
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			err := TestWithCredentials(ctx, c, creds)
			if err == nil || !strings.Contains(err.Error(), "超时") {
				t.Fatalf("expected TLS handshake timeout: %v", err)
			}
			select {
			case ok := <-hello:
				if !ok {
					t.Fatal("missing TLS or incorrect SNI")
				}
			default:
				t.Fatal("driver never reached TLS through SSH")
			}
			c.Port++
			if err := TestWithCredentials(t.Context(), c, creds); !errors.Is(err, tunnel.ErrForward) {
				t.Fatalf("forwarding failure not reported: %v", err)
			}
		})
	}
}

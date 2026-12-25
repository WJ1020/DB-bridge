// Package tunnel opens one request-scoped SSH transport to a fixed database.
// It never listens on a local port or consults the user's SSH agent or config.
package tunnel

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"dbbridge/internal/model"
	"golang.org/x/crypto/ssh"
)

var (
	errConnect = errors.New("无法连接 SSH 服务器，请检查地址、端口及网络")
	errKeyFile = errors.New("无法读取 SSH 私钥，请选择不超过 1 MB 的普通文件")
	errKey     = errors.New("SSH 私钥格式不受支持或口令不正确")
	errPin     = errors.New("SSH 主机密钥指纹不匹配，请核实服务器身份")
	errAuth    = errors.New("SSH 认证失败，请检查用户名、密码或私钥")
	ErrForward = errors.New("SSH 转发失败，请检查数据库地址、端口及转发权限")
)

// A probe aborts key exchange before user authentication. Return the public
// fingerprint through the callback error, never through a trusted connection.
type observedKey struct{ fingerprint string }

func (*observedKey) Error() string { return "SSH host key received" }

func Fingerprint(ctx context.Context, host string, port int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cfg := &ssh.ClientConfig{
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			return &observedKey{ssh.FingerprintSHA256(key)}
		},
	}
	link, err := connect(ctx, net.JoinHostPort(host, strconv.Itoa(port)), cfg)
	if link != nil {
		link.Close()
	}
	var observed *observedKey
	if errors.As(err, &observed) {
		return observed.fingerprint, nil
	}
	return "", failure(ctx, errConnect)
}

type Tunnel struct {
	client *ssh.Client
	target string
	stop   func() bool
}

func (t *Tunnel) Close() error {
	t.stop()
	return t.client.Close()
}

func Open(ctx context.Context, profile model.SSH, secret, target string) (*Tunnel, error) {
	if profile.Fingerprint == "" {
		return nil, errPin
	}
	if ctx.Err() != nil {
		return nil, failure(ctx, errConnect)
	}
	var auth ssh.AuthMethod
	switch profile.Auth {
	case "password":
		if secret == "" {
			return nil, errAuth
		}
		auth = ssh.Password(secret)
	case "key":
		signer, err := privateKey(profile.KeyPath, secret)
		if err != nil {
			return nil, err
		}
		auth = ssh.PublicKeys(signer)
	default:
		return nil, errAuth
	}
	var verified atomic.Bool
	cfg := &ssh.ClientConfig{
		User: profile.User, Auth: []ssh.AuthMethod{auth},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != profile.Fingerprint {
				return errPin
			}
			verified.Store(true)
			return nil
		},
	}
	link, err := connect(ctx, net.JoinHostPort(profile.Host, strconv.Itoa(profile.Port)), cfg)
	if err != nil {
		switch {
		case errors.Is(err, errPin):
			return nil, errPin
		case verified.Load():
			return nil, failure(ctx, errAuth)
		default:
			return nil, failure(ctx, errConnect)
		}
	}
	link.target = target
	return link, nil
}

func failure(ctx context.Context, fallback error) error {
	switch ctx.Err() {
	case context.Canceled:
		return errors.New("请求已取消")
	case context.DeadlineExceeded:
		return errors.New("连接或查询超时")
	}
	return fallback
}

func connect(ctx context.Context, address string, cfg *ssh.ClientConfig) (*Tunnel, error) {
	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	// NewClientConn and channel opens can block even after the initial TCP
	// connect. Tie the socket to the entire request, not the driver's dial ctx.
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	conn, channels, requests, err := ssh.NewClientConn(raw, address, cfg)
	if err != nil {
		stop()
		raw.Close()
		return nil, err
	}
	return &Tunnel{client: ssh.NewClient(conn, channels, requests), stop: stop}, nil
}

// DialContext ignores driver-supplied addresses (even for pgx cancellation
// requests). The jump host resolves only the configured database hostname.
func (t *Tunnel) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	remote, err := t.client.DialContext(ctx, "tcp", t.target)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrForward
	}
	// ssh channels do not implement read/write deadlines. Both database
	// drivers need them, so hand the driver a deadline-aware in-memory pipe.
	local, bridge := net.Pipe()
	go relay(bridge, remote)
	go relay(remote, bridge)
	return local, nil
}

func relay(dst, src net.Conn) {
	io.Copy(dst, src)
	dst.Close()
	src.Close()
}

const maxKeyBytes = 1 << 20

func privateKey(path, passphrase string) (ssh.Signer, error) {
	// Check before opening special files. O_NONBLOCK also protects against a
	// FIFO replacing the checked file; re-check the actual handle before use.
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxKeyBytes {
		return nil, errKeyFile
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errKeyFile
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) || opened.Size() > maxKeyBytes {
		return nil, errKeyFile
	}
	data, err := io.ReadAll(io.LimitReader(file, maxKeyBytes+1))
	defer clear(data)
	if err != nil || len(data) == 0 || len(data) > maxKeyBytes {
		return nil, errKeyFile
	}
	var signer ssh.Signer
	if passphrase == "" {
		signer, err = ssh.ParsePrivateKey(data)
	} else {
		password := []byte(passphrase)
		defer clear(password)
		signer, err = ssh.ParsePrivateKeyWithPassphrase(data, password)
	}
	if err != nil {
		return nil, errKey
	}
	return signer, nil
}

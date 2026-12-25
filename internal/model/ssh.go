package model

import (
	"encoding/base64"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"unicode"
)

// Credentials are transient. Never add these fields to a connection profile.
type Credentials struct {
	Password  string `json:"-"`
	SSHSecret string `json:"-"` // SSH password or optional private key passphrase
}

// SSH describes a single jump host. The private key stays at KeyPath.
type SSH struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	User        string `json:"user"`
	Auth        string `json:"auth"`
	KeyPath     string `json:"keyPath,omitempty"`
	Fingerprint string `json:"fingerprint"`
}

func (c Connection) SameSSH(other Connection) bool {
	if c.SSH == nil || other.SSH == nil {
		return c.SSH == other.SSH
	}
	return *c.SSH == *other.SSH
}

func ValidateSSHAddress(host string, port int) error {
	if len(host) > 255 || (!hostname.MatchString(host) && net.ParseIP(host) == nil) || port < 1 || port > 65535 {
		return errors.New("请输入有效的 SSH 主机和端口")
	}
	return nil
}

func (s SSH) Validate() error {
	if err := ValidateSSHAddress(s.Host, s.Port); err != nil {
		return err
	}
	if s.User == "" || len(s.User) > 255 || s.User != strings.TrimSpace(s.User) || strings.IndexFunc(s.User, unicode.IsControl) >= 0 {
		return errors.New("请输入有效的 SSH 用户名")
	}
	switch s.Auth {
	case "key":
		if !filepath.IsAbs(s.KeyPath) || len(s.KeyPath) > 4096 || strings.IndexFunc(s.KeyPath, unicode.IsControl) >= 0 {
			return errors.New("请选择本机 SSH 私钥文件或输入绝对路径")
		}
	case "password":
		if s.KeyPath != "" {
			return errors.New("使用 SSH 密码登录时请清空私钥路径")
		}
	default:
		return errors.New("请选择 SSH 私钥或密码登录")
	}
	raw, ok := strings.CutPrefix(s.Fingerprint, "SHA256:")
	if !ok || len(raw) != 43 {
		return errors.New("请核对并确认 SSH 主机的 SHA256 指纹")
	}
	digest, err := base64.RawStdEncoding.Strict().DecodeString(raw)
	if err != nil || len(digest) != 32 {
		return errors.New("请核对并确认 SSH 主机的 SHA256 指纹")
	}
	return nil
}

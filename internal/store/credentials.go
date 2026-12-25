package store

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unicode/utf8"

	"dbbridge/internal/model"
	"dbbridge/internal/vault"
)

// Bind permissions and destinations to the OS-held credentials. Preserve the
// exact v1 format for direct profiles. Old clients reject v2 before they could
// interpret the pair as a database password, even if they ignore the SSH field.
func prefix(c model.Connection) string {
	version := "v1"
	if c.SSH != nil {
		version = "v2"
	}
	b, _ := json.Marshal(c)
	return fmt.Sprintf("%s:%x:", version, sha256.Sum256(b))
}

func encodeCredentials(c model.Connection, creds model.Credentials) (string, error) {
	if c.SSH == nil {
		return prefix(c) + creds.Password, nil
	}
	pair, _ := json.Marshal([2]string{creds.Password, creds.SSHSecret})
	value := prefix(c) + string(pair)
	// go-keyring's Windows backend limits a credential blob to 2560 bytes.
	if runtime.GOOS == "windows" && len(value) > 2560 {
		return "", errors.New("数据库密码与 SSH 凭据合计过长，无法保存到 Windows 凭据管理器")
	}
	return value, nil
}

func validSecret(s string) bool {
	return len(s) <= 2048 && !strings.ContainsRune(s, 0) && utf8.ValidString(s)
}

func verify(c model.Connection, value string) (model.Credentials, error) {
	payload, ok := strings.CutPrefix(value, prefix(c))
	if !ok || payload == "" || !utf8.ValidString(payload) {
		return model.Credentials{}, errMismatch
	}
	creds := model.Credentials{Password: payload}
	if c.SSH != nil {
		// Reject null, missing or additional fields, including for key auth
		// where an explicitly empty passphrase is valid.
		var pair []*string
		if json.Unmarshal([]byte(payload), &pair) != nil || len(pair) != 2 || pair[0] == nil || pair[1] == nil {
			return model.Credentials{}, errMismatch
		}
		creds.Password, creds.SSHSecret = *pair[0], *pair[1]
		if !validSecret(creds.SSHSecret) || c.SSH.Auth == "password" && creds.SSHSecret == "" {
			return model.Credentials{}, errMismatch
		}
	}
	if creds.Password == "" || !validSecret(creds.Password) {
		return model.Credentials{}, errMismatch
	}
	return creds, nil
}

func checkInput(c model.Connection, creds model.Credentials) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if !validSecret(creds.Password) {
		return errors.New("密码不能包含空字符或超过 2048 字节")
	}
	if c.SSH != nil && !validSecret(creds.SSHSecret) {
		return errors.New("SSH 密码或私钥口令不能包含空字符或超过 2048 字节")
	}
	return nil
}

// prepareCredentials applies identical reuse rules for the desktop's test and
// save actions. Only a save needs the previous item for transaction rollback.
func (s *Store) prepareCredentials(c, old model.Connection, creds model.Credentials, saving bool) (model.Credentials, string, error) {
	if c.SSH == nil {
		creds.SSHSecret = ""
	}
	reuseDB := creds.Password == ""
	if reuseDB {
		switch {
		case old.ID == "":
			return model.Credentials{}, "", errors.New("请输入数据库密码")
		case !c.SameSSH(old):
			return model.Credentials{}, "", errors.New("更改 SSH 设置后请重新输入数据库密码")
		case !c.SameTarget(old):
			return model.Credentials{}, "", errors.New("更改主机、端口、类型、用户名或关闭 TLS 后请重新输入密码")
		}
	}
	reuseSSH := c.SSH != nil && creds.SSHSecret == "" && c.SameSSH(old)
	var previous string
	if old.ID != "" && (saving || reuseDB || reuseSSH) {
		var err error
		previous, err = s.keys.Get(old.ID)
		if err != nil && !(errors.Is(err, vault.ErrMissing) && !reuseDB) {
			return model.Credentials{}, "", err
		}
		if err == nil && (reuseDB || reuseSSH) {
			saved, err := verify(old, previous)
			if err != nil {
				return model.Credentials{}, "", err
			}
			if reuseDB {
				creds.Password = saved.Password
			}
			if reuseSSH {
				creds.SSHSecret = saved.SSHSecret
			}
		}
	}
	if c.SSH != nil && c.SSH.Auth == "password" && creds.SSHSecret == "" {
		return model.Credentials{}, "", errors.New("请输入 SSH 密码")
	}
	return creds, previous, nil
}

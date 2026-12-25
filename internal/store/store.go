// Package store persists local configuration separately from credentials.
package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dbbridge/internal/model"
	"dbbridge/internal/vault"
	"github.com/google/uuid"
	_ "github.com/ncruces/go-sqlite3/driver"
)

var (
	ErrUnavailable = errors.New("连接不存在或未开放给 AI，请在桌面端检查")
	errStorage     = errors.New("本地配置读写失败，请检查目录权限或稍后重试")
	errMismatch    = errors.New("连接信息与系统凭据不匹配，请重新输入密码并保存")
)

type Store struct {
	db   *sql.DB
	keys vault.Vault
}

func Open(dir string, keys vault.Vault) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, errStorage
	}
	path := filepath.Join(dir, "db-bridge.sqlite")
	// Precreate with owner-only permissions, even if the umask is permissive.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errStorage
	}
	if err = file.Close(); err != nil {
		return nil, errStorage
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, errStorage
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		PRAGMA busy_timeout=4000;
		PRAGMA journal_mode=WAL;
		PRAGMA trusted_schema=OFF;
		CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE IF NOT EXISTS connections (
			id TEXT PRIMARY KEY, name TEXT UNIQUE NOT NULL, profile TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS activity (
			id INTEGER PRIMARY KEY, ts TEXT NOT NULL, name TEXT NOT NULL,
			tool TEXT NOT NULL, success INTEGER NOT NULL, rows INTEGER NOT NULL,
			duration_ms INTEGER NOT NULL
		);
		CREATE TRIGGER IF NOT EXISTS limit_activity AFTER INSERT ON activity BEGIN
			DELETE FROM activity WHERE id <= NEW.id - 500;
		END;`)
	if err != nil {
		db.Close()
		return nil, errStorage
	}
	return &Store{db: db, keys: keys}, nil
}

func (s *Store) Close() error { return s.db.Close() }

type scanner interface{ Scan(...any) error }

func scanProfile(r scanner) (model.Connection, error) {
	var id, name, profile string
	var c model.Connection
	err := r.Scan(&id, &name, &profile)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrUnavailable
	}
	if err != nil || json.Unmarshal([]byte(profile), &c) != nil || id != c.ID || c.Name != name || uuid.Validate(id) != nil || c.Validate() != nil {
		return model.Connection{}, errStorage
	}
	return c, nil
}

func (s *Store) List() ([]model.Connection, error) {
	rows, err := s.db.Query("SELECT id, name, profile FROM connections ORDER BY rowid")
	if err != nil {
		return nil, errStorage
	}
	defer rows.Close()
	out := []model.Connection{}
	for rows.Next() {
		c, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if rows.Err() != nil {
		return nil, errStorage
	}
	return out, nil
}

// Bind every permission and destination to the OS-held secret. A local edit
// to the SQLite file cannot turn read-only into write or redirect a password.
func prefix(c model.Connection) string {
	b, _ := json.Marshal(c)
	return fmt.Sprintf("v1:%x:", sha256.Sum256(b))
}

func verify(c model.Connection, secret string) (string, error) {
	pw, ok := strings.CutPrefix(secret, prefix(c))
	if !ok || pw == "" {
		return "", errMismatch
	}
	return pw, nil
}

func (s *Store) Resolve(name string) (model.Connection, string, error) {
	c, err := scanProfile(s.db.QueryRow("SELECT id,name,profile FROM connections WHERE name=?", name))
	if err != nil {
		return model.Connection{}, "", err
	}
	if !c.Enabled {
		return model.Connection{}, "", ErrUnavailable
	}
	value, err := s.keys.Get(c.ID)
	if err != nil {
		return model.Connection{}, "", err
	}
	password, err := verify(c, value)
	if err != nil {
		return model.Connection{}, "", err
	}
	return c, password, nil
}

func checkInput(c model.Connection, password string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if len(password) > 2048 || strings.ContainsRune(password, 0) {
		return errors.New("密码不能包含空字符或超过 2048 字节")
	}
	return nil
}

func reuse(c, old model.Connection, secret string) (string, error) {
	if c.ID == "" {
		return "", errors.New("请输入数据库密码")
	}
	if !c.SameTarget(old) {
		return "", errors.New("更改主机、端口、类型、用户名或关闭 TLS 后请重新输入密码")
	}
	return verify(old, secret)
}

// ForTest is only called by the local management window, never over MCP.
func (s *Store) ForTest(c model.Connection, password string) (string, error) {
	if err := checkInput(c, password); err != nil {
		return "", err
	}
	if password != "" {
		return password, nil
	}
	if c.ID == "" {
		return "", errors.New("请输入数据库密码")
	}
	old, err := scanProfile(s.db.QueryRow("SELECT id,name,profile FROM connections WHERE id=?", c.ID))
	if err != nil {
		return "", err
	}
	secret, err := s.keys.Get(c.ID)
	if err != nil {
		return "", err
	}
	return reuse(c, old, secret)
}

func (s *Store) Save(c model.Connection, password string) (model.Connection, error) {
	if err := checkInput(c, password); err != nil {
		return c, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return c, errStorage
	}
	defer tx.Rollback()
	creating := c.ID == ""
	var previous string
	if creating {
		if password == "" {
			return c, errors.New("请输入数据库密码")
		}
		c.ID = uuid.NewString()
	} else {
		old, err := scanProfile(tx.QueryRow("SELECT id,name,profile FROM connections WHERE id=?", c.ID))
		if err != nil {
			return c, err
		}
		previous, err = s.keys.Get(c.ID)
		if err != nil && !(errors.Is(err, vault.ErrMissing) && password != "") {
			return c, err
		}
		if password == "" {
			password, err = reuse(c, old, previous)
			if err != nil {
				return c, err
			}
		}
	}
	var exists bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM connections WHERE name=? AND id<>?)", c.Name, c.ID).Scan(&exists); err != nil {
		return c, errStorage
	}
	if exists {
		return c, errors.New("该连接名称已存在，请换一个名称")
	}
	b, _ := json.Marshal(c)
	_, err = tx.Exec("INSERT INTO connections VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,profile=excluded.profile", c.ID, c.Name, string(b))
	if err != nil {
		return c, errStorage
	}
	if err = s.keys.Set(c.ID, prefix(c)+password); err != nil {
		return c, err
	}
	return c, s.commit(tx, c.ID, previous)
}

func (s *Store) Delete(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return errStorage
	}
	defer tx.Rollback()
	if _, err = scanProfile(tx.QueryRow("SELECT id,name,profile FROM connections WHERE id=?", id)); err != nil {
		return err
	}
	previous, err := s.keys.Get(id)
	if err != nil && !errors.Is(err, vault.ErrMissing) {
		return err
	}
	if _, err = tx.Exec("DELETE FROM connections WHERE id=?", id); err != nil {
		return errStorage
	}
	if err = s.keys.Delete(id); err != nil {
		return err
	}
	return s.commit(tx, id, previous)
}

// The keychain and SQLite cannot share a transaction. Restore the previous
// item if SQLite fails to commit. A crash between writes fails closed in verify.
func (s *Store) commit(tx *sql.Tx, id, previous string) error {
	if tx.Commit() == nil {
		return nil
	}
	var err error
	if previous != "" {
		err = s.keys.Set(id, previous)
	} else {
		err = s.keys.Delete(id)
	}
	if err != nil {
		return errors.New("系统凭据与本地配置未同步，请重新输入密码并保存")
	}
	return errStorage
}

// Record stores timing and counts, never SQL, driver errors or data.
func (s *Store) Record(name, tool string, success bool, rows int, started time.Time) error {
	_, err := s.db.Exec(`
		INSERT INTO activity(ts,name,tool,success,rows,duration_ms) VALUES(?,?,?,?,?,?);
	`, started.UTC().Format(time.RFC3339Nano), name, tool, success, rows, time.Since(started).Milliseconds())
	return err
}

func (s *Store) Activity() ([]model.Activity, error) {
	rows, err := s.db.Query("SELECT ts,name,tool,success,rows,duration_ms FROM activity ORDER BY id DESC LIMIT 100")
	if err != nil {
		return nil, errStorage
	}
	defer rows.Close()
	out := []model.Activity{}
	for rows.Next() {
		var a model.Activity
		if err = rows.Scan(&a.At, &a.Name, &a.Tool, &a.Success, &a.Rows, &a.DurationMs); err != nil {
			return nil, errStorage
		}
		out = append(out, a)
	}
	if rows.Err() != nil {
		return nil, errStorage
	}
	return out, nil
}

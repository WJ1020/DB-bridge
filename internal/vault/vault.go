// Package vault isolates OS credential APIs from the configuration repository.
package vault

import "errors"

const service = "app.dbbridge.credentials.v1"

var ErrMissing = errors.New("未找到密码，请在桌面端重新输入并保存")
var ErrLocked = errors.New("无法访问系统凭据库，请解锁钥匙串或启动系统凭据服务后重试")

type Vault interface {
	Get(id string) (string, error)
	Set(id, value string) error
	Delete(id string) error
}

type System struct{}

package server

import (
	"errors"
	"os"
)

var errReplaced = errors.New("DB Bridge 程序已更换或移动。请完全退出并重新打开启动它的 AI 应用。若在 ChatGPT 中使用 Codex，请退出并重开 ChatGPT")
var errInstallation = errors.New("无法检查 DB Bridge 程序文件，请确认安装路径并重启 AI 应用")

// A stdio client can keep an old process alive across an app replacement.
// Check the launch path before resolving any credentials. Keep the transport
// open to explain recovery, and never relaunch a replacement or replay SQL.
func installationCheck(path string) func() error {
	original, startErr := os.Stat(path)
	return func() error {
		if startErr != nil {
			return errInstallation
		}
		now, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			return errReplaced
		}
		if err != nil {
			return errInstallation
		}
		if !os.SameFile(original, now) || original.Size() != now.Size() || !original.ModTime().Equal(now.ModTime()) {
			return errReplaced
		}
		return nil
	}
}

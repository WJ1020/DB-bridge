# 构建与验证

[返回首页](../README.md) · [使用指南](guide.md)

基于 Go、[Wails 2](https://github.com/wailsapp/wails)、Vue 3、[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)、go-sql-driver/mysql、pgx 和 SQLite。桌面使用系统 WebView。依赖版本见 go.mod、go.sum 和 frontend/package-lock.json，第三方声明见 [THIRD_PARTY_NOTICES.txt](../THIRD_PARTY_NOTICES.txt)。

## 准备开发环境

使用 Go 1.26、Node.js 22 或兼容版本、npm、Python 3、Make 和 Bash。首次编译 Go 前要先构建嵌入式前端。macOS 或 Linux 桌面环境可运行以下命令。

```sh
git clone https://github.com/WJ1020/DB-bridge.git
cd DB-bridge
make check
make race
```

## 打包

根据构建环境选择 `make macos`、`make windows` 或 `make linux`。生成的应用和安装包放在 `dist/`，无需将它们提交到 Git。运行测试前无需准备数据库或模型账号。

- 构建命令按平台选择。macOS 需要 Xcode 命令行工具，生成兼容 Apple 芯片和 Intel 的通用应用、ZIP、DMG，最低系统版本 12.3。默认临时签名，未公证。可通过 `MAC_SIGN_IDENTITY` 指定签名身份。
- Windows 可交叉编译。准备 `go install github.com/tc-hib/go-winres@v0.3.3` 并把 Go bin 目录加入 PATH。输出 amd64 和 arm64 独立 ZIP，运行需要 WebView2。
- Linux 在对应架构的 Debian 12 或兼容环境构建，需要 gcc、libc6-dev、pkg-config、libgtk-3-dev、libwebkit2gtk-4.1-dev、dpkg。运行依赖 GTK 3、WebKitGTK 4.1 和可用的 Secret Service。

## 验证连接

常规测试会用临时密钥和回环地址模拟 SSH 服务器，检查主机指纹、认证、TLS 主机名和取消。下面的两个数据库集成脚本还会通过该服务器验证两种 SSH 登录方式、直连和多库访问。默认不读取个人 SSH 文件或凭据。

- `make smoke BIN="/absolute/path/to/db-bridge"` 使用临时用户目录检查实际二进制的 MCP 握手、工具清单与未授权查询拒绝。macOS 可给 `scripts/smoke.py` 额外传 `--mac-arch arm64` 或 `--mac-arch x86_64`。
- `DBBRIDGE_TEST_CODEX=1 go test -count=1 .` 在临时目录验证 Codex CLI 识别配置。可选真实凭据库测试使用随机条目并在结束时清理，运行 `DBBRIDGE_TEST_VAULT=1 go test -count=1 ./internal/vault`。
- 已安装 Qwen Code 时，可用 `make qwen-test BIN="/absolute/path/to/db-bridge"` 在临时用户目录验证客户端能否连接打包后的服务。
- MySQL 集成测试使用本机 Docker 中已有的 mysql:8.4 镜像。运行 `DBBRIDGE_TEST_VAULT=1 bash scripts/test-mysql.sh` 以覆盖凭据库和 MCP。集成测试只应连接专用临时实例。
- PostgreSQL 集成测试使用 PATH 中的 initdb、pg_ctl、psql 及 openssl。运行 `DBBRIDGE_TEST_VAULT=1 bash scripts/test-postgres.sh`，脚本会在回环地址启动独立的临时集群并在结束时清理。

## 代码结构

`frontend/src` 提供连接编辑、客户端引导与双语界面。`internal/clients` 管理允许写入的配置文件，`internal/server` 处理 MCP 协议，`internal/db` 管理驱动和 SQL 策略，`internal/tunnel` 通过 [Go SSH](https://pkg.go.dev/golang.org/x/crypto/ssh) 处理指纹核对、登录与 TCP 转发。`internal/store` 与 `internal/vault` 分别管理配置及凭据。语言与原生菜单在 `internal/i18n` 和 `internal/native` 中维护。

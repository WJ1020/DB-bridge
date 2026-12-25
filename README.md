# DB Bridge

[快速开始](#快速开始) · [English quick start](#english-quick-start) · [构建与验证](#构建与验证) · [MIT License](LICENSE)

轻量桌面数据库连接管理器，也是一个本地 MCP 服务。AI 客户端通过标准输入输出调用同一个可执行文件，DB Bridge 负责在本机连接 MySQL 或 PostgreSQL。无需在这里配置模型 API Key，也无需在公网开放端口。关闭管理窗口后，客户端仍可按需启动服务。

DB Bridge connects local MCP clients to MySQL and PostgreSQL on macOS, Windows and Linux. Database passwords stay in the system credential store. New connections are private and read-only by default.

## 快速开始

1. 把应用放在长期使用的位置，然后启动。macOS 推荐先把磁盘映像中的应用拖入「应用程序」。Windows 先完整解压。Linux 安装与架构匹配的 deb 软件包。
2. 在「数据库连接」中新建连接，填写连接名、主机、端口、数据库名、用户名和密码。建议使用独立只读账号并保持 TLS 开启。测试连接会运行 `SELECT 1`。
3. 确认要共享的连接后启用「允许 AI 访问」，保留只读并保存。新连接默认不共享，默认查询上限 500 行、超时 30 秒。
4. 打开「AI 接入」，点击「检测本地 MCP」。显示 6 个工具说明本机服务能启动。此项不会连接数据库，也不检测其他应用。
5. 按下表接入目标客户端。重启客户端或重新加载服务，开启新会话，提问「请调用 db_bridge 的 list_connections 列出已授权的数据库连接」。选定连接后再试「请在测试库用 execute_query 执行 SELECT 1」。
6. 侧栏底部可以选择跟随系统、简体中文或 English。默认跟随系统，中文系统显示简体中文，其他系统显示英文。语言选择保存在本机，macOS 应用菜单同步切换。已运行的 MCP 客户端重新加载服务后会获得新语言的工具说明。

## 让 AI 客户端调用数据库

| 客户端 | 设置方法 |
| --- | --- |
| [豆包工作](https://open.czur.com/ai/mcp/doubao) | 使用具有本机 STDIO 入口的桌面版，在「插件·技能」或「连接器」里新建自定义连接器。选 STDIO 并分别复制服务名、运行命令和参数，保存后启用。不同版本菜单可能不同。 |
| [DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/mcp/mcp-manager/README.md) | 在本机 Harness 的 MCP 管理页添加 STDIO 服务。也可使用界面生成的 YAML 片段，按下文合并。用 `mcp__db_bridge__list_connections` 验证。 |
| [千问办公 QwenWork](https://help.aliyun.com/zh/qwenwork/qw-connectors-1) | 「扩展 → 连接器 → 添加」里粘贴 JSON 配置，或选择 STDIO 逐项填写，保存并启用。 |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/developers/tools/mcp-server/) | 点击「一键接入」，确认后在用户级 `~/.qwen/settings.json` 的 `mcpServers` 下添加 `db_bridge`。用 `qwen mcp list` 检查。 |
| Codex、Cursor、Claude Desktop | 先查看配置和目标路径，再确认接入或移除。Claude Desktop 在 macOS 和 Windows 显示。 |
| 其他本机 MCP 客户端 | 选「其他 MCP 客户端」复制 JSON，或逐项填写。已有配置请仅合并 `db_bridge` 条目。 |

服务名为 `db_bridge`，命令填写界面显示的**可执行文件绝对路径**，参数只有一个 `--mcp`。命令和参数分开填写，环境变量留空。无需复制任何数据库密码。应用移动后要更新路径，可在移动前先移除旧配置，再从新位置重新接入。自动接入遇到同名冲突、格式不支持或符号链接会停止，保留原配置。

DeepSeek Harness 提供两种方式，任选其一。若使用 YAML，将列表项追加到当前 profile 的 `cordis.patch.yml`，空列表 `[]` 可直接替换。桌面版通常位于 `~/.dsh/profiles/desktop/`，自定义 `DSH_HOME` 时以实际目录为准。保留其他条目，避免重复添加。启用后重启 Harness。参考[配置示例](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/mcp/mcp-manager/README.md#declaring-a-server-as-its-own-row)。

**适用范围**　客户端须能在这台电脑和同一系统账号下启动本机进程，并访问同一配置目录和系统凭据库。仅提供远程 URL 的入口、普通云端网页聊天或移动端不能直接启动这个本地服务。DB Bridge 不包含 HTTP 转发或公网隧道。

## 权限及数据流

- macOS 使用 Keychain，Windows 使用凭据管理器，Linux 使用当前会话的 Secret Service。系统凭据库不可用时操作会失败。数据库密码不会写入客户端配置、操作记录或 SQLite。升级本地临时签名的版本后，macOS 可能重新询问钥匙串访问权限。
- 本地配置保留主机、端口、库名、账号、权限与偏好。文件为 `DB Bridge/db-bridge.sqlite`，位于 macOS 的 `~/Library/Application Support`、Windows 的 `%APPDATA%` 或 Linux 的 `$XDG_CONFIG_HOME`（默认 `~/.config`）。操作记录保留最近 500 条，界面列出最新 100 条，包含时间、连接名、操作、行数、耗时与成败，不记录 SQL 和结果内容。
- **所有可在该用户环境下启动服务的客户端共享同一批已开放连接**。客户端配置只负责启动服务。撤销访问请在「数据库连接」中关闭 AI 访问并保存，后续调用会重新检查授权。已发出的请求及已交付的数据不受影响。
- 查询结果目前**不脱敏**。客户端可能将内容发给模型服务或保存到会话记录。仅开放适合共享的数据库和字段，优先使用权限受限的视图与专用只读账号。数据库账号的权限决定可见库、表、函数和视图范围，默认库名不会限制跨库读取。
- 只读模式对允许的查询使用数据库只读事务。只接受受限单条 SQL，支持 SELECT、只读 WITH 和执行计划，注释、变量、多语句、DDL 等会被拒绝。显式打开读写并确认后，还允许 INSERT、UPDATE、DELETE。**写操作立即提交，应用不会逐条确认**。返回行数上限无法限制写入影响行数。结果未知时先核实数据库状态，避免自动重试。
- TLS 开启时验证证书链与主机名。私有 CA 应事先加入本机可信证书。关闭 TLS 会失去传输保护。服务端账号权限仍是最终边界。
- 卸载前，可先在客户端移除服务配置，再在 DB Bridge 内删除连接，从系统凭据库一并移除密码。

## MCP 工具

| 名称 | 用途 |
| --- | --- |
| `list_connections` | 返回已开放的连接名、数据库类型、库名和使用限制 |
| `list_databases` | 列出账号可见的数据库 |
| `list_tables` | 列出表和视图，PostgreSQL 默认使用 public，MySQL 默认使用配置的数据库 |
| `describe_table` | 获取指定表的列名、类型、默认值和可空性 |
| `execute_query` | 执行受限单条语句，使用结果前检查 `truncated` |
| `explain_query` | 查看查询计划，传入原查询，无需自行加 EXPLAIN |

每个服务进程最多并发执行 4 个数据库请求。单条 SQL 最长 100 KiB。配置的行数可选 1 至 5000，超时可选 1 至 120 秒，返回列名和行数据预算约 1 MiB。

## English quick start

DB Bridge manages MySQL and PostgreSQL profiles and runs a local MCP server over stdio. Place the app in a stable location before configuring any clients. Choose **English**, **简体中文**, or **System default** in the sidebar. The default follows the system language.

Create a profile with a dedicated read-only account, test it, allow AI access and save. Open **AI clients** and run **Test local MCP**. This checks the six local tools without contacting a database. Choose Doubao Work, DeepSeek Harness or QwenWork for setup instructions, or review and confirm registration for Qwen Code, Codex, Cursor or Claude Desktop. Restart the client and ask it to call `list_connections`, then run `SELECT 1` on the selected profile.

The service name is `db_bridge`. Use the absolute executable path displayed by the app and the single argument `--mcp`. A local stdio-capable host is required. Cloud chat pages that accept only remote endpoints cannot launch this executable. No model API key is required in DB Bridge.

Passwords stay in the OS credential store. Other connection details and activity metadata are stored locally. **All local clients running the service as this user share enabled profiles**. Results are unmasked and may be sent to the AI provider. Limit access with database grants. Explicitly enabling writes allows immediate INSERT, UPDATE and DELETE without individual confirmation. Turn off AI access on the profile to revoke subsequent calls.

## 构建与验证

基于 Go、[Wails 2](https://github.com/wailsapp/wails)、Vue 3、[MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)、go-sql-driver/mysql、pgx 和 SQLite。桌面使用系统 WebView。依赖版本见 go.mod、go.sum 和 frontend/package-lock.json，第三方声明见 THIRD_PARTY_NOTICES.txt。

使用 Go 1.26、Node.js 22 或兼容版本、npm、Python 3、Make 和 Bash。首次编译 Go 前要先构建嵌入式前端。macOS 或 Linux 桌面环境可运行以下命令。

```sh
git clone https://github.com/WJ1020/DB-bridge.git
cd DB-bridge
make check
make race
```

根据构建环境选择 `make macos`、`make windows` 或 `make linux`。生成的应用和安装包放在 `dist/`，无需将它们提交到 Git。运行测试前无需准备数据库或模型账号。

- 构建命令按平台选择。macOS 需要 Xcode 命令行工具，生成兼容 Apple 芯片和 Intel 的通用应用、ZIP、DMG，最低系统版本 12.3。默认临时签名，未公证。可通过 `MAC_SIGN_IDENTITY` 指定签名身份。
- Windows 可交叉编译。准备 `go install github.com/tc-hib/go-winres@v0.3.3` 并把 Go bin 目录加入 PATH。输出 amd64 和 arm64 独立 ZIP，运行需要 WebView2。
- Linux 在对应架构的 Debian 12 或兼容环境构建，需要 gcc、libc6-dev、pkg-config、libgtk-3-dev、libwebkit2gtk-4.1-dev、dpkg。运行依赖 GTK 3、WebKitGTK 4.1 和可用的 Secret Service。
- `make smoke BIN="/absolute/path/to/db-bridge"` 使用临时用户目录检查实际二进制的 MCP 握手、工具清单与未授权查询拒绝。macOS 可给 `scripts/smoke.py` 额外传 `--mac-arch arm64` 或 `--mac-arch x86_64`。
- `DBBRIDGE_TEST_CODEX=1 go test -count=1 .` 在临时目录验证 Codex CLI 识别配置。可选真实凭据库测试使用随机条目并在结束时清理，运行 `DBBRIDGE_TEST_VAULT=1 go test -count=1 ./internal/vault`。
- MySQL 集成测试使用本机 Docker 中已有的 mysql:8.4 镜像。运行 `DBBRIDGE_TEST_VAULT=1 bash scripts/test-mysql.sh` 以覆盖凭据库和 MCP。集成测试只应连接专用临时实例。
- PostgreSQL 集成测试使用 PATH 中的 initdb、pg_ctl 及 openssl。运行 `DBBRIDGE_TEST_VAULT=1 bash scripts/test-postgres.sh`，脚本会在回环地址启动独立的临时集群并在结束时清理。

`frontend/src` 提供连接编辑、客户端引导与双语界面。`internal/clients` 管理允许写入的配置文件，`internal/server` 处理 MCP 协议，`internal/db` 管理驱动和 SQL 策略，`internal/store` 与 `internal/vault` 分别管理配置及凭据。语言与原生菜单在 `internal/i18n` 和 `internal/native` 中维护。

## 许可证 · License

DB Bridge 采用 [MIT 许可证](LICENSE)。第三方依赖沿用各自的许可证，详见 [第三方声明](THIRD_PARTY_NOTICES.txt)。

DB Bridge is licensed under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY_NOTICES.txt) for dependency licenses.

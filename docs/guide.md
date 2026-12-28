# 使用指南

[返回首页](../README.md) · [Mac 安装](#在-mac-上安装) · [快速开始](#快速开始) · [SSH 隧道](#通过-ssh-连接内网数据库) · [客户端接入](#让-ai-客户端调用数据库) · [权限及数据流](#权限及数据流) · [MCP 工具](#mcp-工具)

## 在 Mac 上安装

需要 macOS 12.3 或更高版本。Apple 芯片和 Intel 机型使用同一个安装包。

1. 在 [GitHub 发布页](https://github.com/WJ1020/DB-bridge/releases/tag/v0.2.0) 下载 [DB-Bridge-macOS-universal.dmg](https://github.com/WJ1020/DB-bridge/releases/download/v0.2.0/DB-Bridge-macOS-universal.dmg) 和 [SHA256SUMS](https://github.com/WJ1020/DB-bridge/releases/download/v0.2.0/SHA256SUMS)。页面中的 Source code 压缩包供自行编译使用。
2. 如果两个文件都保存在「下载」文件夹且未改名，打开终端执行下面的命令。预期输出为 `DB-Bridge-macOS-universal.dmg: OK`。若校验不符，请停止安装并核对下载来源。

   ```sh
   cd ~/Downloads && shasum -a 256 -c SHA256SUMS
   ```

3. 双击 DMG，把 **DB Bridge 拖到 Applications（应用程序）**。复制完成后推出磁盘映像，从「应用程序」打开 DB Bridge。请在移动完成后再配置 AI 客户端，避免客户端保存临时挂载路径。

### 首次打开遇到提示

此版本使用临时签名，没有 Apple Developer ID 签名，也未经过 Apple 公证。校验值仅用于确认文件与发布的版本一致。如果你已经核实来源并信任该版本，首次启动遇到「无法验证开发者」之类的提示，可按 [Apple 的说明](https://support.apple.com/zh-cn/102445) 单独批准此应用。

- macOS 13 及以上，在「系统设置 → 隐私与安全性」中找到 DB Bridge，点「仍要打开」并确认。
- macOS 12，在「系统偏好设置 → 安全性与隐私 → 通用」中查找同一选项。

遇到文件损坏或恶意软件警告时请停止安装。无需关闭系统安全检查。不希望手动批准时，可先审阅代码，再[自行构建](build.md)。

### 升级后桌面能连，AI 却提示钥匙串错误

AI 客户端会在后台启动独立的 DB Bridge 进程。替换应用文件后，旧进程可能仍在运行。只关闭窗口或新建对话，有时会继续使用原来的后台服务。

1. 等正在执行的任务结束。完全退出启动 MCP 的应用。在 ChatGPT 内使用 Codex 时，请选中 **ChatGPT** 并按 **⌘Q**。独立客户端请退出相应应用，命令行用户请结束旧会话。
2. 从「应用程序」打开新版 DB Bridge。直接在**连接列表**点「测试」，验证能否使用已保存的凭据。在编辑窗口重新输入密码测试，可能不会读取原来的钥匙串条目。
3. 重新打开 AI 应用，确认接入配置指向同一份 DB Bridge。先让 AI 列出连接，再选一个已授权的测试库运行 `SELECT 1`。仅「检测本地 MCP」或列出连接不能验证钥匙串读取。

如有系统授权提示，请核对应用身份和来源，参阅 [Apple 钥匙串授权说明](https://support.apple.com/zh-cn/guide/mac-help/kychn002/mac)。请保留原连接，不要把密码或私钥粘贴到聊天里。

## 快速开始

1. 从「应用程序」启动 DB Bridge。Windows 和 Linux 用户可先[从源码构建应用](build.md)，再解压 Windows 压缩包或安装对应架构的 Linux deb 包。
2. 在「数据库连接」中新建连接，填写连接名、主机、端口、用户名和密码。数据库名可选。建议使用独立只读账号并保持 TLS 开启。
3. 确认要共享的连接后启用「允许 AI 访问」，保留只读并保存。新连接默认不共享，默认查询上限 500 行、超时 30 秒。
4. 打开「AI 接入」，点击「检测本地 MCP」。显示 6 个工具说明本机服务能启动。此项不会连接数据库，也不检测其他应用。
5. 按下表接入目标客户端。重启客户端或重新加载服务，开启新会话，提问「请调用 db_bridge 的 list_connections 列出已授权的数据库连接」。选定连接后再试「请在测试库用 execute_query 执行 SELECT 1」。
6. 侧栏底部可以选择跟随系统、简体中文或 English。默认跟随系统，中文系统显示简体中文，其他系统显示英文。语言选择保存在本机，macOS 应用菜单同步切换。已运行的 MCP 客户端重新加载服务后会获得新语言的工具说明。

### 查看项目与反馈异常

侧栏底部的「查看详情」会在默认浏览器打开 [GitHub 项目介绍](https://github.com/WJ1020/DB-bridge/blob/main/README.md)。「反馈异常」会打开 [新建 Issue 页面](https://github.com/WJ1020/DB-bridge/issues/new)，由你填写并决定是否提交。应用不会自动附上日志或连接信息。

Issue 对外公开。建议只提供应用版本、操作系统、复现步骤和去除敏感内容后的错误提示。请勿粘贴连接地址、密码、私钥或业务数据。

## 通过 SSH 连接内网数据库

如果平时需要先登录一台服务器，再从那台服务器访问数据库，就为这条连接打开 **SSH 隧道**。可以同时保留其他直连配置。无需手动运行 SSH 命令，也无需在本机额外开放端口。

```text
AI 客户端 → 本机 DB Bridge ┬─ 直连 ───────────→ 可直达的数据库
                          └─ SSH → 跳板机 ──→ 内网数据库
```

例如，你用本机私钥登录 `jump.example.org`，再访问内网数据库。在「数据库连接」里新建或编辑一条连接，按以下步骤填写。

1. **先配置 SSH**。开启「SSH 隧道」，填写 SSH 跳板机地址和端口（通常为 `22`）。点「获取指纹」，通过可信渠道与管理员核对服务器的 SHA256 主机指纹，一致后点「已核对，信任并使用」。也可直接填入已核实的指纹。这里核对的是服务器身份，和个人登录密钥不同。
2. **选择登录方式**。填写登录服务器的用户名。默认选「本机私钥」，点「选择文件」选中本机的私钥文件（如 `id_ed25519` 或 `.pem`，不要选 `.pub`）。私钥有口令时再填「私钥口令」。用密码登录时，切换到「密码」并填 SSH 密码。
3. **再配置数据库**。填从跳板机能访问的数据库地址及数据库自己的账号、密码。地址示例如下。启用数据库 TLS 时，主机名或 IP 还需要与数据库证书匹配。

   | 部署位置 | 数据库主机 | 端口示例 |
   | --- | --- | --- |
   | MySQL 和 SSH 在同一台服务器，MySQL 监听本机 TCP | `127.0.0.1` | `3306` |
   | PostgreSQL 在另一台内网服务器 | `pg.internal.example.org` | `5432` |

4. **测试并保存**。点「测试连接」。通过后按需开启「允许 AI 访问」，保留只读并保存。AI 仍按连接名称调用，例如「用订单测试库执行 SELECT 1」。从旧版升级后，请重启 AI 客户端以加载新版服务。

私钥保留在原文件中，应用只把文件路径、跳板机地址、用户名和核实过的指纹写入本地配置。数据库密码、SSH 密码或私钥口令保存在系统凭据库。移动私钥后请重新选择。变更 SSH 配置后需要重新输入数据库密码及适用的 SSH 凭据。

每次请求按需建立一条到固定数据库目标的 SSH 隧道，请求结束即关闭。SSH 连接失败时不会改走直连。SSH 保护本机到跳板机的通信，建议同时启用数据库 TLS，保护从跳板机到数据库的链路。

**排查连接失败**

- 指纹不一致时先停止，向管理员确认是否更换过服务器主机密钥。
- SSH 登录成功但转发失败时，核对服务器能否访问目标主机和端口，以及 SSH 账号是否允许向该目标进行 [TCP 转发](https://man.openbsd.org/sshd_config#AllowTcpForwarding)。
- 目前支持一台跳板机和本机私钥文件或密码。仅凭 `~/.ssh/config` 别名、依赖交互验证码或需要多级跳转的连接暂不支持。

## 一个连接访问多个数据库

在同一台服务器上使用同一个账号时，只需保存一个连接。连接的读写权限对所选的所有库生效。

| 数据库名填写方式 | AI 如何选库 |
| --- | --- |
| `sales` | 默认使用 `sales`，原有单库调用无需修改 |
| `sales, reports` | 在这两个库中明确选择一个 |
| 留空 | 从账号可访问的库中明确选择一个。账号以后新增权限的库也在范围内 |

支持中英文逗号，最多指定 128 个不同的库名。名称本身包含逗号时用英文双引号包裹，例如 `"sales,2025", reports`。测试连接会为每个指定库执行 `SELECT 1`。留空时测试登录和列库能力，不会逐个查询所有库。

多库或留空时，先调用 `list_databases`，再向查表、查看字段、查询或执行计划工具传入 `database`。例如，调用 `execute_query` 时可以传入以下参数。

```json
{
  "connection": "订单测试库",
  "database": "sales",
  "sql": "SELECT 1"
}
```

每次请求独立选库。MySQL 的 `schema` 与库名相同。PostgreSQL 的 `schema` 是库内的模式，默认使用 `public`。PostgreSQL 留空时会先尝试连接 `postgres` 列库，遇到库不存在或缺少 CONNECT 权限时再尝试与用户名同名的库和 `template1`。如果这些库都无法进入，可以向 `list_databases` 传入可用的 `database` 作为入口，或直接在桌面端填写已知库名。

升级后请重启 AI 客户端，以便加载新的工具参数。现有单库连接会保留原库名和凭据。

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

**适用范围**　客户端须能在这台电脑和同一系统账号下启动本机进程，并访问同一配置目录和系统凭据库。仅提供远程 URL 的入口、普通云端网页聊天或移动端不能直接启动这个本地服务。SSH 隧道只用于访问数据库，MCP 服务仍限本机 stdio。

## 权限及数据流

- macOS 使用 Keychain，Windows 使用凭据管理器，Linux 使用当前会话的 Secret Service。系统凭据库不可用时操作会失败。数据库密码不会写入客户端配置、操作记录或 SQLite。升级本地临时签名的版本后，macOS 可能重新询问钥匙串访问权限。
- 本地配置保留主机、端口、库名、账号、权限与偏好。文件为 `DB Bridge/db-bridge.sqlite`，位于 macOS 的 `~/Library/Application Support`、Windows 的 `%APPDATA%` 或 Linux 的 `$XDG_CONFIG_HOME`（默认 `~/.config`）。操作记录保留最近 500 条，界面列出最新 100 条，包含时间、连接名、操作、行数、耗时与成败，不记录 SQL 和结果内容。
- **所有可在该用户环境下启动服务的客户端共享同一批已开放连接**。客户端配置只负责启动服务。撤销访问请在「数据库连接」中关闭 AI 访问并保存，后续调用会重新检查授权。已发出的请求及已交付的数据不受影响。
- 查询结果目前**不脱敏**。客户端可能将内容发给模型服务或保存到会话记录。仅开放适合共享的数据库和字段，优先使用权限受限的视图与专用只读账号。DB Bridge 会限制选库和列库，并检查 MySQL 中显式跨库引用。视图、存储函数等仍可能间接访问其他库。需要严格隔离时，请在数据库端限制账号权限。
- 只读模式对允许的查询使用数据库只读事务。只接受受限单条 SQL，支持 SELECT、只读 WITH 和执行计划，注释、变量、多语句、DDL 等会被拒绝。显式打开读写并确认后，还允许 INSERT、UPDATE、DELETE。**写操作立即提交，应用不会逐条确认**。返回行数上限无法限制写入影响行数。结果未知时先核实数据库状态，避免自动重试。
- TLS 开启时验证证书链与主机名。私有 CA 应事先加入本机可信证书。关闭 TLS 会失去传输保护。服务端账号权限仍是最终边界。
- 卸载前，可先在客户端移除服务配置，再在 DB Bridge 内删除连接，从系统凭据库一并移除密码。

## MCP 工具

| 名称 | 用途 |
| --- | --- |
| `list_connections` | 返回已开放的连接名、数据库类型、库名和使用限制 |
| `list_databases` | 列出配置范围内账号可见的数据库 |
| `list_tables` | 列出目标库的表和视图，PostgreSQL 默认使用 public 模式 |
| `describe_table` | 获取指定表的列名、类型、默认值和可空性 |
| `execute_query` | 执行受限单条语句，使用结果前检查 `truncated` |
| `explain_query` | 查看查询计划，传入原查询，无需自行加 EXPLAIN |

每个服务进程最多并发执行 4 个数据库请求。单条 SQL 最长 100 KiB。配置的行数可选 1 至 5000，超时可选 1 至 120 秒，返回列名和行数据预算约 1 MiB。

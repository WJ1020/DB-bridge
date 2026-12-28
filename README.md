# DB Bridge

**让 AI 直接查询 MySQL 和 PostgreSQL，无需把数据库密码发给 AI。**

**[下载 Mac 版 · 通用 DMG](https://github.com/WJ1020/DB-bridge/releases/download/v0.2.1/DB-Bridge-macOS-universal.dmg)**　｜　[项目官网](https://wj1020.github.io/DB-bridge/) · [安装说明](docs/guide.md#在-mac-上安装) · [使用指南](docs/guide.md) · [从源码构建](docs/build.md) · [English](docs/english.md) · [MIT](LICENSE)

适用于 macOS 12.3 及以上，支持 Apple 芯片和 Intel。此版本未经 Apple 公证，请先[核对来源和校验值](docs/guide.md#在-mac-上安装)。Windows 和 Linux 可从源码构建。

![AI 客户端通过本机 MCP 请求查库。DB Bridge 检查权限，用系统凭据库中的密码连接数据库，将查询结果返回给客户端。](docs/how-it-works.svg)

## 解决什么问题

| 常见问题 | DB Bridge 的做法 |
| --- | --- |
| 在聊天窗口和数据库工具之间反复复制表结构、SQL 和结果 | AI 直接查看表结构、执行查询并分析结果 |
| 多个 AI 工具各配一次数据库，改密码时容易漏掉 | 多个客户端复用同一份连接配置，换密码只需改一处 |
| 每次查内网库都要先登录服务器 | 为该连接开启 [SSH 隧道](docs/guide.md#通过-ssh-连接内网数据库)，选择本机私钥或密码。其他连接仍可直连 |
| 只想临时开放测试库，又担心 AI 误改数据 | 新连接默认不共享。开启共享时默认只读，随时可以撤回授权 |

## 第一次使用

1. 打开 DMG，把 **DB Bridge 拖进「应用程序」**，推出磁盘映像，再从「应用程序」启动。
2. 在「数据库连接」里新建连接，填写主机、端口和账号密码。[数据库名](docs/guide.md#一个连接访问多个数据库)可填一个、用逗号分隔多个，或留空使用账号有权访问的全部库。
3. 需要跳板机时，打开「SSH 隧道」，核对服务器指纹并选择登录方式。测试通过后，打开「允许 AI 访问」，保留只读并保存。
4. 在「AI 接入」中点击「检测本地 MCP」，确认发现 6 个工具。按[客户端指南](docs/guide.md#让-ai-客户端调用数据库)完成接入，重启 AI 客户端后新开对话。

> 请调用 db_bridge 的 list_connections，列出我已授权的连接。先不要查询业务数据。

客户端需要支持本机 MCP（stdio）。DB Bridge 无需模型 API Key，也无需开放公网端口。

> [!IMPORTANT]
> 同一系统账号下的本机客户端共享已授权的连接。**查询结果不脱敏**，客户端可能将结果发给模型服务。建议使用专用只读账号。[了解权限和数据流](docs/guide.md#权限及数据流)

[支持的客户端](docs/guide.md#让-ai-客户端调用数据库) · [MCP 工具清单](docs/guide.md#mcp-工具) · [第三方声明](THIRD_PARTY_NOTICES.txt)

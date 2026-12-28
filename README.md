<h1 align="center"><img src="site/assets/logo.svg" width="36" height="36" alt=""> DB Bridge</h1>

<p align="center">
  <strong>让 AI 查询 MySQL 和 PostgreSQL，密码留在本机。</strong><br>
  在桌面端配置一次，Codex、Cursor 和其他本机 MCP 客户端就能共用已授权的连接。
</p>

<p align="center">
  <a href="https://github.com/WJ1020/DB-bridge/releases/latest/download/DB-Bridge-macOS-universal.dmg"><strong>下载 Mac 版</strong></a>　·　
  <a href="https://wj1020.github.io/DB-bridge/#preview">交互演示</a>　·　
  <a href="docs/guide.md">使用指南</a>　·　
  <a href="https://github.com/WJ1020/DB-bridge/releases/latest">最新版本</a>　·　
  <a href="docs/english.md">English</a>
</p>

<p align="center">
  <a href="https://wj1020.github.io/DB-bridge/"><img src="docs/media/connections-zh.jpg" width="830" alt="DB Bridge 连接管理示例。订单中心通过 SSH 只读开放，本地开发库没有授权给 AI。"></a>
</p>

<p align="center">
  <sub>界面使用虚构数据　·　<a href="docs/media/tour.gif">看 12 秒演示</a>　·　<a href="https://wj1020.github.io/DB-bridge/">项目官网</a>　·　<a href="LICENSE">MIT 开源</a></sub>
</p>

Mac 通用安装包支持 macOS 12.3 及以上的 Apple 芯片和 Intel 机型。**当前版本未经 Apple 公证**，请先[核对来源和校验值](docs/guide.md#在-mac-上安装)。Windows 和 Linux 可[从源码构建](docs/build.md)。

## 让 AI 帮你查一次订单

> 用「订单中心」测试库，先查看 orders 表的字段，再按状态统计昨天的订单数量。只返回各状态的总数。

DB Bridge 在本机运行 MCP 服务。AI 客户端可以查看表结构、执行查询、分析执行计划。你不用来回复制建表语句和结果，也不用把数据库密码写进聊天或客户端配置。DB Bridge 无需模型 API Key。

| 你想做什么 | 在 DB Bridge 里怎么做 |
| --- | --- |
| 从多个 AI 客户端访问同一个库 | 保存一次连接，换密码时也只改一处 |
| 先登录服务器，再查内网数据库 | 开启 [SSH 隧道](docs/guide.md#通过-ssh-连接内网数据库)，验证主机指纹后使用本地私钥或密码 |
| 只开放部分库 | [指定一个或多个库名](docs/guide.md#一个连接访问多个数据库)，例如 `sales, reports`。**留空会包含账号能访问的全部库，包括未来新增授权** |
| 控制 AI 的操作范围 | 新连接默认不共享。启用时默认只读，可以随时关闭后续访问 |
| 核对最近一次调用 | 「操作记录」列出连接名、操作、行数、耗时和结果状态，不记录 SQL 原文和结果内容 |

![本机 AI 客户端发起请求，DB Bridge 检查授权、从系统凭据库读取密码并访问数据库，将结果返回客户端。](docs/how-it-works.svg)

> [!IMPORTANT]
> 同一系统账号下能启动服务的客户端共享已开放的连接。**查询结果不脱敏**，客户端可能把结果发给模型服务。请先用专用只读账号和测试库。主动启用读写后，允许的写操作会立即提交，不会逐条确认。[权限和数据流](docs/guide.md#权限及数据流)

## 第一次接入

1. **安装应用**。核验安装包后打开 DMG，把 DB Bridge 拖进「应用程序」，推出磁盘映像后从「应用程序」启动。
2. **授权测试库**。在「数据库连接」中填写地址、测试库名和账号密码。需要跳板机时配置 SSH。测试通过后开启「允许 AI 访问」，保留只读并保存。
3. **连接客户端**。在「AI 接入」中点「检测本地 MCP」。发现 6 个工具表示服务能启动，这一步还没有连接数据库。按下表完成配置，重启客户端并新开对话。

| 本机客户端 | [接入方式](docs/guide.md#让-ai-客户端调用数据库) |
| --- | --- |
| Codex、Cursor、Qwen Code、Claude Desktop（仅 macOS 和 Windows） | 在应用中核对目标配置后确认接入 |
| 豆包工作、DeepSeek Harness、千问办公、其他支持本机 stdio 的客户端 | 按对应指南手动配置。仅接受远程服务地址的网页聊天无法直接接入 |

先查看已开放的连接。

```text
请调用 db_bridge 的 list_connections，列出我已授权的连接。先不要查询业务数据。
```

再用返回的测试连接名替换下面的「订单中心」，验证账号能否连上目标库。

```text
请用「订单中心」在我授权的测试库执行 SELECT 1。如果有多个库，先列出库名让我选择。
```

[6 个 MCP 工具](docs/guide.md#mcp-工具) · [升级后 AI 提示钥匙串错误](docs/guide.md#升级后桌面能连ai-却提示钥匙串错误) · [安装与升级](docs/guide.md#在-mac-上安装)

## 反馈与贡献

[报告问题](https://github.com/WJ1020/DB-bridge/issues/new?template=bug_report.yml) · [功能建议](https://github.com/WJ1020/DB-bridge/issues/new?template=feature_request.yml) · [贡献指南](CONTRIBUTING.md) · [第三方声明](THIRD_PARTY_NOTICES.txt)

Issue 内容公开可见。请用虚构数据复现，隐去主机地址、账号、密码、私钥和业务数据。

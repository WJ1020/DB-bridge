# DB Bridge

**让 AI 直接查询 MySQL 和 PostgreSQL，无需把数据库密码发给 AI。**

macOS · Windows · Linux　｜　[使用指南](docs/guide.md) · [从源码构建](docs/build.md) · [English](docs/english.md) · [MIT](LICENSE)

![AI 客户端通过本机 MCP 请求查库。DB Bridge 检查权限，用系统凭据库中的密码连接数据库，将查询结果返回给客户端。](docs/how-it-works.svg)

## 解决什么问题

| 常见问题 | DB Bridge 的做法 |
| --- | --- |
| 在聊天窗口和数据库工具之间反复复制表结构、SQL 和结果 | AI 直接查看表结构、执行查询并分析结果 |
| 多个 AI 工具各配一次数据库，改密码时容易漏掉 | 多个客户端复用同一份连接配置，换密码只需改一处 |
| 只想临时开放测试库，又担心 AI 误改数据 | 新连接默认不共享。开启共享时默认只读，随时可以撤回授权 |

## 第一次使用

1. [构建并启动 DB Bridge](docs/build.md)，新建连接「订单测试库」。[数据库名](docs/guide.md#一个连接访问多个数据库)可填一个、用逗号分隔多个，或留空使用账号有权访问的全部库。
2. 测试通过后，打开「允许 AI 访问」，保留只读并保存。
3. 在「AI 接入」中[配置你的客户端](docs/guide.md#让-ai-客户端调用数据库)，然后在 AI 对话里试试这句话。

> 请用「订单测试库」连接查看 `sales` 库的 `orders` 表，按状态统计昨天的订单数。只返回各状态的数量，不要订单明细。

客户端需要支持本机 MCP（stdio）。DB Bridge 无需模型 API Key，也无需开放公网端口。

> [!IMPORTANT]
> 同一系统账号下的本机客户端共享已授权的连接。**查询结果不脱敏**，客户端可能将结果发给模型服务。建议使用专用只读账号。[了解权限和数据流](docs/guide.md#权限及数据流)

[支持的客户端](docs/guide.md#让-ai-客户端调用数据库) · [MCP 工具清单](docs/guide.md#mcp-工具) · [第三方声明](THIRD_PARTY_NOTICES.txt)

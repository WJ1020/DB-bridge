# 参与 DB Bridge

[English](#contributing) · [使用指南](docs/guide.md) · [从源码构建](docs/build.md)

## 反馈使用体验

先[搜索已有讨论](https://github.com/WJ1020/DB-bridge/issues?q=is%3Aissue)。如果遇到相同问题，可以在原 Issue 中补充复现条件。

- [报告问题](https://github.com/WJ1020/DB-bridge/issues/new?template=bug_report.yml)时，请说明出错的步骤。例如，应用能测试连接，但 AI 客户端调用 `SELECT 1` 时失败。
- [提出建议](https://github.com/WJ1020/DB-bridge/issues/new?template=feature_request.yml)时，请描述你想完成的任务、当前做法和困难。欢迎分享不同客户端的接入体验。

**Issue、PR 及附件均公开可见。** 请用虚构数据替换主机名、账号、文件路径、连接名和查询结果。不要上传凭据、私钥、真实配置文件或数据库备份。

## 值得参与的方向

| 方向 | 如何开始 |
| --- | --- |
| 客户端兼容性 | 使用测试库验证 [MCP 接入步骤](docs/guide.md#让-ai-客户端调用数据库)，记录客户端版本及菜单差异 |
| 跨平台体验 | 在你的系统和 CPU 架构下验证[构建步骤](docs/build.md)，注明系统版本与芯片类型 |
| 中英文体验 | 对照中英文界面、文档和提示，提供可复现的翻译或排版问题 |
| 使用场景 | 用虚构表结构说明一次真实工作流，明确哪些数据能交给 AI |

## 提交修改

1. 从 `main` 创建分支。每个 PR 尽量只解决一个问题。
2. 文档改动请检查链接和中英文说明。只改文档时，无需搭建数据库。
3. 代码改动请按[构建指南](docs/build.md)准备环境，运行 `make check`。涉及数据库行为时，优先用隔离的测试库验证。
4. 在 PR 里说明解决的问题、测试结果和未验证的平台。界面变化可以附使用虚构数据的截图。

分享项目时可使用[项目封面](docs/media/db-bridge.jpg)和[界面演示](docs/media/tour.gif)。

## Contributing

Search [existing issues](https://github.com/WJ1020/DB-bridge/issues?q=is%3Aissue) first. You can [report a bug](https://github.com/WJ1020/DB-bridge/issues/new?template=bug_report.yml) or [suggest an improvement](https://github.com/WJ1020/DB-bridge/issues/new?template=feature_request.yml) in English or Chinese.

Public posts and attachments must omit credentials, keys, real hosts, local paths and business data. Reproduce issues with fictional examples. Mention the app version, platform, client and the step that failed.

Useful contributions include checking client setup instructions, testing builds on another architecture, improving translations and documenting workflows with sample data.

Branch from `main` and keep each change focused. Check documentation links and both languages. For code changes, follow the [build instructions](docs/english.md#build-from-source) and run `make check`. Use an isolated database for integration tests. Explain what changed, how you checked it and any platforms you could not test.

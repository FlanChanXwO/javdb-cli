# 参与 javdb-cli 开发

[English](CONTRIBUTING.md)

感谢你帮助改进 `javdb-cli`。我们欢迎聚焦的 bug report、文档修复、测试和边界清晰的功能。

## 用 AI Agent 开发

在仓库里启动编程助手，告诉它你观察到的现象、希望得到的结果和允许的操作。例如：

> 先读 AGENTS.md，按任务使用 .agents/skills 下的技能。在独立 worktree 中检查 `javdb search --help`，给 `--ndjson` 补一条能直接传给 `detail` 的示例。保持输出格式不变。用离线测试验证，给我看 diff 和结果，先别提交。

提交前亲自检查改动和验证结果。用合成数据复现问题，别把账号文件、令牌或私有链接贴进对话或 PR。

## 手动开发

使用 `go.mod` 指定的 Go 版本，遵循 Google Go Style，运行 `gofmt` 和受影响包的 `go test`。沿用现有依赖，保持 CLI、SDK 和本地数据兼容。新增提交测试限主路径集成测试和 SDK Example。

## 提交与 PR

一个 PR 解决一个问题，目标分支为 `main`。提交、PR 标题和 squash 消息使用 `type(scope): 中文摘要`，例如 `docs(cli): 补充批量查询示例`。按模板说明变化、验证结果和风险。破坏性变更加 `!`，并单列 `BREAKING CHANGE: 影响及迁移方式`。

[MIT](LICENSE)

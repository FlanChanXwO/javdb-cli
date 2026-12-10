---
name: javdb-cli-pr
description: 准备或更新 javdb-cli PR 的标题、正文、提交格式和当前 head 验证证据时读取。
---

# 准备与更新 PR

确认仓库、base/head、当前差异和授权。先按[测试技能](../javdb-cli-test/SKILL.md)和[审查技能](../javdb-cli-review/SKILL.md)核对结果，读取目标 base 的实际 PR 模板与[贡献指南](../../../CONTRIBUTING.zh-CN.md)。

标题使用 `type(scope): 中文摘要`；破坏性变更加 `!`，正文的兼容段独立写 `BREAKING CHANGE: 影响及迁移方式`。提交消息与 squash 消息采用相同规则。

按模板说明变更与原因、真实验证、兼容性与风险，逐项确认。验证写明提交测试新增行数、本地未提交测试和实际输入、平台及结果；规范审查说明覆盖文件与关键契约。公开用户文档保持双语。

迁移期解析器接受旧模板的段落标题，正文使用当前受信 base 要求的模板。普通 PR 沿用现有版本日志流程。

## 按需验证与本地校验

`commands` 围栏声明按需验证，允许的命令与受控管道见 `tools/verification/command-whitelist.txt`。已运行证据使用普通代码围栏。`/test` 涉及真实服务时遵循已授权目标与副作用范围。

对准备好的非敏感标题及正文文件执行：

```sh
go run ./tools/commitcheck MESSAGE_PATH
go run ./tools/prmeta --title-file TITLE_PATH --body-file BODY_PATH --cli javdb
```

TITLE_PATH 只包含单行标题，MESSAGE_PATH 包含标题和必要正文。格式通过后仍须核对行为与实际门禁。

## 发布与回读

仅按授权执行 commit、push、创建或更新 PR。多行正文通过 `--body-file` 或结构化参数传输，保存真实换行。发布后回读标题、正文、base/head 和 diff。

核对当前 head 的检查与 commit statuses。Quality/Platform/Container 为 Actions jobs，PR template/commands/commits 为状态；跳过与通过分开。Platform/Container worker 运行在受信 base ref，沿 smoke gate 链接查找。

交付 PR 链接、head、验证和真实待办。合并、tag、发布及远端配置按各自授权处理。

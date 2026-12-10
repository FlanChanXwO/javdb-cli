---
name: javdb-cli-commit-message
description: 根据 javdb-cli 暂存差异和已验证意图编写、校验提交消息；提交与推送使用单独的明确授权。
---

# 编写提交消息

读取 `git diff --cached --stat`、`git diff --cached` 和近期提交。暂存区为空时根据用户已指定范围检查工作区，保留现有暂存状态。

消息遵循[贡献指南](../../../CONTRIBUTING.zh-CN.md#提交与-pr)：`type(scope): 中文摘要`，scope 使用实际模块的小写英文或数字，可由连字符连接。摘要说明实际变化，必要时正文解释原因和兼容影响。

破坏性变更加 `!`，正文独立提供非空 `BREAKING CHANGE: 影响及迁移方式`。摘要省略任务编号、模型和执行工具署名。

将拟定消息写入临时消息文件后，用 `go run ./tools/commitcheck MESSAGE_PATH` 校验；Git 钩子使用 `--commit-msg`，按 Git 编辑稿清理规则处理注释。报告校验结果，提交和推送按明确授权执行。

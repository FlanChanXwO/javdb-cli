---
name: javdb-cli-docs
description: 修改 javdb-cli 用户指南、维护说明、AGENTS、仓库维护技能或产品操作技能时读取。
---

# 维护文档与技能

先读根 AGENTS.md、[文档与技能维护](../../../docs/agent/documentation.md)，从实际代码、测试和工作流核对事实。

- 编码规范归 `docs/agent/standards/`；架构和工程细节归 `docs/maintainers/`；AGENTS.md 只保留必要规则和任务路由，CLAUDE.md 保留薄引用。
- 维护文档、维护技能及元数据使用中文，每项单份；公开 README、CLI 与 SDK 指南的中英文行为一致。
- 维护技能名称保持 `javdb-cli-*`，产品技能保持 `javdb-cli`。产品技能独立发布，自带 references 和公开链接，离开 checkout 也能使用。
- CLI 改动核对参数、编号与内部 ID、输出模式、批次顺序、错误和副作用；资源流保持独立格式。选线与认证说明以实现为准。
- 普通 PR 同步相关契约与说明；版本日志、产品技能版本和发行操作沿用已有发行流程及明确授权。

更新所有引用，删除被替代的英文维护页及重复规则。检查 frontmatter、技能目录名、元数据 `$技能名`、本地链接、实际命令和 `git diff --check`，运行受影响工具检查。以刚加入项目的读者视角读完结果。

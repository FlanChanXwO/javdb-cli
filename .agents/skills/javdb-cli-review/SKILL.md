---
name: javdb-cli-review
description: 审查 javdb-cli 分支、提交或 PR 的行为、编码规范、兼容性、凭据与验证证据时读取。
---

# 审查 javdb-cli 差异

先检查 status、diff 统计和完整相关差异，确认 base/head 与原始需求。读取根 AGENTS.md、[审查清单](../../../docs/agent/review.md)和[编码规范](../../../docs/agent/standards/README.md)。

沿真实调用链核对规范和行为两方面：CLI/SDK/App API 归属、context 与错误、状态持久化、并发、输出与管道、精确标识、媒体完整性、更新信任和凭据保护。对照[测试提交规则](../../../docs/agent/standards/tests.md)检查集成测试、本地证据与历史测试保留。

每个问题列严重性、位置、触发条件、影响、证据和最小修复。依据实际缺口要求检查，避免按函数或文件数量要求新增测试。注释判断遵循[现行规则](../../../docs/agent/standards/comments.md)，兼顾契约准确性和总阅读成本。

验证文档与模板对应真实实现，保留现有发布与按需验证机制。没有明确问题时说明检查过的范围与真实缺口。审查默认只读，修改和外部操作使用本次已有授权。

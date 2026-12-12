---
name: javdb-cli-develop
description: 实现、诊断、重构或设计 javdb-cli 的 Go 代码时读取，覆盖 CLI、SDK、App API、本地状态与必要相邻修改。
---

# 开发 javdb-cli

## 确定改动

先读根 AGENTS.md、[编码规范](../../../docs/agent/standards/README.md)、[架构](../../../docs/maintainers/architecture.md)、实际实现、调用方与当前 diff。确认范围、兼容契约和验收证据；复用当前独立 worktree，保护其他改动，使用明确工作目录。

优先使用可用的语义定义与引用查询；工具不可用时通过精确搜索、编译与相关检查补足。实现者亲自阅读基础契约与待修改代码。

## 设计与实现

- CLI 负责参数与展示，远程能力经过公共 SDK，App API 负责协议和响应解码。复用 session、display、target 和 record 的既有职责。
- 采用具体类型，在真实消费边界定义窄接口；构造与依赖显式，不增加纯转发层或为测试暴露内部类型。SDK 领域使用公共模型，根包 `*Client` 直接调用 `internal/javdb/appapi`，模型与查询归公共叶包。
- 优先标准库、平台能力和已有依赖；抽象、缓存、重试、限额与配置对应真实需求。已有超时和协议策略按实际契约维护。
- 保留 context、取消、错误链及部分失败。明确 goroutine、锁、channel、连接与文件所有者，避免持锁执行不可控 I/O。
- 输入校验放在真实边界；写操作通过精确 ID，公开查询保留匿名路径，认证恢复遵循显式配置。
- 按[注释规则](../../../docs/agent/standards/comments.md)调整新增文件与触及部分。命名、状态归属和代码结构承担主要解释，注释说明契约与不明显的取舍。

## 验证与完成

按[测试技能](../javdb-cli-test/SKILL.md)选择主路径集成测试和本地验证。行为修复观察实际 Red 后实现最小 Green；结构整理复用改动前后的有效证据，所需工具缺失时说明实际影响。

媒体改动另读[媒体技能](../javdb-cli-media/SKILL.md)。新依赖、工具安装、真实账号和持久配置按授权处理。同步全部受影响调用方及[文档](../javdb-cli-docs/SKILL.md)，完成[审查](../javdb-cli-review/SKILL.md)后交付位置、结果与实际缺口。

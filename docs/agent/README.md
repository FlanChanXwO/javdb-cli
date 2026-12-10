# javdb-cli 维护文档

从根 [AGENTS.md](../../AGENTS.md) 按任务读取需要的技能。维护规则每项只保留一份，现行规范以本目录及链接的中文工程文档为准。

- [编码规范](standards/README.md)：命名、组织、边界、日志、注释、兼容与测试提交规则。
- [命名与常量](standards/naming.md)：领域词、职责名和常量归属。
- [代码组织与边界](standards/code-structure.md)：文件职责、信任边界与错误传播。
- [日志与程序输出](standards/logging-output.md)：Logger 装配、stdout/stderr 和 i18n。
- [版本与兼容性](standards/compatibility.md)：CLI、SDK 和本地格式。
- [包文档与注释](standards/comments.md)：SDK 用法、文档注释和 step 注释。
- [测试提交规则](standards/tests.md)：集成测试、SDK Example 和本地验证。
- [文档与技能维护](documentation.md)：内容所有者、语言、链接和发布要求。
- [差异审查清单](review.md)：规范、行为、凭据和交付检查。
- [架构说明](../maintainers/architecture.md)：包边界与运行数据流。
- [开发指南](../maintainers/development.md)：工具、构建、CI 与发行。
- [贡献指南](../../CONTRIBUTING.zh-CN.md)：分支、提交、PR、钩子和审阅。

维护技能位于 `.agents/skills/javdb-cli-*/`，产品操作技能位于 `skills/javdb-cli/`；二者各自保留单份内容。客户端未自动发现时直接读取链接的 SKILL.md。普通离线验证使用合成数据，账号凭据和真实 API 验证遵循明确授权。

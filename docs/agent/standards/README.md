# javdb-cli 编码规范

本目录定义 Go 编码、注释和测试提交规则，适用于 CLI、公共 SDK、App API 和本地状态实现。模块归属见[架构说明](../../maintainers/architecture.md)，提交与 PR 流程见[贡献指南](../../../CONTRIBUTING.zh-CN.md)。

维护者决定统一 CLI、SDK 与维护流程的编码约定，按本项目的架构、日志和文件存储实现执行。本目录保留单份权威规范；相关许可见[许可声明](THIRD-PARTY-LICENSE)。

## 风格基线

- Go 代码遵循 Google Go Style Guide、Style Decisions 和 Best Practices；可用时按需读取对应技能，仓库自身说明须能独立使用。
- 使用 `go.mod` 指定的 Go 版本和 `gofmt`。清楚优先于简短，不为未来需求预留抽象。
- `sdk/` 的注释使用英文，其他目录使用简体中文。具名函数和方法说明职责与实际契约，多阶段流程按需写 step 注释。
- 新增文件完整遵守规范；修改已有文件时调整本次触及部分。历史全库补齐作为独立任务处理。
- 工具检查以现有格式、vet、测试与构建流程为准；命名、注释、边界和测试提交范围由审查核对。未安装的工具按实际缺口说明。

## 本目录

- [命名与常量](naming.md)：职责命名、领域词与命名常量。
- [代码组织与边界](code-structure.md)：语义所有者、信任边界与错误传播。
- [日志与程序输出](logging-output.md)：现有 Logger 装配、流向、语言与凭据保护。
- [版本与兼容性](compatibility.md)：公开 SDK、CLI 与本机状态格式的兼容。
- [包文档与注释](comments.md)：包、函数、字段、SDK 用法与 step 注释。
- [测试提交规则](tests.md)：主路径集成测试、SDK Example 与本地验证。

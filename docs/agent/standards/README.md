# javdb-cli 编码规范

使用 `go.mod` 指定的工具链和 `gofmt`，Go 风格遵循 Google Go Style Guide、Style Decisions 和 Best Practices。新文件按下列规范编写，已有文件只调整本次改动涉及的部分。

## 本目录

- [命名与常量](naming.md)：职责命名、领域词与命名常量。
- [代码组织与边界](code-structure.md)：语义所有者、信任边界与错误传播。
- [日志与程序输出](logging-output.md)：现有 Logger 装配、流向、语言与凭据保护。
- [版本与兼容性](compatibility.md)：公开 SDK、CLI 与本机状态格式的兼容。
- [包文档与注释](comments.md)：包、函数、字段、SDK 用法与 step 注释。
- [测试提交规则](tests.md)：主路径集成测试、SDK Example 与本地验证。

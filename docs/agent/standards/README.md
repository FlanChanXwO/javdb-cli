# javdb-cli 编码规范

Go 代码遵循 [Google Go Style Guide](https://google.github.io/styleguide/go/guide) 和 [Style Decisions](https://google.github.io/styleguide/go/decisions)，实践建议参考 [Best Practices](https://google.github.io/styleguide/go/best-practices)。本地有对应技能时优先查阅。以下项目约定适用于新文件和本次修改的部分。

## 命名与常量

- 命令、flag、字符串默认值和输入分支直接写用户看到的拼写，如 `case "actor":`。协议映射直接写字段名，如 `params["movie_sort_by"] = query.Sort`。
- 领域值和共享策略由所属包定义。JavDB 专属查询值归 `sdk/javdb`；仅拼写相同的值各自保留，避免跨包转发常量。
- SDK 业务方法直接定义在 `*Client` 上。沿用 `GetMovie`、`ListEntityMovies`、`AllEntityMovies` 区分单项、单页和全部页。接口按实际消费需求定义，避免为分组引入新客户端。

## 包文档与注释

- `sdk/` 的注释和 Example 用英文，其他源码注释用简体中文。每个包集中写一份包说明；导出声明和所有具名函数、方法都写文档注释，包括私有函数。
- 注释写清调用者需要知道的零值、单位、部分结果及资源归属。多阶段流程按需用 `// 1. …` 标明顺序和原因，简单转发省略编号。
- SDK 注释中的新增或改动用法放进 `*_local_test.go` 编译验证。长期保留的公开示例写在 `sdk/example_test.go`。

## 输出与兼容性

- CLI 和 session 沿用根命令装配的 Logger。日志、内部错误、panic 和测试失败信息用英文，用户提示走 `internal/i18n`。凭据、私有 URL 和携密响应不得进入诊断或夹具。
- stdout 只写业务结果，诊断和交互走 stderr。保留非 TTY 文本、聚合 JSON、稳定 ID 与批量错误顺序；显式 `--ndjson` 输出 `javdb.pipeline/v1`，资源管道保持 `TYPE<TAB>URL`。
- 修改账号、配置、设备、线路或标签缓存格式时，验证旧数据读取、首次初始化和写入失败后的原数据。SDK 破坏性变更同步调用方与行为测试，在 PR 中写明迁移方式。

新增测试按[测试提交规则](tests.md)区分主路径集成测试、SDK Example 和本地验证。

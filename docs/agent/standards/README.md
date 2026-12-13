# javdb-cli 编码规范

新文件和本次修改的部分遵循 [Google Go Style Guide](https://google.github.io/styleguide/go/guide) 与 [Style Decisions](https://google.github.io/styleguide/go/decisions)，实践参考 [Best Practices](https://google.github.io/styleguide/go/best-practices)。本地有对应技能时优先查阅。

## 命名与常量

| 场景 | 规则 | 示例 |
| --- | --- | --- |
| 命令、选项、字符串默认值和输入分支 | 直接使用用户看到的拼写 | `case "actor":` |
| 协议映射 | 直接写协议字段名 | `params["movie_sort_by"] = query.Sort` |
| 领域值与共享策略 | 由所属包定义；仅拼写相同的值各自保留 | JavDB 专属查询值归 `sdk/javdb`，避免跨包转发常量 |
| SDK 业务方法 | 直接定义在 `*Client` 上，按实际消费需求定义接口 | `GetMovie` 查单项，`ListEntityMovies` 查单页，`AllEntityMovies` 聚合全部页 |

## 包文档与注释

| 对象 | 要求 |
| --- | --- |
| 包与声明 | 每个包集中写一份说明。导出声明和所有具名函数、方法均写文档注释，包括私有函数 |
| 语言 | `sdk/` 注释和 Example 用英文，其他源码注释用简体中文 |
| 调用契约 | 说明调用者需要知道的零值、单位、部分结果和资源归属 |
| 多阶段流程 | 按需用 `// 1. …` 解释步骤顺序及原因；简单转发省略编号 |
| SDK 用法 | 在 `*_local_test.go` 编译验证新增或修改的用法。长期公开示例写入 `sdk/example_test.go`，详见[测试提交规则](tests.md) |

## 输出与兼容性

| 改动面 | 必须保留的行为 |
| --- | --- |
| 日志和提示 | CLI 与 session 复用根命令装配的 Logger。日志、内部错误、panic 和测试失败信息使用英文；用户提示走 `internal/i18n` |
| 数据保护 | 凭据、私有 URL 和携密响应排除出诊断与夹具 |
| 标准流 | stdout 只写业务结果；交互和诊断写 stderr。保留非 TTY 文本、聚合 JSON、稳定 ID 与批量错误顺序 |
| 管道 | 显式 `--ndjson` 输出 `javdb.pipeline/v1`；资源流保持 `TYPE<TAB>URL` |
| 本地格式 | 修改账号、配置、设备、线路或标签缓存时，验证旧数据读取、首次初始化和写入失败后的原数据 |
| SDK 破坏性变更 | 同步调用方和行为测试，在 PR 写明迁移方式 |

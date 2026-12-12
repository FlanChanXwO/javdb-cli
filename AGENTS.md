# javdb-cli 开发约定

本仓库提供 `javdb` CLI 和公共 Go SDK `github.com/FlanChanXwO/javdb-cli/sdk`（`package javdb`）。

## 项目边界

`cmd/javdb` 委托 `internal/cli`；命令层负责参数、输入与展示，远程操作只经公共 `sdk/`。App API、签名和 HTTP 协议属于内部实现。配置与认证生命周期由 `internal/session` 管理，认证 store 打开归 `internal/session/authstore`；展示、记录与实体查询沿用 `internal/display`、`internal/record` 和 `internal/target`。

SDK 根包的 `*Client` 直接调用 `internal/javdb/appapi`，公共叶包定义请求与模型。SDK 破坏性变更同步全部真实调用方，并在 PR 中说明迁移方式，CLI 输出与本机数据按现有契约维护。配置优先级为 flags、环境、文件、默认值。CLI 的 `host=auto` 与 SDK 默认 host 各自遵守现有契约。

## 硬规则

1. 只在协议输入、用户配置、文件系统和外部响应等信任边界校验；内部遵循既有约定。限额、超时、重试、截断和降级需要实际契约或故障依据。
2. 错误用 `%w` 保留原因，部分成功与错误一起返回，由有处理权的一层记录。
3. 命名按职责与行为，语义常量在所属包单一定义。SDK 注释用英文，其他代码注释用中文；导出声明及具名函数、方法写准确文档注释，有意义的流程按需写 step 注释。
4. 日志与内部错误用英文，用户提示走 i18n；stdout 保留业务输出，诊断和交互走 stderr，沿用现有 Logger 装配。
5. 密码、JWT、账号文件、私有 URL 和真实用户数据留在私有存储，排除出日志、夹具和提交。公开查询允许匿名，认证恢复遵循显式配置。
6. 保留 `javdb.pipeline/v1`、稳定 ID、legacy JSON、顺序错误和非 TTY 文本契约；`--ndjson` 显式启用，资源流保持 `TYPE<TAB>URL`。
7. 媒体验证完整后再发布，保留已有目标，失败清理私有临时文件；更新器执行候选程序前验证签名、来源、版本、平台及完整性。
8. 新增测试只提交主路径集成测试和 SDK Example，单元与回归测试留在 `*_local_test.go`，临时脚本放 `tmp/test/`；历史测试保留。细节见[测试提交规则](docs/agent/standards/tests.md)。

Go 代码遵循 Google Go Style Guide 和 Style Decisions，参考 Best Practices。项目特有约定以[编码规范](docs/agent/standards/README.md)为准。

## 按任务读取

| 任务 | 先读 |
| --- | --- |
| 实现、诊断、重构 Go | [开发技能](.agents/skills/javdb-cli-develop/SKILL.md)、[架构](docs/agent/architecture.md) |
| 测试选择与验证 | [测试技能](.agents/skills/javdb-cli-test/SKILL.md) |
| 注释与 API 文档 | [注释技能](.agents/skills/javdb-cli-code-commenting/SKILL.md) |
| 图片、HLS 与资源发布 | [媒体技能](.agents/skills/javdb-cli-media/SKILL.md) |
| 文档、AGENTS 与技能 | [文档技能](.agents/skills/javdb-cli-docs/SKILL.md) |
| 审查差异 | [审查技能](.agents/skills/javdb-cli-review/SKILL.md) |
| 提交消息 | [提交技能](.agents/skills/javdb-cli-commit-message/SKILL.md) |
| 准备与更新 PR | [PR 技能](.agents/skills/javdb-cli-pr/SKILL.md)、[贡献指南](CONTRIBUTING.zh-CN.md) |
| CI 诊断 | [CI 技能](.agents/skills/javdb-cli-ci/SKILL.md) |
| 发布与更新日志 | [发行技能](.agents/skills/javdb-cli-release-notes/SKILL.md) |

客户端未自动发现技能时直接打开对应 SKILL.md；无需个人配置或全局安装。`skills/javdb-cli/` 面向已安装 CLI 的操作，独立发布并自带引用。

## 工作约定

- 回复、维护文档、维护技能及元数据、提交和 PR 使用简体中文。根 README 和 `docs/usage/` 保持双语；Agent 内容每项单份，`CLAUDE.md` 仅引用本文件。
- 依据本仓实现独立编写代码、示例和文档。禁止从其他仓库搬入许可证、版权声明或其他声明；涉及必须随附声明的外部材料时，先暂停引入并与维护者确认。
- 先读实现、调用方和当前 diff，使用独立 worktree，保护已有改动。新依赖与工具安装先说明必要性和替代方案，取得维护者明确同意。
- 使用 `go.mod` 的工具链、gofmt 和现有检查。验证与实际影响匹配，观察行为失败后修复，结构调整沿用有效证据；所需工具缺失时说明实际缺口。
- 真实 API、账号凭据、图片上传和远程写操作按明确授权与目标执行，普通测试保持离线。未运行、跳过、失败和真实通过分别记录。
- 提交、PR 标题和 squash 消息使用 `type(scope): 中文摘要`；破坏性变更加 `!` 及独立 `BREAKING CHANGE:` 说明。分支、模板和校验命令见[贡献指南](CONTRIBUTING.zh-CN.md)。
- commit、push、远端 PR、合并和发行按本次授权执行。交付直接说明改动、位置、验证和实际剩余问题。

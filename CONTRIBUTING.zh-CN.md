# 为 javdb-cli 贡献

[English](CONTRIBUTING.md) | 简体中文

感谢你帮助改进 `javdb-cli`。我们欢迎聚焦的 bug report、文档修复、测试和边界清晰的功能。

## 开始之前

- 先检索已有 issue 和 pull request，避免重复提交。
- 大功能、public API 变更、新依赖或认证变更应在实施前讨论。
- 不要在 issue、fixture、commit 或 CI 日志中包含密码、JWT、`~/.javdb-cli/auth.json` 内容、tag cache、机器配置或私有 API 响应。
- 保持改动聚焦；无关清理更适合单独提交 pull request。

## 开发环境

受支持的源码构建使用 Go `1.27.3`，保持 `CGO_ENABLED=0`。Linux 二进制启动需要 glibc。验证码 OCR 从 CLI 管理的资源目录加载 ONNX Runtime；生产运行无需 Python 环境。

在仓库根目录构建和测试：

```bash
go test ./...
sh scripts/build.sh
./build/javdb --version
```

本地构建与验证见[开发指南](docs/zh-CN/development.md)。真实 API 验证、发布门禁和平台详细流程见[维护指南](docs/maintainers/development.md)。

## 架构边界

- `cmd/javdb` 只委托 `internal/cli`；保持二进制精简，把 Cobra、输入与输出放在 `internal/cli`。
- 远程 JavDB 操作只通过顶层 public `sdk/` SDK（`package javdb`）暴露；协议实现在 `internal/sources/javdb/appapi` 与 `internal/sources/javdb/protocol/*`。
- `internal/config` 管理本机配置；`internal/storage/auth` 与 `internal/storage/tags` 管理本机状态；`internal/update` 负责显式更新的 Release 检查、来源识别与校验替换。
- 文件应聚焦于一个职责或少数紧密相关职责。

修改这些边界前，请阅读[架构说明](docs/maintainers/architecture.md)与仓库 [AGENTS.md](AGENTS.md)。

## 使用测试驱动开发

新增测试按[测试提交规则](docs/agent/standards/tests.md)只提交主路径集成测试和 SDK Example；单元与回归验证放在被忽略的 `*_local_test.go`，临时脚本放 `tmp/test/`。历史已提交测试保留。

功能和行为修复采用 red-green-refactor：

1. 先检查已有断言，复用失败测试或扩充最小相关用例，实际证明目标行为失败；只为覆盖缺口新增测试，不按函数或文件配额添加。
2. 实现让它通过的最小完整变更。
3. 在不改变已验证公开行为的前提下重构。
4. 先运行聚焦测试，再运行相关回归。

纯结构调整复用改动前后的特征测试；普通注释修改执行文档与相关工具检查。覆盖缺口、重复测试与适用的 Red 例外见[测试选择](.agents/skills/javdb-cli-test/SKILL.md#决定测试提交范围)。不能因为实现短就省略必要的回归或安全检查。

可行时通过 public boundary 测试公开行为。不得把真实的认证、网络、JavDB API、文件系统或编码失败隐藏为空成功或静默 fallback；不得增加无依据的 timeout、截断、分页上限、重试限制或隐藏降级。

真实 JavDB App API canary 均为 opt-in。未经用户明确授权，不得使用其本地账号运行；也不要把真实 token 放入可能写入 shell history 的命令行。

## Agent 辅助开发

从 [AGENTS.md](AGENTS.md) 开始。仓库内的 `javdb-cli-*` 技能定义 Go 设计、聚焦测试、媒体完整性、审查、PR、CI 与发布流程，不依赖个人全局指令或 CCS。不支持技能发现的客户端可直接读取对应 `SKILL.md`。维护文档、Agent 入口、维护技能与元数据统一使用简体中文，每项保留一份；产品操作技能及其 references 也各自保持单份，公开用户文档保留双语。

## 文档

编码与测试规则见[编码规范](docs/agent/standards/README.md)。`sdk/` 注释使用英文，其他代码注释使用简体中文；新增文件和本次触及的声明按[包文档与注释](docs/agent/standards/comments.md)维护准确契约。

修改命令、flag、SDK API、配置键、环境变量、输出契约、认证流程、代理行为或已知限制时，在同一 pull request 同步文档。

- 保持 `README.md` 与 `README.zh-CN.md` 的行为语义对应。
- 保持 `docs/en/` 与 `docs/zh-CN/` 下两个语言版本的行为语义对应；不得用未翻译占位内容冒充对应语言。
- 按文件职责更新 `docs/en/sdk.md` / `docs/zh-CN/sdk.md`、`docs/maintainers/architecture.md` 或 `docs/maintainers/development.md`。
- 发布说明由 release-prep PR 直接维护在 `changelog/vX.Y.Z/{en.md,zh-CN.md}`；英文与简体中文条目必须对应，每条都要包含 PR 或 direct commit 来源，并同步更新两个 changelog 索引。具体流程见[开发流程](docs/maintainers/development.md)。
- CLI 命令、flag 或安全语义变化时检查 `skills/javdb-cli/`。

稳定规则只在一个权威文档中定义，其他位置应链接过去，避免复制大段内容。

## 提交与 PR

从 main 创建用途明确的分支，名称采用 `fix/问题`、`feat/功能` 或 `docs/主题`。一个 PR 对应一个连贯目的，包含必要调用方与文档。

提交消息、PR 标题和 squash 消息统一采用 Conventional Commits：

- 格式为 `type(scope): 中文摘要`，例如 `fix(auth): 支持分阶段验证码登录`。
- type 使用 `feat`、`fix`、`docs`、`refactor`、`test`、`ci`、`build`、`chore`、`perf`、`revert` 或 `style`。
- scope 为实际模块的非空小写英文字母或数字，可用连字符连接。摘要说明实际变化，省略任务编号、模型与执行工具署名。
- 破坏性变更采用 `type(scope)!: 中文摘要`，在提交正文、PR 兼容段和 squash 正文中独立写 `BREAKING CHANGE: 影响及迁移方式`。
- PR 指向 main，按目标 base 的实际模板填写变更与原因、验证、兼容性与风险、检查清单。关联问题使用 `Closes #编号`。规范迁移期间，新解析器接受旧模板标题。
- 验证说明实际命令、平台与结果，写明新增提交测试行数及本地未提交测试；规范审查注明覆盖文件与关键契约。

消息文件使用 `go run ./tools/commitcheck MESSAGE_PATH` 校验，新增提交使用 `go run ./tools/commitcheck --range BASE_SHA HEAD_SHA` 校验。PR 标题文件只含单行标题，正文单独存放：

```sh
go run ./tools/prmeta --title-file TITLE_PATH --body-file BODY_PATH --cli javdb
```

`commands` 围栏继续声明按需验证；已运行的命令证据使用普通代码围栏。真实 `/test` 按明确授权目标执行。

仓库钩子通过 pre-commit 运行格式和提交消息校验。安装好 Go 与 pre-commit 后，可在仓库根手动启用：

```sh
git config --local core.hooksPath scripts/hooks
```

该设置作用于本仓及其关联 worktree；启用前确认当前 hooksPath，以便保留或恢复个人钩子设置。单独校验编辑稿可执行 `pre-commit run commitcheck --hook-stage commit-msg --commit-msg-filename MESSAGE_PATH`。

钩子根据仓库的 `commit.cleanup` 配置及常规编辑器流程解释编辑稿。清理模式通过仓库配置设置；使用单次 `--cleanup` 覆盖、`GIT_EDITOR=:` 配合 `--edit`，或编辑器重写自动注释前缀时，以提交后 `--range` 校验保存的实际消息为准。CI 同样校验实际提交。

PR metadata 从受信 base 读取校验器，将 PR 提交对象、标题与正文作为数据检查；提交范围和模板结果分别发布到当前 head。等待当前 head 的检查与维护者审阅，squash 前再次校验最终消息。提交、推送、合并与发行按明确授权执行。

## Pull request checklist

请求 review 前确认：

- [ ] 改动保持聚焦，并说明了用户可感知行为。
- [ ] 行为变更有实际 Red/Green 和相关回归证据，或明确接受的阻塞；纯文档变更已检查内容、链接与元数据。
- [ ] [javdb-cli-test](.agents/skills/javdb-cli-test/SKILL.md) 中适用的检查通过，包括适用范围内的全量、race、媒体和发布检查；未执行项目已注明。
- [ ] 必需 CI 按当前 head 与实际路径分类器判断，不把文档变更自动视为豁免。
- [ ] 已安装且适用的既有 pre-commit 检查通过；缺少工具时据实报告，不静默安装。
- [ ] `git diff --check` 通过。
- [ ] 需要同步的英文与简体中文文档已对应。
- [ ] 未包含凭据、本地状态或机器相关产物。

项目沿用 MIT 贡献许可，不额外要求 CLA、DCO sign-off 或 signed commit。

## 许可证

提交贡献即表示你同意该贡献可按仓库的 [MIT License](LICENSE) 分发。

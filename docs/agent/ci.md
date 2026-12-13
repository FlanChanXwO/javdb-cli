# CI 检查与排障

先在 PR 上确认当前 head，再按检查名称定位工作流。普通分支和 `main` 的 push 不触发 Quality；稳定版标签进入[发行流程](release.md)。

## PR 检查入口

| 检查或任务 | 触发条件 | 验证内容与失败入口 |
| --- | --- | --- |
| [Quality gate](../../.github/workflows/ci.yml) | PR 创建、更新、重开、编辑，或手动运行 | 格式、测试、竞态检测、vet、构建、版本和打包脚本。先看分类，再找首个失败步骤 |
| [PR metadata](../../.github/workflows/pr-metadata.yml) | PR 创建、编辑、重开、转正式或推送新提交 | 用受信 base 校验模板、命令、提交和标题。对应提交状态为 `PR template gate`、`PR commands gate`、`PR commits gate` |
| [PR smoke gates](../../.github/workflows/pr-smoke-gates.yml) | 同上 | `Platform smoke gate` 和 `Container smoke gate` 在 base 分支派发 worker，按返回的 run ID 等待结果 |
| [Platform worker](../../.github/workflows/platform-smoke.yml) | 平台检查派发 | 按受信矩阵并行验证六个原生目标；打开失败平台的测试、打包或启动步骤 |
| [Container worker](../../.github/workflows/container-smoke.yml) | 容器检查派发 | 在 Linux amd64、arm64 上从生产归档提取二进制，再组装并验证镜像 |
| [PR verification](../../.github/workflows/pr-verification.yml) | PR 评论的首个非空行是 `/test`，或手动派发 | 先检查触发者授权、目标 head 和[命令白名单](../../tools/verification/command-whitelist.txt)，再查看执行结果。真实服务调用需单独授权 |
| [Triage](../../.github/workflows/pr-triage.yml) · [Auto assign](../../.github/workflows/auto-assign.yml) | PR 创建、重开或转正式；triage 也响应新提交 | 分类标签与审查请求分开处理。自动指派排除草稿和维护者自己的 PR；[CODEOWNERS](../../.github/CODEOWNERS) 路由审查，分支保护决定合并条件 |
| [Close stale invalid PRs](../../.github/workflows/pr-invalid-close.yml) | 定时或手动运行 | 核对状态评论；元数据持续无效且七天未变化时关闭 PR |

## 哪些检查会运行

[分类脚本](../../scripts/classify-change-scope.sh) 读取[路径规则](../../.github/ci-change-scope.gitignore)。同一路径先匹配 `!`，再匹配 `?`，最后匹配普通规则；多个文件取所需检查的并集。

| 路径规则 | 示例 | Quality | Platform | Container |
| --- | --- | --- | --- | --- |
| 普通规则 | `docs/**`、`skills/**` | 跳过 | 跳过 | 跳过 |
| `?` 前缀 | PR 模板、`ci.yml` | 运行 | 跳过 | 跳过 |
| 无匹配 | `scripts/test-releasenotes.sh` | 运行 | 运行 | 跳过 |
| `!` 前缀 | `internal/**`、`sdk/**`、`Dockerfile` | 运行 | 运行 | 运行 |

Quality 和 smoke 从受保护 base 分支的当前提交读取分类策略，核对 PR 的精确 head。更换目标分支、修改标题或正文也会触发重新分类。分类失败阻断后续检查；无需执行的 job 保留固定名称并显示 `Skipped`。

## 定位失败

| 现象 | 核对动作 |
| --- | --- |
| 检查缺失或重复 | 用 `gh pr checks PR_NUMBER` 核对当前提交。区分已取消的旧运行、跳过的任务和仍在排队的最新检查 |
| smoke 门禁长时间等待 | 沿门禁中的 worker 链接进入 base 分支运行，核对 PR head、run ID 和 attempt。查看具体平台的进度 |
| 某一步失败 | `gh run view RUN_ID --log-failed` 查看失败步骤，必要时用 `gh run view --job JOB_ID --log` 获取上下文。按[本地验证](development.md)复现最小失败 |
| 模板或命令声明被拒绝 | 对照[模板](../../.github/PULL_REQUEST_TEMPLATE.md)和[PR 技能](../../.agents/skills/javdb-cli-pr/SKILL.md)。策略评论虽使用 issues 评论接口，权限为 `pull-requests: write` |
| 发行或渠道发布失败 | 先区分 Release 本身和下游渠道，再按[发行恢复](release.md#渠道与恢复)核对产物来源 |

`pull_request_target` 将 PR 正文和命令视为不可信输入。smoke 仅由矩阵 worker 检出并校验 PR head，权限为 `contents: read`，关闭 Go 缓存以隔离 base 缓存。重跑、取消和手动派发按明确授权执行。

---
name: javdb-cli-test
description: 为 javdb-cli 选择集成测试、本地回归、Go 检查、PR 工具与发行验证，普通验证保持离线。
---

# 验证 javdb-cli

先读当前 diff、真实所有者、已有断言和[测试提交规则](../../../docs/agent/standards/tests.md)，使用 go.mod 工具链与明确工作目录。缺少工具或依赖时说明缺口，安装按授权执行。

## 决定测试提交范围

先说明现有断言缺少哪个可观察契约，再决定运行已有用例、扩展本地用例或保留主路径集成测试。新增测试按规范只提交集成测试与 SDK Example；单元、回归、边界穷举留在 `*_local_test.go`，临时脚本放 `tmp/test/`，历史测试保留。

测试真实公开行为，优先 httptest、临时目录和合成凭据。保持夹具直接，等价输入按需表驱动，避免重复各层映射、getter 和标准库断言，也不为测试扩大公开接口。

行为修复先观察实际 Red，最小实现转 Green；结构整理沿用前后特征证据。工具、import 或夹具配置错误属于环境问题。普通文字检查内容和链接，机器消费指令检查真实使用方。

## 选择检查

先执行实际相关的 `go test ./path/to/owner -run '^TestName$' -count=1`，按影响扩大：

| 改动 | 检查 |
| --- | --- |
| 文档与技能 | 单份中文维护入口、链接、frontmatter、元数据、命令和 diff 空白 |
| 局部 Go | 受影响包测试与 vet；影响可执行入口时构建 |
| 公共 SDK、共享契约或发行 | 全量 test、vet 与 `sh scripts/build.sh` |
| 并发、认证状态或文件生命周期 | 相关 race 与取消、失败、清理和数据保留 |
| PR 元数据与按需验证 | `go test ./tools/prmeta ./tools/verification ./tools/commitcheck ./tools/internal/commitpolicy -count=1` |
| 平台与发行工具 | `tools/release`、`tools/platformmatrix`、`scripts/...` 与相关现有脚本 |
| 图片与 HLS | [媒体技能](../javdb-cli-media/SKILL.md) |

格式化触及的 Go 文件并检查差异，运行已安装且适用的 pre-commit。二进制在 build/javdb，Windows 使用 .exe。相关改动、失败或未解决问题出现后再重跑有效检查。

## 契约与 CI

输出检查 TTY、非 TTY 文本、legacy JSON、显式 NDJSON、稳定标识、顺序错误和总体退出码；资源流独立。认证检查精确 ID、匿名查询、显式 auto-relogin 与脱敏；状态检查配置优先级、选线、私有文件和旧数据保留。更新器保留签名、来源、版本、平台和归档/二进制完整性验证。

[本地验证](../../../docs/agent/development.md)按影响选择命令。[CI 范围](../../../docs/agent/ci.md)由受信 `.github/ci-change-scope.gitignore` 与 `scripts/classify-change-scope.sh` 决定。ci.yml 负责 Quality，受信 smoke gate 调度 base-ref workers；无需执行时使用原生 Skipped。普通分支/main push 不运行 CI，稳定 tag 由 Release 验证。

普通测试使用合成数据；真实 API 可能改账号、缓存、上传图片或标记，按明确授权目标执行。区分离线、本地跨进程、真实服务和原生平台证据。失败先定位原因，复用仍有效的证据，交付实际命令与结果。

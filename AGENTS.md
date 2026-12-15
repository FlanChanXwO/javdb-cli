# javdb-cli 开发约定

在独立 worktree 中先看当前 diff、实现、调用方和相关测试，保留已有改动。按任务读取 `.agents/skills/javdb-cli-<任务>/SKILL.md`：

- Go 实现与诊断：`develop`；注释：`code-commenting`；媒体：`media`。
- 文档与技能：`docs`；[本地验证](docs/agent/development.md)：`test`；[差异审查](docs/agent/review.md)：`review`。
- 提交：`commit-message`；PR：`pr`；[CI 排障](docs/agent/ci.md)：`ci`；[发行与恢复](docs/agent/release.md)：`release-notes`。

## 实现与兼容

- `cmd/javdb` → `internal/cli` → `internal/session` → `sdk.Client`（包名 `javdb`）→ `internal/javdb/appapi`。CLI 负责输入与展示，session 管理配置和认证，SDK 提供业务方法。具体职责见[维护文档](docs/agent/README.md)。
- 遵循 Google Go Style 和[项目规范](docs/agent/standards/README.md)。只在信任边界校验，新增限制、重试或降级须有契约或故障依据。用 `%w` 保留错误原因，部分结果与错误一起返回，只记录一次。
- 保留 stdout 业务输出、stderr 诊断、非 TTY 文本、原有 JSON 和批量错误顺序。显式 `--ndjson` 使用 `javdb.pipeline/v1` 和稳定 ID；资源流为 `TYPE<TAB>URL`。
- 配置优先级：flag、环境、文件、默认值。公开查询可在无令牌时发起，是否接受匿名请求由上游决定，自动重登须显式开启。媒体验证完整后再发布，保留已有文件；更新器执行前验证候选来源、签名、版本、平台与完整性。

## 验证与授权

- 使用 `go.mod` 工具链和 `gofmt`，按影响选择测试、vet、构建及专项检查。新增提交测试限主路径集成测试和 SDK Example，其他验证按[测试规则](docs/agent/standards/tests.md)留在本地。
- 默认离线。凭据、私有 URL 和真实用户数据排除出日志、夹具与提交。真实 API、账号、上传、远端写入、提交、推送、合并和发行均按明确授权执行。
- 新依赖或工具安装先说明用途与替代方案，取得同意。独立编写文档和示例，禁止搬入其他仓库的许可证、版权或其他声明；外部材料要求随附声明时先征求维护者意见。
- 回复、维护文档、维护技能、提交与 PR 用简体中文。README、CONTRIBUTING 和 `docs/usage/` 中英文同步。交付前审查 diff，说明实际结果及未验证项。

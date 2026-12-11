# 开发指南

本页是维护者的 canonical 开发流程。公开 CLI 和 SDK 文档分别位于
`docs/en/` 与 `docs/zh-CN/`。

## 环境与快速验证

- 使用 `go.mod` 声明的 Go `1.27.3`；CI、原生发布和容器二进制构建均从该文件选择工具链。
- Go 标准库安全修复需要重新构建二进制；仅升级用户机器上的 Go 不会修复已安装的 CLI。
- 单元测试、race、vet、构建和发布结构检查默认不需要真实 JavDB 凭据。
- 不安装缺失的系统依赖或执行带凭据的在线命令，除非用户明确授权。

```bash
go test ./...
go test -race ./...
go vet ./...
go test ./scripts/...
sh scripts/build.sh
sh scripts/test-releasenotes.sh
sh scripts/test-package-release.sh
sh scripts/test-homebrew-formula.sh
sh scripts/test-workflows.sh
```

`gopls check ./...` 在部分 gopls 版本会把 `./...` 当作文件路径；若命令行版本不接受
该参数，使用等价的全仓文件诊断：

```bash
rg --files -g '*.go' -0 | xargs -0 gopls check
```

若本机安装了 `pre-commit`，在交付前运行：

```bash
pre-commit run --all-files
```

构建产物是 `build/javdb`（Windows 为 `build/javdb.exe`）。可用
`./build/javdb --version` 复核 linker metadata。

## 目录地图

```text
cmd/javdb/                                   # 二进制入口 → cli.Run
sdk/                                         # 公开 Go SDK（package javdb）
internal/cli/                                # 命令树、执行入口和真实命令包
internal/environment/                        # 标准流与终端状态
internal/session/                            # SDK 装配、账号和统一认证生命周期
internal/session/authstore/                  # 默认认证文件打开
internal/models/                             # 受信静态清单与本机资源安装
internal/models/onnx/                         # 模型功能内的原生 ONNX Runtime 适配
internal/captcha/                            # 识别接口、模型装配与验证码适配
internal/record/                             # 管道输入、JSON/NDJSON、批处理
internal/display/                            # 文本投影与展示
internal/target/                             # 共享实体查询
internal/command/                            # 实体命令共享构造
internal/logging/                            # stderr text/JSON 日志
internal/i18n/                               # 嵌入的英文/简体中文 JSON 文案
internal/javdb/appapi/                       # 真实 Client 组合层（client.go）
internal/javdb/appapi/{client,model}/        # transport 与 wire/domain model
internal/javdb/appapi/endpoint/*             # auth/browse/entity/lists/magnets/movie/rankings/search/user
internal/javdb/appapi/{codec,media}/         # 解码与媒体传输
internal/javdb/protocol/httpx/               # TLS 指纹 HTTP transport
internal/javdb/protocol/signature/           # 请求签名协议
internal/config/{paths,settings}/            # 路径与配置 schema（根目录无包）
internal/storage/auth/                       # 多账号 auth.json（model/store/file/resolve）
internal/storage/tags/                       # 公开标签目录缓存（model/file/resolve）
internal/buildinfo/                          # linker 注入版本信息
internal/update/                             # Coordinator 与最小依赖接口（coordinator.go/interfaces.go）
internal/update/{model,archive}/             # 更新模型与归档校验/安装
internal/update/manifest/                    # v1 签名发布清单协议、Ed25519 签名与受信公钥环
internal/update/{release,source,process}/    # Release、来源和进程/平台边界
scripts/releasenotes/                        # release-note command 入口（仅分派）
scripts/sign-release/                        # 从环境私钥生成/签名 v1 发布清单与兼容 checksums
scripts/internal/releasenotes/{model,github,audit,document,history}/# release-note 领域实现
scripts/                                     # 构建、打包和静态检查
skills/javdb-cli/                            # 面向产品使用者的 agent skill
.agents/skills/                              # 仓库 review/docs/commit/release skills
changelog/                                   # 双语版本化发布说明与人工草稿区
docs/en/, docs/zh-CN/                        # 公开接口文档
docs/maintainers/                            # 维护者架构、流程与协作规则
```

完整边界见 [架构说明](architecture.md)。新目录应按真实职责加入，不为与
pixiv-cli 对称而创建空 application、bootstrap、MCP 或下载层。

CLI 命令包只通过 `sdk/` 执行远程 JavDB 操作；`session` 统一配置解析与 SDK client
创建，`session/authstore` 打开默认认证 store，`display` 提供纯结果投影，显式 `update`
依赖由 `cli/update` 组装。App API endpoint 只依赖自己的
`client/model/codec/media`、必要的其他 endpoint capability 与 storage taxonomy，协议 `httpx/signature`
不得被 CLI 命令包直接导入。`internal/cli`、`internal/javdb/appapi`、`internal/config`、
`internal/update` 的根文件不再保留兼容 facade/alias/forwarder；`internal/cli` 根包保留命令树、执行入口与依赖装配；共享机制按模块级 owner 放置。新增实现应放入真实职责子包，并以聚焦测试覆盖原有契约。
`Client.API()` 与 taxonomy `*tags.Doc` 返回类型是公开 SDK 的冻结兼容例外，新能力不得扩大。

## 本机状态与在线验证

| 路径 | 内容 |
| --- | --- |
| `~/.javdb-cli/auth.json` | 账号、密码和 JWT；支持 POSIX 权限的平台为 `0600`。 |
| `~/.javdb-cli/config.toml` | host、proxy、auto_relogin、lang、日志及 `[models.use]` 用途绑定。 |
| `~/.javdb-cli/models/<模型 ID>/<修订>/` | 权重、字符表与安装记录。 |
| `~/.javdb-cli/runtimes/<运行库>/<版本>/<系统>-<架构>/` | 独立共享的原生运行库。 |
| `~/.javdb-cli/cache/model-downloads/` | 本次安装的临时下载和解包目录。 |
| `~/.javdb-cli/login-challenges/` | 人工与 OCR 共用的私有挑战状态和图片。 |
| `~/.javdb-cli/route.json` | auto 选线缓存，只保存已验证的 host URL（`0600`）。 |
| `~/.javdb-cli/device_uuid` | 稳定的公开 device UUID。 |
| `~/.javdb-cli/tags-*.json` | 公开标签目录缓存，不含密钥。 |

真实 API 抽查会使用本机账号且可能改变 token、写入 tag cache 或访问远程状态；它不是默认回归。
仅在用户明确授权、凭据来源清楚且不会输出 secret 时再运行。

## 模型资源与原生验证

首个权重固定到 ddddocr 提交 `c40f56f95412e10bcb9bd0bd24411e92f896d238` 的
`common_old.onnx`；嵌入字符表来自同一提交 `charsets.py` 的 `CHARSET_OLD`，按原顺序
转为 UTF-8 JSON 数组。上游归属与许可声明集中放在 [README](../../README.md#license)。运行库为 Microsoft ONNX Runtime
`v1.23.2` 六个平台 CPU 归档，归档摘要来自该官方 Release 的资产元数据。
清单同时固定资源字节数和解包后所需动态库的摘要；动态库摘要由通过归档完整性校验的
对应官方文件提取。安装检查按受信清单核对实际文件内容，旧收据可省略新增元数据。
下载期限为十分钟并覆盖响应体读取，成功响应按清单字节数约束，错误正文超过 1 MiB 时明确报告不完整。
模型修订内容保持不可变，更新资源时增加修订并更新嵌入清单，通过 CLI 版本发布。

普通 `go test ./...` 保持离线。

配置文档保存时对 `config.toml.lock` 使用进程间排他锁，在锁内重读最新配置并应用本次
显式修改，再原子替换配置文件。锁文件保持固定路径，由系统在进程退出时释放锁。

Linux 二进制使用 glibc 加载器；`CGO_ENABLED=0` 保持编译方式，运行环境包含 glibc。
使用项目既有 Debian 基镜像验证容器，musl 环境在启动时会报告缺少加载器。

实验 500 张样本与 Python `lower5` 结果保存在实验目录，
普通测试和生产二进制均无需访问该实验环境。

## Release-note 工具

发布说明的章节、用户可感知内容筛选、内部来源注释与首次贡献者致谢规则见
[changelog 格式规范](../../changelog/README.md)。`validate` 校验正文与内部注释中的来源，
`render` 和历史同步会移除内部注释；发布准备同时核对两个 README 的贡献者名单。

`scripts/releasenotes` 的入口保留 `validate`、`audit`、`render` 和 `sync-history` 四个子命令；
业务实现按 `scripts/internal/releasenotes/` 下的 `model`、`github`、`audit`、`document`、`history`
分域。脚本的专门行为门禁为：

```bash
sh scripts/test-releasenotes.sh
```

`validate`、`render`、`audit` 和不带 `--apply` 的 `sync-history` 可以离线检查或 dry-run；
release-prep PR 直接编辑目标版本的双语 changelog 和两个索引，`sync-history --apply` 会修改
GitHub Release 正文。外部写入不是默认回归，不得在测试中使用真实仓库凭据或隐式写入。

release-prep PR 合并后，必须以最终 `main` commit 重新运行 `audit`，再用同一份报告运行
`validate --audit`，确认 changelog 引用的来源属于发布区间后才能创建 tag。Squash merge 的最终
commit 可能没有 GitHub 的直接 PR 关联；审计工具只在提交标题带有 GitHub 生成的 `(#N)` 后缀且
对应 PR 的 `merge_commit_sha` 精确匹配时回溯该 PR，不能猜测 PR 号或把未确认的 commit 写入 notes。

## 构建、打包与平台

Release 平台只由 `ci/platforms.json` 中的 capability 决定；workflow 与构建脚本不再维护第二份
平台列表。Release binary 使用 `CGO_ENABLED=0`、`-trimpath` 和 `-buildvcs=false`；每个 archive
只包含目标二进制、`LICENSE` 与 `README.md`。

本地演练一个目标而不发布：

```bash
mkdir -p dist
sh scripts/build-platform.sh \
  --version 0.2.0 \
  --target darwin/arm64 \
  --output-dir dist
```

`build-platform.sh` 统一 exact-target build、规范归档命名与 artifact path 输出；是否让某个 target
进入 release/smoke matrix 仍由 registry 决定。底层 `package-release.sh` 会拒绝 malformed target、
错误二进制名、符号链接输出和既有资产名。Windows Git Bash runner 用预装 `7z` 生成 ZIP。

发布版本 identity 统一由 `internal/releaseversion` 校验；updater manifest 与 CI release trust 不再各自
维护 stable SemVer 正则。`tools/release` 负责可复用的 tag/default-branch ancestry、published Release
状态与 Release-run handoff identity 校验。Release/ClawHub workflow 仍显式拥有 credential、权限、
skill 变更检测和实际发布动作；workflow recovery 只验证成功的 `Release` handoff，不把恢复 run 的
head 强行等同于 tag commit。

### Docker 镜像

每个 stable release 向 GHCR 与 Docker Hub 发布相同的多架构镜像
（`linux/amd64`、`linux/arm64`）。
容器契约固定为：pinned `debian:bookworm-slim`（manifest digest）、非 root 用户
`javdb`（UID 1000）、私有权限 `0700` 的状态目录 `/home/javdb/.javdb-cli`、
由 `javdb` 用户可写的工作目录 `/work`、`ENTRYPOINT ["/usr/local/bin/javdb"]`，
并内嵌 `LICENSE`。

本地演练一个目标而不发布：

```bash
mkdir -p dist
sh scripts/build-release.sh \
  --version 0.2.0 \
  --target linux/amd64 \
  --output dist/javdb
docker build --build-arg REVISION="$(git rev-parse HEAD)" --build-arg VERSION=v0.2.0 -t javdb-cli .
```

镜像构建上下文使用白名单式 `.dockerignore`（只含 `dist/javdb` 与 `LICENSE`），
不携带本机状态、密钥或源码。Release workflow 的 `build_container` job 下载同次运行、
同一平台的 `verified-release-linux-*` 生产归档，只提取 `javdb` 到 `dist/javdb`，
在 `ubuntu-22.04` / `ubuntu-22.04-arm` 上组装并验证镜像契约
（非 root、版本字符串、状态目录、工作目录、许可证与 OCI labels），再把
`verified-container-*` artifact 纳入 immutable handoff。GitHub Release 公开后，
`publish-dockerhub.yml` 通过 `workflow_run` 消费同一 handoff，不重新构建二进制或镜像，
只负责向 GHCR 与 Docker Hub 发布已验证的分架构镜像和多架构 manifest。
手动恢复只接受明确的 `release_run_id`；publisher 之间互不依赖，也不再增加人工审批边界。
镜像变更（`Dockerfile` / `.dockerignore` / `container-smoke.yml` /
`scripts/build-release.sh` / `go.mod` / `go.sum` / `cmd/**` / `internal/**` /
`sdk/**` / `LICENSE`）由 `container-smoke` workflow 在 PR 上验证。

`javdb update` 依赖 Release 中与当前目标严格匹配的 archive、`release-manifest.json` 和
`release-manifest.sig`。安装器按固定顺序验证官方 URL、清单的 Ed25519 签名、仓库/tag/平台绑定、
archive 与解包二进制的 SHA-256，全部通过后才做同目录 staging 与原子替换；候选二进制绝不执行。
`checksums.txt` 由清单派生，继续服务 v0.6.0 更新器、Homebrew 与人工校验，但不再是信任根。
变更资产命名、平台矩阵、清单或 checksum 格式时，必须同步更新 `internal/update` 的测试和用户文档。

## 发布签名密钥

发布清单使用 Ed25519（Go 标准库）签名。仓库只保存生产公钥环
（`internal/update/manifest/keyring.go` 的 `DefaultKeyring`）与测试专用 fixture 密钥；
任何生产私钥都不得写入仓库、日志、artifact 或 Release。

### 生成（首次发布前）

```bash
# 生成一个 32-byte seed（标准 Base64），保存到密码管理器；绝不要写进仓库。
seed=$(openssl rand -base64 32)
# 从 seed 派生公钥与 key_id（只输出公钥，绝不打印 seed）。
JAVDB_RELEASE_ED25519_PRIVATE_KEYS="[\"$seed\"]" go run ./scripts/sign-release --show-keys
# 把输出的 public_key_hex 解码为 32 字节公钥，登记到 DefaultKeyring。
```

`sign-release` 只从 `JAVDB_RELEASE_ED25519_PRIVATE_KEYS` 环境变量读取 seed（JSON 数组，
每项是一个标准 Base64 的 32-byte seed）；错误只报告索引与非敏感原因。确认 `--show-keys`
输出后，把 Base64 seed 配置为 GitHub `release` environment 的
`JAVDB_RELEASE_ED25519_PRIVATE_KEYS` secret（仓库管理员设置 required reviewers），并把
派生出的 32-byte 公钥登记到 `DefaultKeyring`。空公钥环保持 fail-closed：任何远程清单都
无法通过验证，直到首个公钥登记。

### 轮换（新增密钥双签）

1. 生成新 seed 并按上述步骤配置为 environment secret 的第二个数组项（旧项保留）。
2. 在发布一个新版本时把新公钥加入 `DefaultKeyring`（客户端同时内置新旧公钥）。
3. 过渡期清单由新旧私钥双签；`sign-release` 会为每个 seed 生成签名并按 `key_id` 排序。
4. 只有在发布策略明确提高最低可升级版本之后，才停止用旧私钥签名。

### 撤销（泄露处置）

1. 立即停止发布：删除 environment secret 或移出旧 seed，避免继续用泄露密钥签名。
2. 发布一个把旧公钥从 `DefaultKeyring` 移除的新版本（同时双签到该版本为止）。
3. 接受残余风险：泄露私钥对应的旧客户端无法仅靠远端元数据安全修复，只能升级到移除该
   公钥的版本。

### 桥接与兼容

v0.6.1 是发布桥：交付签名清单更新器；旧兼容阶段已经结束，当前版本使用根
`--version`，并继续发布兼容 `checksums.txt`，保证 v0.6.0 可直接验证并安装后续版本。

## CI 与发布

1. Quality workflow 在 PR 与手动 dispatch 上运行；stable tag push 只运行 Release，
   避免重复门禁。PR 分类先解析受保护 base 分支的当前 tip，从该提交读取分类器与
   `.github/ci-change-scope.gitignore`，再 fetch 并校验 exact PR head；不使用事件捕获的
   旧 base SHA 执行策略。Quality 与 smoke 同时处理 base 切换的 `edited` 事件；标题和描述编辑
   也会按实际范围重新验证。必需 job 名称保持固定，包括纯文档 skip；GitHub 不会
   求值 skipped job 的动态名称。普通 pattern 表示纯文档，`?pattern` 表示只需 Quality，
   `!pattern` 表示需要 Quality + Platform + Container。PR template 是 Quality-only；
   无需 Quality 时该 job 以真实 `Skipped` 呈现，分类失败则阻断。
2. `pr-metadata.yml` 的 `pull_request_target` 受信流程从当前 base tip 校验模板与命令声明，
   校验新增提交与 PR 标题，发布 `PR template gate` / `PR commands gate` / `PR commits gate`。无效状态评论虽然使用 `/issues/.../comments`
   REST 路径，写入、更新和删除仍需要 `pull-requests: write`，不授予普通 issue 写权限。
   描述编辑也会触发独立的 Quality 和 smoke 流程，按分类结果重新验证。
3. `pr-smoke-gates.yml` 从当前 base tip 分类 exact PR head，持有真实 Actions job
   `Platform smoke gate` / `Container smoke gate`，并 dispatch base 分支上的受信 worker。
   门禁使用返回的 worker run ID 等待运行结果，不通过手动 Check Run 查询桥接。
   Platform worker 使用受信 matrix 并行覆盖六个原生 runner；Container worker 并行验证
   `linux/amd64` 与 `linux/arm64`。只有 matrix worker checkout 并校验 PR head，
   两种 smoke worker 均显式关闭 Go 缓存，避免 base-ref dispatch 将 PR 源码产生的
   缓存保存到 base scope，供后续 PR 或 Release 恢复。
   token 仅 `contents: read`，不执行带写凭据的 PR 代码。无需 smoke 时门禁以真实
   `Skipped` 呈现，不用 success 表示“未运行”。
4. feature PR 不填写 release-note metadata；`changelog/unreleased/` 仅是可选人工草稿区。release-prep PR
   直接编辑 `changelog/vX.Y.Z/{en.md,zh-CN.md}`，同步两个 changelog 索引，再运行 `validate`。
5. `vX.Y.Z` tag 必须不可变且可追溯到 `main`。Release 在 `validate` 中验证 tag，
   并从该 tag 的 `ci/platforms.json` 解析发行与容器矩阵。随后六平台验证、干净生产构建
   和双语 notes 审计并行；验证 worker 使用以 `go.sum` 为依据的 Go module/build cache，
   生产构建使用独立 runner、clean checkout 并关闭缓存。容器等待生产归档后提取匹配的
   Linux binary，沿用实际容器 smoke；六平台测试、race capability、vet、打包、notes 与
   容器验证全部成功才进入 `prepare_release`。准备阶段重查默认分支 ancestry 与最初
   验证的 tag commit，生成 checksum 和不可变 `release/release-handoff.json`。随后进入
   唯一的 `release-approval` 人工审批；批准后签名、核对已准备产物并公开 GitHub Release。
   publisher 继续消费相同的 repository/run ID/attempt/tag/commit/head identity。
   PR smoke 由受信 base workflow 派发，执行 exact head 源码；候选 Release DAG 通过
   `scripts/test-workflows.sh` 和 workflow lint 检查。候选 container smoke 也使用
   `build-platform.sh` 归档→提取→镜像路径。发行耗时需以后续真实 Release run 测量，
   本地演练与普通 PR CI 分别记录其实际验证范围。
6. 成功的 Release 会分别触发 `publish-dockerhub.yml`、`publish-homebrew.yml` 和
   `publish-clawhub.yml`。三个 publisher 都从 immutable handoff 解析精确的 Release run，
   不重新构建 release 产物，也不互相串行依赖。Docker publisher 发布已验证镜像；
   Homebrew publisher 从已发布 checksum 渲染并验证 Formula，并在启用时更新 tap；
   ClawHub publisher 校验 skill 来源后执行无凭据 dry-run，再在最终发布步骤读取 token。
   自动触发之外的恢复流程只接受正整数 `release_run_id`，不使用 tag 或 latest 猜测来源。
7. `.github/CODEOWNERS` 将默认 review 路由到唯一维护者；它只会为未来 PR 请求 reviewer，不能让 PR 作者批准自己的 PR，也不替代 `main` 的分支保护要求。
8. `publish-clawhub.yml` 通过 Release 的通用 immutable handoff 解析并 checkout 精确 tag，验证
   它属于默认分支，并跳过未改变的 `skills/javdb-cli/`。若该 skill 在发布区间发生变更，
   `skills/javdb-cli/SKILL.md` 的 front matter `version` 必须同步为目标发布版本；未变更时保留上一版本，
   不应为发版机械改号。README 两个 locale 中 ClawHub 的当前 skill 版本也必须与该 front matter 一致。
   ClawHub 使用锁定的 `clawhub@0.23.1` 先做
   无凭据 dry-run，再在最后发布步骤读取 `CLAWHUB_TOKEN`。该 token 只应配置为仓库或受保护
   environment secret，绝不能写入 skill、workflow 日志或 Release notes。

历史 Release 回写、GitHub description 修改、release-prep PR 合并、创建 tag 与发布均是外部写入。
在当前会话取得目标版本、范围和影响的明确授权后，先 dry-run，再使用 `sync-history --apply` 或
对应 GitHub 命令。本机 `audit` 与 `sync-history` dry-run 只需要仓库和 PR 读取权限的 `GH_TOKEN`；
只有 `sync-history --apply` 及上述外部写入才需要相应写权限。GitHub Actions 审计使用受限的
只读 `github.token`。不得创建额外 tag、修改已发布资产或编造 PR 来源。

改 workflow、目标矩阵、打包或 Formula 时，同步改脚本测试、README 安装说明和本页。

## 工程规范与贡献

[中文维护入口](../agent/README.md)集中路由[编码规范](../agent/standards/README.md)、[测试提交规则](../agent/standards/tests.md)和[贡献流程](../../CONTRIBUTING.zh-CN.md#提交与-pr)。维护说明与技能每项保留一份，用户指南保持双语。

本地单元与回归测试放在 `*_local_test.go`，正常 go test 会执行，但文件由 Git 忽略。主路径集成测试和 SDK Example 按规范提交，历史测试继续保留。钩子安装和提交消息、PR 标题校验命令以贡献指南为准。

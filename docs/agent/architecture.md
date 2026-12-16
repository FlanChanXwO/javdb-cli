# 架构说明

`cmd/javdb` → `internal/cli` → `session.Client` → `javdb.Client` → `appapi.Client` → 签名 HTTP 请求

| 改动目标 | 从哪里开始 | 还要核对 |
| --- | --- | --- |
| 新增命令或筛选条件 | [命令入口](#命令入口) | [SDK 与协议](#sdk-与协议)、[输入与输出](#输入与输出) |
| 调整默认值、选线或缓存 | [配置与本机状态](#配置与本机状态) | [共享工具](#共享工具) |
| 调整登录与补登 | [认证生命周期](#认证生命周期) | [模型与验证码](#模型与验证码) |
| 更改图片匹配或资源下载 | [以图搜索](#以图搜索) | [媒体处理](#媒体处理) |
| 修改更新器或发行流程 | [更新与发行](#更新与发行) | [版本日志](../../changelog/README.zh-CN.md) |

## 命令入口

| 位置 | 职责 | 调用边界 |
| --- | --- | --- |
| [cmd/javdb/main.go](../../cmd/javdb/main.go) | 唯一官方二进制入口 | 将参数和标准流交给 `cli.Run`，返回退出码 |
| [cli/root.go](../../internal/cli/root.go) · [composition.go](../../internal/cli/composition.go) | 定义 Cobra 根命令、全局参数并注册子命令 | 具体命令放在 `internal/cli/<命令名>`，远程 JavDB 操作经公共 SDK |
| [cli/execution.go](../../internal/cli/execution.go) · [help.go](../../internal/cli/help.go) | 初始化日志、处理退出状态、本地化帮助 | 单项错误记录一次；批处理保留逐项诊断，根入口只汇总多项失败 |
| [environment](../../internal/environment) | `Streams` 持有标准流、终端状态与诊断出口 | 命令从当前调用取得输入输出，便于离线注入 |
| [session](../../internal/session) | `Options`、运行时配置、选线、设备、认证和 SDK 客户端装配 | 命令层不直接导入 `internal/javdb/appapi` 或 `protocol` |
| [command](../../internal/command) · [target](../../internal/target) | 共享实体命令构造、实体解析与查询 | `actor`、`series`、`maker`、`director`、`code`、`list` 各有入口；查询经 `entityQueries` 接口调用 session 或 SDK |
| [display](../../internal/display) | 影片、磁力与命名实体的文本投影 | 对查询结果做纯投影，远程请求交给 SDK |
| [logging](../../internal/logging) | 按调用装配 `slog`，以文本或 JSON 写 stderr | 使用完整级别名，诊断保留原始错误；密码、JWT 和认证请求体禁止进入输出 |
| [i18n](../../internal/i18n) | 按系统语言选择内嵌的英文、简体中文消息 | 按场景复用完整消息与选项说明，格式参数遵循 Go 规则并保留 `%w`；协议值、示例和机器记录由代码定义 |

## SDK 与协议

新增普通搜索条件时，先在 [query.go](../../sdk/javdb/query.go) 定义字段，再在 [search.go](../../internal/cli/search/search.go) 绑定选项，最后在 [buildSearchParams](../../internal/javdb/appapi/endpoint/search/params.go) 映射协议键。批量查询按值传递查询对象，每条记录单独填写关键词。

| 位置 | 负责的接口或数据 | 约束 |
| --- | --- | --- |
| [sdk](../../sdk)（`package javdb`） | `New` 离线构造 `*Client`，业务方法共用设备、token、代理和 `appapi.Client` | SDK 默认 `mirror`；`SelectHost` 显式探测；双语目录返回 `*tag.Taxonomy` |
| [sdk/javdb](../../sdk/javdb)（`javdbapi`） | 原生响应、分区、排序、周期及默认条数 | HTTP 超时和聚合分页上限由执行层应用，见[命名与常量](standards/README.md#命名与常量) |
| [movie](../../sdk/movie) · [entity](../../sdk/entity) · [list](../../sdk/list) · [library](../../sdk/library) · [media](../../sdk/media) | 公开请求、结果、观看状态及实体和媒体类别 | 调用方按需定义窄接口。例如 `imagesearch.MovieResolver` 只需要 `ResolveMovieNumberExact` 和 `GetMovie` |
| [appapi](../../internal/javdb/appapi) · [endpoint](../../internal/javdb/appapi/endpoint) | `New` 构造端点，以接收者方法实现 auth、browse、entity、lists、movie、rankings、route、search、user | 端点负责来源参数、宽容或精确番号解析；目录语言按请求隔离 |
| [appapi/client](../../internal/javdb/appapi/client) | 公共参数、认证状态、响应信封解码和错误映射 | 普通响应在业务解码前保留实际字节；媒体请求保持流式 |
| [appapi/model](../../internal/javdb/appapi/model) · [codec](../../internal/javdb/appapi/codec) | 来源协议标识、载荷结构和解码 | 来源专属字段留在模型或端点，公共领域类型归 SDK 叶包 |
| [protocol/httpx](../../internal/javdb/protocol/httpx) · [signature](../../internal/javdb/protocol/signature) | TLS 指纹传输和 X-JD v2 请求签名 | 各端点共享同一传输层；签名覆盖方法、路径、query、body 摘要、时间戳、nonce 与设备身份 |

| SDK 操作 | 返回值或副作用 |
| --- | --- |
| `Search` | `javdbapi.SearchResult.Data` 保留所有维度、分页字段及出错时已收到的内容 |
| `SearchMovies`、`SearchEntities` | 调用同一个端点，按维度投影结果。浏览、排行和片单展示读取 `Items` 中的 `Fields`，从 `Data` 取分页信息 |
| `GetMovieResponse` | 一次请求返回 `Movie`、`Data` 和 `Raw{StatusCode, Header, Body}`；原始响应体按私有数据处理 |
| `All…`、`FetchTaxonomy` | 前者聚合分页；后者获取双语目录，缓存与引用解析交给 session 和 storage |
| `AddMovieToList`、`RemoveMovieFromList`、`UpdateLibraryEntry` | 片单增删各提交一次；状态、评分与评论一次合并提交 |

## 输入与输出

| 阶段 | 实现 | 契约 |
| --- | --- | --- |
| 识别输入 | [classify.go](../../internal/record/classify.go) · [consumer.go](../../internal/record/consumer.go) | 依次识别图片文件头、严格 NDJSON、逐行文本。登录与密码提示单独读取输入 |
| 选择输出 | [output.go](../../internal/record/output.go) | 默认 TTY 用 `OutputHuman`，管道用 `OutputText`；`--json` 和 `--ndjson` 互斥。业务结果写 stdout，交互与诊断写 stderr |
| 校验记录 | [envelope.go](../../internal/record/envelope.go) | `javdb.pipeline/v1` 包含 `schema/kind/ref/id/data/meta`。JSON 或 NDJSON 信封写出前执行 `Envelope.Validate()`，拒绝非法 schema、kind 和引用 |
| 执行批次 | [Consumer](../../internal/record/consumer.go) · [BatchRunner](../../internal/record/runner.go) | `Concurrency > 0` 时并发处理、按输入顺序写出；`RunMany` 可将一项展开为多条。失败位置写错误信封，保留成功项，最终非零退出 |
| 兼容既有 JSON | [Producer](../../internal/record/runner.go) · [ListProducer](../../internal/record/producer.go) | 单项沿用命令结构，批量按数组输出。`Producer.RenderJSON` 复用本次产生的信封，未设置时使用 `LegacyJSON` |
| 传递资源 | [cli/assets](../../internal/cli/assets) | `assets list` 的资源管道逐行传递 `TYPE<TAB>URL`；下载成功后逐行输出本地路径 |

## 配置与本机状态

| 模块 | 数据 | 读写规则 |
| --- | --- | --- |
| [config/paths](../../internal/config/paths) | `~/.javdb-cli` 下的配置、线路、设备和标签路径 | 首次创建基线配置使用私有同目录临时文件，写入、同步、关闭后原子发布；并发读取只见完整文件，失败清理且保留已有文件 |
| [config/settings](../../internal/config/settings) | TOML 结构、默认值、环境变量和运行时合并 | 命令行参数 > 环境变量 > 文件 > 默认值。CLI 默认 `host=auto`；保存时在锁内合并修改并验证重试设置 |
| [settings.LoadFile](../../internal/config/settings/settings.go) · [LoadDocument](../../internal/config/settings/document.go) | 首次请求、基线文件与直接创建配置的命令 | 新建时中文系统用 `zh-CN`，其余用 `en`。已有文件沿用原设置，缺失 `lang` 时回退 `en`；`JAVDB_LANG` 只覆盖运行时 |
| [storage/device](../../internal/storage/device) | 设备标识与已登记设备凭据 | `LoadOrCreate` 复用公开 `device_uuid`；`FileStore` 以 `0600` 原子读写 `device.json`，缺失时由 SDK 登记并写回 |
| [session/authstore](../../internal/session/authstore) · [storage/auth](../../internal/storage/auth) | 默认账号、多账号凭据和登录挑战 | 前者打开存储，后者处理 JSON、账号解析、权限和临时文件替换；禁止在日志、错误、业务 JSON 或示例中泄露密码和 JWT |
| [storage/tags](../../internal/storage/tags) | 双语 `tag.Taxonomy` 缓存 | session 拉取远端目录；本地存储负责格式、路径、权限及自由格式标签解析 |
| [storage/route](../../internal/storage/route) | `route.json` 只存已验证的线路 URL | 严格解码并校验 URL，同目录临时文件同步后原子替换，权限 `0600`；排除代理、token、时间戳及测速历史 |

## 认证生命周期

| 时机 | 负责模块 | 行为 |
| --- | --- | --- |
| 发起请求 | [session/auth.go](../../internal/session/auth.go) | 个人命令预查凭据，公开查询可在无令牌时发起，是否接受匿名请求由上游决定。已保存凭据失效时默认提示登录 |
| 准备登录 | [cli/auth](../../internal/cli/auth) · [session/login.go](../../internal/session/login.go) | CLI 注入验证码回调；自动识别先准备模型再取题。`BeginLogin` 将挑战绑定到同一线路上下文，session 管理挑战与账号状态 |
| 自动阶段失败 | [retry](../../internal/retry) · [cli/auth](../../internal/cli/auth) | `Policy.Delay` 计算延迟，`Do` 调度首次操作与可取消等待。CLI 判断错误是否可恢复，先清旧挑战并报告等待时间，等待结束再取题 |
| 转人工 | [cli/auth](../../internal/cli/auth) | 拒绝恢复时返回原始错误；人工也失败时合并两阶段错误。展示错误携带恢复命令，由日志层输出 |
| 并发补登 | [session](../../internal/session) · [sdk/auth](../../sdk/auth) | 显式启用 `auto_relogin` 后，通过 `auth.WithRequestRecovery` 向签名传输注入一次共享补登。先持久化并发布 token，再重放被拒绝的 JavDB 请求 |
| 清理挑战 | [session/login.go](../../internal/session/login.go) | 已消耗且失败的挑战及时清理，未提交的有效挑战保留。登录成功后的清理失败单独返回 `LoginCleanupError`，保留有效 token |

## 模型与验证码

| 模块 | 职责 | 关键约束 |
| --- | --- | --- |
| [models](../../internal/models) | 嵌入受信清单，描述模型 ID、修订、用途、适配器和平台运行库 | 安装记录只描述结果，用途绑定写入 `[models.use]`。CLI 发行清单只描述 CLI 资产 |
| [models/manager.go](../../internal/models/manager.go) | 从固定来源下载、解包、原子发布目录 | 网络请求时解析代理，十分钟期限覆盖响应体。核对字节数与摘要，动态库解包后独立验证；检查安装时复核文件，并发删除返回错误 |
| [models](../../internal/models) 本地资源 | 模型、共享运行库、临时下载分别位于 `models/`、`runtimes/`、`cache/model-downloads/` | 三者均在 `~/.javdb-cli` 下，移除模型时保留共享运行库与用途选择 |
| [models/onnx](../../internal/models/onnx) | `onnxruntime_purego v1.23.0` 加载 ONNX Runtime `1.23.2` | 张量依赖包级引擎，会话独占至调用方关闭；输出维度从原生结果读取。无 CGO 构建，运行无需 Python，Linux 启动依赖 glibc，容器使用 Debian |
| [captcha](../../internal/captcha) | `Open` 按清单选择适配器，`Loader` 注入加载函数，`Recognizer` 约定识别与关闭 | 加载器和识别器有编译期接口断言。前台登录与补登共用 `captchaLoader` 接口，每轮自动阶段复用模型实例，结束后释放 |
| [captcha/ddddocr.go](../../internal/captcha/ddddocr.go) | GIF 首帧、Lanczos 重采样、灰度归一化、CTC 最大路径解码 | 固定五位 `a-z`。编码上限 2 MiB；解码前和缩放分配前分别检查 1,048,576 像素上限，缩放与采样均取首帧实际区域 |
| [平台构建检查](../../scripts/test-build-platform.sh) | Linux、macOS、Windows 的 amd64 和 arm64 支持原生适配器 | 其他目标保留 CLI 构建，加载时报告系统及架构；脚本用 `linux/riscv64` 验证 |

## 以图搜索

| 阶段 | 实现 | 输入与结果 |
| --- | --- | --- |
| 读取 | [reversesearch/image](../../internal/reversesearch/image) | 本地路径、URL 或 stdin；按文件头识别 JPEG、PNG、WEBP，流式限制 8 MiB。错误区分 input、download、status、format、size、cancel |
| 选源 | [session/reversesearch.go](../../internal/session/reversesearch.go) | 解析 `[reverse_search]`，展开并脱敏请求头中的 `${ENV:NAME}`，通过 `imagesearch.Cache` 注入本地缓存。SDK 不读取 CLI 目录 |
| 缓存 | [reversesearch/cache](../../internal/reversesearch/cache) | 键由来源和原图摘要组成，默认保留 30 天；原子写入，权限 `0600`，损坏显式报错 |
| 上传 | [reversesearch/provider](../../internal/reversesearch/provider) | 内置 AVScan 与自定义 HTTP 服务使用 multipart 字段 `file`。默认最多请求三次，重试前分别等待 30、60 秒 |
| 匹配 | [sdk/imagesearch](../../sdk/imagesearch) | `LinkCandidates` 经 `ResolveMovieNumberExact` 严格匹配番号。补登仅重放失败的 JavDB 请求，保留成功页与候选，避免重复上传 |

## 媒体处理

| 阶段 | 实现 | 保证 |
| --- | --- | --- |
| 发现与探测 | [sdk/media.go](../../sdk/media.go) · [ProbeAssets](../../sdk/media_probe.go) | SDK 获取详情并装配下载；固定数量的工作协程按类型和 URL 去重，按输入顺序返回，单项失败保留元数据缺失状态 |
| 获取与校验 | [internal/media](../../internal/media) | 通过流式获取回调处理图片和 HLS，图片按需做 XOR 还原，HLS 分段解密并校验分段、编码和最终文件。载荷写入临时文件，内存仍包含当前 PES 和 sample、moov 元数据 |
| MP4 封装 | [mp4_stream.go](../../internal/media/mp4_stream.go) | Fast Start；每段一个 H.264 PID、至多一个 AAC-LC PID。每个 ADTS 帧一个原始块，支持单声道与双声道，忽略 timed ID3 |
| TS 保留 | [ts_validate.go](../../internal/media/ts_validate.go) | 按 TS 规则验证结构和视频时间戳，独立于 MP4 的音轨限制 |
| 发布 | [common/atomicfile](../../internal/common/atomicfile) | 校验成功后在同一文件系统内以 `LinkNoReplace` 原子发布，保护已有目标。调用方负责创建目录、清理临时文件及输出结果 |

## 共享工具

| 包 | 提供 | 留给调用方 |
| --- | --- | --- |
| [common/jsonx](../../internal/common/jsonx) | `ObjectArray`、`ObjectSlice`、`RawString`、`MarshalLine` | `MarshalLine` 关闭 HTML 转义，只追加一个换行；把编码错误交给调用方，输出由命令层负责 |
| [common/scalar](../../internal/common/scalar) | `String`、`Int64` | CLI 浮点截断、协议前缀数字、各领域布尔值判定保留在对应模块 |
| [common/proxyutil](../../internal/common/proxyutil) | 为图片读取、反搜服务构造 HTTP(S)、SOCKS4/4a/5/5h 传输 | 调用方解析配置、决定何时联网。通用包保持单向依赖，避免引入 CLI、SDK 或协议层 |

## 更新与发行

| 位置 | 职责 | 关键约束 |
| --- | --- | --- |
| [buildinfo](../../internal/buildinfo) · [releaseversion](../../internal/releaseversion) | 链接时注入版本、提交和构建时间；校验稳定标签 `vX.Y.Z` | 开发构建保留开发默认值 |
| [cli/update](../../internal/cli/update) · [update](../../internal/update) | CLI 转换参数和输出；`Coordinator.Execute` 编排更新 | 根包保留协调器与最小依赖接口，直接使用 [model](../../internal/update/model) 的 `Request`、`Result` |
| [source](../../internal/update/source) · [release](../../internal/update/release) | 识别安装来源；查询 GitHub Release、解析 SemVer、处理 HTTP | 按 Homebrew、Go 安装或发行包分流，CLI 命令层不猜测安装渠道 |
| [manifest](../../internal/update/manifest) · [archive](../../internal/update/archive) | 验证 `javdb.release-manifest/v1` 签名、来源、版本、平台与文件完整性 | 验证通过后才允许执行候选程序或替换安装 |
| [process](../../internal/update/process) | 解析路径、执行命令、校验候选程序、按平台替换 | 包管理器命令和发行包安装分别由协调器调度 |
| [scripts/releasenotes](../../scripts/releasenotes) | 分派 `validate`、`audit`、`render`、`sync-history` | 版本化 changelog 是发布说明的唯一来源；历史 Release 仅显式同步 |
| [scripts/internal/releasenotes](../../scripts/internal/releasenotes) | `model` 共享数据，`github` 封装 REST，`audit` 生成审计报告 | `document` 解析与渲染版本日志，`history` 同步历史版本 |
| [classify-change-scope.sh](../../scripts/classify-change-scope.sh) | 根据路径决定质量、平台和容器检查范围 | 路径策略集中在 [ci-change-scope.gitignore](../../.github/ci-change-scope.gitignore) |

# 架构说明

## 总体流程

`cmd/javdb/main.go` 是唯一官方二进制入口，只负责把进程参数和标准流交给
`internal/cli.Run` 并返回退出码。`internal/cli` 的根包（`root.go`）直接组装最终
Cobra 命令树并实现 `Run`；命令域位于 `internal/cli/*`（每个真实命令一个
同名目录），调用期数据由 `environment` 提供，配置/SDK client/认证生命周期由
`session` 提供，认证文件由 `session/authstore` 提供，纯结果投影由 `display` 提供，
六实体查询用例由 `target` 提供。远程 JavDB 操作只能通过公开 `sdk/`（声明为
`package javdb`）调用；`sdk` 构造 `internal/sources/javdb` 的具体源，源持有共享 transport 并实现公共领域契约。

```text
cmd/javdb → internal/cli (root.go → commands/*) → sdk (public; package javdb)
                         ├── environment              （RootOptions + Streams）
                         ├── session → config/{paths,settings} + storage/route + sdk
                         ├── session/authstore → storage/auth
                         ├── display                   （movie/magnet/named 纯投影）
                         ├── target                   （六实体查询用例）
                         └── internal/common/{jsonx,scalar}（纯 JSON/标量）
sdk → internal/sources/javdb（领域适配器 → appapi/client/model/codec/endpoint/*）
                              └── internal/sources/javdb/protocol/{httpx,signature}
session → sdk.Tags().Fetch + internal/storage/tags（远程目录与本机缓存分离）
internal/sources/javdb → internal/media（流式媒体处理与发布）
```

`config`、`storage` 与 `update` 负责本机状态或显式更新，而不是终端输出或远程协议。
CLI 可以通过 `session`、`session/authstore` 和对应命令域使用它们完成账号、配置和
update 命令；CLI 命令包不应直接导入 `internal/sources/javdb/appapi` 或
`internal/sources/javdb/protocol/*`。

## 包职责

### `cmd/javdb`

二进制 `main` package。不得承载命令逻辑、配置读取或 API 构造。

### `internal/cli`

CLI 只保留命令树、执行入口和依赖装配，以及各真实命令或命令组的目录。
`root.go` 定义根命令与全局 flag，`composition.go` 装配命令树，
`execution.go` 管理日志初始化和退出码，`help.go`
本地化 Cobra 帮助。`actor/series/maker/director/code/list` 分别保留自己的命令入口；
共享构造逻辑归 `internal/command`，远程操作统一经过公开 `sdk/`。

共享机制按模块级 owner 分工：

- `internal/environment`：标准流、终端状态和调用期诊断出口。
- `internal/session`：配置解析、选线、SDK 装配、默认账号及一次自动重登；
  `session/authstore` 打开本机账号存储。个人命令提前检查凭证，公开查询允许匿名。
  默认拒绝失效凭证并提示登录；显式开启 `auto_relogin` 后才重登一次。
  `BeginLogin` 将人工与 OCR 登录的挑战固定为同一线路上下文；CLI 注入验证码登录回调，
  模型准备先于取题，成功 token 仍由认证状态所有者持久化与发布。
  并发操作共享重登结果，token 成功持久化后重试失败操作。
- `internal/record`：`javdb.pipeline/v1`、管道输入、输出模式与有序批处理。
- `internal/display`：影片、磁力和实体的文本投影及展示。
- `internal/target`：实体解析与共享查询用例，通过 SDK 窄能力接口执行。
- `internal/logging`：调用期 `slog` logger，stderr text/JSON 格式、完整级别名和统一错误出口。
- `internal/i18n`：嵌入的 `en.json` / `zh-CN.json` 文案、系统语言选择与格式参数。
  条目按使用场景命名，完整消息与共享 flag 说明各自复用；协议值、命令示例和纯记录格式由代码持有。
  不改变 API 的 `lang` 配置；格式参数沿用 Go 规则，保留 `%w` 错误链。

单项失败只记录一次；批处理逐项记录并返回带失败数量的结果，根入口只输出多项汇总。
机器结果继续写 stdout，完整原始错误作为诊断字段保留，账号凭证和认证请求体保持私密。
图片反搜先取得 provider 候选，再通过 `imagesearch.LinkCandidates` 关联；
session 通过 `auth.WithRequestRecovery` 向签名 transport 注入认证恢复。重登只重试
被拒绝的 JavDB 请求，已成功的页、候选查询和 provider 上传保持原样。

### `sdk/`（`package javdb`）

根包负责 `New(options...)` 与源装配，构造保持离线。`Movies`、`Entities`、`Lists`、
`Library`、`Tags`、`Rankings`、`Auth`、`Media`、`ImageSearch`、`Routing` 提供公共
叶包中的领域能力。调用方按需依赖 `movie.Reader`、`movie.Searcher` 等窄接口。
叶包定义实际使用的具名请求、影片、实体、片单、评论和资源模型；
源内 ID 直接贯穿查询与写入。`Fields` 保留源对象，页结果 `Data` 保留所有维度与元数据。
CLI 在 session/display 的展示边界转换完整字段，保持 JSON、pipeline 与记录语义。

`Movies.Get`、搜索与评论单页操作各执行对应请求；显式 `All` 方法沿用现有分页聚合。
`Lists.AddMovie/RemoveMovie` 各提交一次；`Library.UpdateEntry` 合并提交状态、评分和评论。
`Auth` 只承载远程登录能力与共享 token/device 状态，模型、挑战文件、持久化和恢复归 session。
`Tags.Fetch` 返回 `tag.Taxonomy`，session/storage 管理磁盘目录和标签引用解析。
媒体使用 `media.Asset`、`Metadata` 和 `AssetWithMetadata`；图片搜索的 `imagesearch.Request`/
`Response` 表达 provider 上传，`LinkOptions`/`LinkResult` 表达候选关联。

`sdk/javdb` 定义原生接口、请求及响应。搜索分区、筛选、浏览、实体作品过滤及评论条数
等原生参数由这个包持有。原生搜索返回 `native.SearchResult`，`Movies` 仅投影 `movies` 维度，
`Data` 保留所有维度及分页元数据；通用影片搜索继续返回 `movie.Page`。
`JavDB().GetMovie` 在同一次真实请求上生成 `Data`、
`Raw{StatusCode,Header,Body}` 和通用 `Movie` 投影。HTTP、业务、解码和读取错误保留
响应及错误链；原始体属于私有数据，错误消息与日志避免附带响应体。

### `internal/sources/javdb`

源 Client 显式组合一个签名 transport 与各端点，并内嵌 `sdk/javdb.Client`。
九个能力 client（如 `movieClient`、`entityClient`）与独立的 `hostSelector` 在结构体中
内嵌对应公共接口，声明与方法按领域文件组织；接口全部方法由
具体 receiver 显式实现，内嵌字段仅标明实现关系，运行时调用由显式方法完成。
能力 client 共享 token、设备、host、代理和请求策略；`hostSelector` 执行独立的启动探测。
`entityClient` 实现 `native.EntityService`，包含源专属解析及 `FilmographyReader` 作品查询。
源实现依赖 `sdk/*` 叶包，根 SDK 只负责构造。
观看状态、实体与媒体类别归对应 SDK 叶包；JavDB 分区、排序、周期和查询默认条数
归 `sdk/javdb`。HTTP 超时与聚合分页上限由执行层应用，来源协议标识归 `appapi/model`
或对应 endpoint；具体取舍遵循[命名与常量](../agent/standards/naming.md)。
公开 SDK 与内部均采用本次破坏性设计，旧扁平方法、旧路径及兼容桥已移除。

- `appapi/client`：签名 HTTP、公共参数、认证状态、信封解码和错误映射；普通 API 响应
  在业务解码前保留实际字节，媒体 fetch 保持流式。
- `appapi/endpoint/{auth,browse,entity,lists,movie,rankings,route,search,user}`：
  具体协议操作、来源参数及宽容/精确番号解析；目录语言按请求隔离。
- `appapi/model`、`appapi/codec`：来源 wire 配置、载荷与解码；公开领域类型由 SDK 叶包定义。
- `protocol/httpx`、`protocol/signature`：TLS 指纹 transport 与请求签名。
- `internal/media`：通过 fetch callback 复用流式图片/HLS处理、XOR/解密、媒体校验、
  spool 与 no-replace 原子发布。具体源的媒体领域负责获取详情、探测与下载装配。

媒体继续沿用三层校验、H.264/AAC-LC Fast Start MP4、TS 保留模式、临时文件清理和
已有目标保护。MP4 每段一个 H.264 PID、至多一个 AAC-LC PID，每 ADTS 帧一个 raw
block，AAC 支持单声道和双声道；timed ID3 忽略。TS 保留自身的验证规则。
Probe 使用固定 worker，按 Type+URL 去重并保留输入顺序，单项失败保持元数据缺失。
峰值内存仍含当前 PES、sample/moov 元数据；payload 经 spool 保存。

### `internal/config`

根目录不建立 Go package；`config/paths` 负责配置目录、config/route/device/tag 路径，
并以同目录临时文件写入、`Sync`、关闭后 no-replace 原子发布、私有权限和失败清理安全创建
首次基线配置（并发调用方只会看到完整文件，且不覆盖已有配置），
`config/settings` 负责 TOML schema、默认值（`host` 缺省为 `auto`）、环境变量和运行时
合并。调用方直接依赖两个子包。配置优先级必须维持为命令行 flag > 环境变量 > 文件 > 默认值。

### `internal/common/{jsonx,scalar,atomicfile}`

纯底层转换与文件原语，根目录不建立 package：`jsonx` 提供 `ObjectArray`/`ObjectSlice`/
`RawString`/`MarshalLine`（`MarshalLine` 保证 SetEscapeHTML(false) 且恰好一个尾随
换行），`scalar` 提供 `String`/`Int64`。这些包不接收 `io.Writer`、不写输出、不含 CLI
文案、不吞编码错误，也不反向依赖 CLI/SDK/App API/config/update。CLI 浮点截断、
App API 前缀数字解析、各领域 truthy 规则、CLI 文案、密码输入、HLS、分页和错误降级
必须留在对应领域，不在此目录继续堆叠通用 helper。
`atomicfile.LinkNoReplace` 只提供同文件系统内的原子 no-replace 硬链接，供 CLI
图片自动命名与 media 的 TS/MP4 发布共享；它不负责目录创建、临时文件清理或输出文案。

### `internal/storage/auth`、`internal/storage/tags` 与 `internal/storage/route`

分别保存多账号认证状态、公开标签目录缓存与自动选线路由缓存。`auth` 按 model/store/
file/resolve 拆分，负责 JSON、临时文件替换、权限和默认账户；`tags` 使用 `tag.Taxonomy`，
负责 taxonomy 格式、缓存路径、权限和自由格式 tag 解析；`storage/route` 负责
`route.json` 的严格 JSON load、URL 校验与同目录临时文件 + Sync + 原子替换写入（`0600`），
只保存已验证的 host URL，不保存 proxy/token/时间戳/测速历史。认证数据包含密码和
JWT，任何调用路径都不得将其输出到日志、错误、JSON 或文档示例中。

### `internal/models` 与 `internal/captcha`

`models` 管理随 CLI 嵌入的受信资源清单、固定来源下载、完整性校验、归档解包和原子目录发布。
清单包含模型 ID/修订、用途、适配器以及各平台运行库。`models/`、`runtimes/`、
`cache/model-downloads/` 在 `~/.javdb-cli` 下分别归属模型、共享运行库与临时文件。
安装记录只记录安装结果，受信定义始终来自嵌入清单；用途绑定属于 `config.toml` 的 `[models.use]`。
下载按清单字节数和摘要验证，解包后的动态库使用独立受信摘要；检查安装状态时复核实际文件。
下载代理延迟到网络请求时解析，十分钟下载期限覆盖响应体读取。最终安装检查发现并发删除时返回明确错误。
现有 `javdb.release-manifest/v1` 继续只描述 CLI 发布资产。

`models/onnx` 在模型功能目录内封装原生推理，通过 `onnxruntime_purego v1.23.0` 加载 ONNX Runtime `1.23.2`，
保持无 CGO 编译，生产运行无需 Python。purego 的 Linux 二进制依赖 glibc 加载器，
包括基础命令启动；此项兼容变化已明确采用，容器继续使用既有 Debian 基镜像。
该绑定的张量构造依赖包级引擎，适配层在模型会话
生命周期内独占引擎；调用方按使用周期关闭会话。实际输出维度由原生结果读取。

`captcha.Recognizer` 定义识别与关闭资源的契约，`captcha.Open` 根据受信模型的适配器
选择具体实现，`captcha.Loader` 将加载函数适配为可注入的加载器。
`ddddocrRecognizer` 在同一功能包的 `ddddocr.go` 中实现识别接口，负责 GIF
首帧、调色板最近邻缩放、灰度归一化，以及固定五位 `a-z` 的 CTC 最大路径解码。
普通文档 OCR 或其他模型的预处理和解码由各自实现负责，通用安装器保持独立。
`cli/auth` 在登录结构体中显式持有 `captchaLoader` 接口字段，构造时注入具体加载器；
前台登录和自动补登均通过该字段加载模型，使用 `captcha.Recognizer` 完成一次识别并释放资源。
加载器与识别器的具体实现均有编译期接口断言。`session` 继续拥有挑战及账号状态。
GIF 源图及缩放结果分别限制为 1,048,576 像素，编码数据上限为 2 MiB；源图预算在解码前检查，
缩放预算使用首帧实际尺寸，在分配前检查，保持宽度计算和像素采样采用相同区域。
人工恢复失败合并原始错误，恢复命令由日志层实际消费的展示错误携带。
认证成功后清理失败通过 `LoginCleanupError` 单独报告，自动补登先持久化并发布有效 token；
已消耗且失败的挑战及时清理，未提交的有效挑战继续保留。

ddddocr 适配器与 ONNX 绑定按构建约束覆盖 Linux、macOS、Windows 的 amd64/arm64。
其他目标保留 CLI 构建，加载该适配器时返回包含目标系统与架构的错误；
`scripts/test-build-platform.sh` 继续使用 `linux/riscv64` 验证非发行目标构建。

### `internal/buildinfo`

保存 linker 注入的版本、提交和构建时间。开发构建保留明确的默认值，不伪造
发布版本。

### `internal/reversesearch`

独立反搜 domain，分为四层：`image`（本地路径/URL/stdin 的原始图片读取，
JPEG/PNG/WEBP magic 与 8 MiB 流式边界，错误分 input/download/status/
format/size/cancel stage）、`provider`（内置 AVScan 与声明式外部 HTTP
adapter，统一 multipart `file` 响应协议、三次总请求与 30/60s 退避）、
`cache`（本机文件缓存，source + 原图 SHA-256 key、30 天 TTL、原子 0600、
损坏显错）、以及 SDK 层的严格番号联动（`Movies().ResolveNumberExact`）。CLI 负责
解析 `config.toml` 的 `[reverse_search]`（含 `${ENV:NAME}` header 展开与
脱敏）并以 `imagesearch.Cache` 接口注入本机缓存；SDK 不读取
`~/.javdb-cli`。

### `internal/record`

`javdb.pipeline/v1` 机器协议核心：typed envelope（schema/kind/ref/id/data/
meta）、严格 NDJSON 与逐行文本解码、输入分类（图片 magic → NDJSON → 文本）、
输出模式（TTY 默认 OutputHuman 人类文本 / 非 TTY 默认 OutputText 稳定记录流 /
显式 --ndjson/--json 互斥，单/批 JSON cardinality）、批处理执行（顺序保持、
原位错误信封、最终非零；Concurrency > 0 时按输入并发并保序写出）、
Consumer/BatchRunner/ListProducer 三件套把只读/状态命令统一接入。RunMany
支持单项 fan-out（如 movie 搜索按影片展开）。Producer 可选的 RenderJSON
消费本次 Produce 已生成的 envelopes，保留命令既有的 legacy JSON shape 并避免
重复请求；未设置时继续使用 LegacyJSON fallback。命令不
复制解析逻辑；所有 `OutputJSON` / `OutputNDJSON` envelope 在序列化前必须通过
`Envelope.Validate()`，无效 schema、kind 或 ref/id 不得写出；`auth login` 与密码提示排除通用 stdin。

### `internal/update`

根包只保留 `Coordinator`、其最小依赖接口（`interfaces.go`）与测试，不再 alias
子包类型或保留 forwarder；`Execute` 直接使用 `update/model` 的 `Request`/`Result`。
实现按职责位于 `update/model`（公开类型）、`update/release`（GitHub Release、SemVer
和 HTTP）、`update/source`（安装来源）、`update/archive`（archive/checksum/安装）与
`update/process`（命令执行、候选二进制校验、平台替换和路径解析）。`internal/cli`
只翻译 `javdb update` 的 flag 和输出，不直接下载资产或猜测包管理器归属。

### `scripts/releasenotes`

`scripts/releasenotes/main.go` 只保留命令入口和子命令分派（validate/audit/render/
sync-history）；核心实现位于
`scripts/internal/releasenotes/{model,github,audit,document,history}`：model
保存跨包数据模型，github 封装 REST 边界，audit 生成审计报告，document 负责 changelog
解析/渲染，history 负责显式历史 Release 同步。版本化 changelog 是唯一发布说明来源，根 command 不再
有 compat wrapper。CI 变更范围由 `scripts/classify-change-scope.sh` 读取 `.github/ci-change-scope.gitignore` 判定；路径策略保持为数据文件，不建立 Go package。

## 目录约定

目录与 pixiv-cli 采用相同的高层语义：`cmd/` 是入口，`internal/cli/` 是用户
适配层，顶层 `sdk/` 是公开 SDK（`package javdb`），`internal/<domain>/` 是协议/领域实现，
`internal/common/` 是纯共享转换，`internal/storage/` 是本机持久化，
`scripts/internal/releasenotes/` 是 release-note 工具的领域实现，
`docs/maintainers/` 是开发者权威文档。JavDB 没有 MCP、独立下载器
服务或 Rust 组件；本地影片资源写入由源媒体领域负责，处理实现位于`internal/media`，
不能为了目录对称创建空层。

SDK 与源的契约以公共领域类型为准，旧路径和冻结签名桥已移除。CLI 层的本机账号、
配置、设备标识、线路及标签缓存继续沿用原格式；session 通过明确的领域调用执行认证
恢复与持久化。SDK 破坏性变更同步实际消费者、行为测试和迁移指南。

## 修改路由

- 改 CLI 命令、flag、输出或配置语义：同步更新两个 locale 的 CLI reference、README 和 `skills/javdb-cli/`。
- 改公开 SDK：同步更新两个 locale 的 SDK 文档与架构说明。
- 改 API adapter 或协议行为：补充聚焦测试，并检查根 Client/`sdk` 是否需要暴露相应契约。
- 改构建、资产、Homebrew 或 Release：同步更新开发指南、workflow 测试和 README 安装说明。
- 改 CLI/common/App API/update/config/storage/release-note 的目录边界：同步本页和 `development.md`；只有用户可见契约改变时才更新 public docs、README 或 changelog。

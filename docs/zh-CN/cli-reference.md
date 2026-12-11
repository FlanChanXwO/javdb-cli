# javdb CLI 参考

Go SDK 现使用具名领域入口；CLI 命令、JSON、管道记录和已有账号、配置数据继续沿用现有格式。见 [SDK 迁移指南](sdk.md#破坏性迁移)。

[文档导航](index.md) · [English](../en/cli-reference.md)

本文是 `javdb` 二进制的公开命令契约。自动化前先运行
`javdb <command> --help`；已安装版本的 help 才是精确可用 flag 的依据。

## 全局参数与配置

所有远程命令都接受以下持久参数：

| 参数 | 说明 |
| --- | --- |
| `--proxy URL` | 仅本次调用使用的 HTTP(S) 代理。 |
| `--host auto\|mirror\|main\|URL` | 仅本次调用选择的 App API 主机；`auto`（默认）立即复用验证成功的缓存线路，仅在验证失败时从 startup 候选中重选最快主机。 |

配置优先级依次为命令行参数、环境变量、`~/.javdb-cli/config.toml`、内置默认值。以下
命令会修改本机配置，应明确执行：

```bash
javdb config path
javdb config get [KEY]
javdb config set KEY VALUE
javdb config unset KEY
```

支持的键为 `host`、`https_proxy`（或 `proxy`）、`auto_relogin`、`lang`、`log_level`、`log_format`、
`assets.probe.enabled`、`assets.probe.concurrency`、`models.use.captcha`，以及 `reverse_search` 标量（`reverse_search.default_source`、
`reverse_search.cache`、`reverse_search.cache_ttl`、`reverse_search.retries`、
`reverse_search.retry_wait`、`reverse_search.request_timeout`）。默认关闭
`auto_relogin`；显式开启后，过期 JWT 才可能使用默认账号已保存的密码重登一次。

`config get` 无 key 时在 TTY 打印常用键，非 TTY 从 stdin 读取 key 批处理。
TTY 下显式的 `--json` 优先于人类可读快捷路径，输出由 `config_key` 信封组成的
JSON 数组；`--ndjson` 为每个展示键输出一个信封。每个信封以 key 作为 `ref`，值放在
`data.value`，并沿用按 key 输出时的代理凭据脱敏规则。`config get`/`config unset` 也
接受管道传入的 `config_key` 信封或纯文本 key 行。`config set` 始终使用两个显式参数，
绝不读 stdin。反搜 source 由用户在 TOML `[[reverse_search.sources]]` 手工编辑，见「以图搜番」。

需要 JavDB 客户端的命令会在配置缺失时创建只含常用键的 `~/.javdb-cli/config.toml`。
本机 `model list/install/remove` 读取配置，`model use` 保存显式用途选择。help、裸/父命令、`--version`、completion、参数校验失败以及缺失配置上的 `config unset` 都不会创建
或覆盖它。默认 `host` 为 `auto`：构造 JavDB 客户端时，CLI 先用一次签名 `/startup` 请求验证缓存
线路，仅在验证失败时才重跑全量发现，并把新主机持久化到 `~/.javdb-cli/route.json`（mode
`0600`，只保存已验证的 host URL）。损坏缓存、重选失败或写入失败都是显式错误，绝不静默回退。
固定为 `mirror`、`main` 或绝对 URL 即可完全绕过线路发现。

## 本机模型

为自动登录提前准备资源：

```fish
javdb model list --json
javdb model install ddddocr/common-old@r1
javdb model use captcha ddddocr/common-old@r1
```

四个子命令均支持 `--json`。`list` 展示可用模型、用途、模型与运行库各自的安装状态、
当前选择及资源路径。`install` 准备指定模型修订及共享运行库，`use` 单独保存用途选择，
也可选择尚未安装的受信修订。`remove` 保留用途绑定和共享运行库；下次需要该模型时再次准备。

删除模型修订：

```fish
javdb model remove ddddocr/common-old@r1
```

缺省验证码模型为 `ddddocr/common-old@r1`。显式选择写入：

```toml
[models.use]
captcha = "ddddocr/common-old@r1"
```

可用 `config get/set/unset models.use.captcha` 查看、选择或恢复缺省值。资源路径为：

| 路径 | 内容 |
| --- | --- |
| `~/.javdb-cli/models/ddddocr/common-old/r1/` | `model.onnx`、`charset.json` 和安装记录。 |
| `~/.javdb-cli/runtimes/onnxruntime/1.23.2/<系统>-<架构>/` | 独立共享的原生运行库，平台名使用 Go 的系统和架构名称。 |
| `~/.javdb-cli/cache/model-downloads/` | 下载、校验与解包期间的临时文件；结束后清理本次文件。 |

可信清单随 CLI 发布，固定模型修订、资源来源和完整性摘要。新增模型通过升级 CLI 获取；
下载内容在解包或加载前完成校验，校验失败保留已有可用资源。模型下载使用当前 proxy 配置，
支持 HTTP(S) 与 SOCKS5 代理。生产识别直接加载 ONNX Runtime，运行环境无需 Python。
下载代理仅在实际下载时校验。每次下载的十分钟期限覆盖响应体读取，文件大小须与清单一致。
错误响应正文最多读取 1 MiB，超限时明确报告诊断内容不完整。
已安装的模型、字符表和动态库按受信文件摘要校验实际内容。
OCR 支持 Linux、macOS、Windows 的 amd64 与 arm64。其他构建目标保留人工验证码登录，
加载 ddddocr 适配器时返回包含目标平台的明确错误。
Linux CLI 启动需要 glibc，包括基础命令；项目容器使用 Debian。

## 登录与本机状态

```bash
javdb auth login [-u USER] [-p PASS] [--use] [--manual-captcha]
javdb auth login --ocr --json [--credentials-file PATH]
javdb auth list
javdb auth use USER_ID
javdb auth remove USER_ID
javdb auth check [--json]
```

- 省略 `-u` 或 `-p` 时交互输入；TTY 密码不会回显。
- 普通登录默认本地 OCR，按固定五位小写字母解码。模型和运行库在取验证码前准备：
  TTY 缺少资源时询问安装，非 TTY 自动安装。文本模式拒绝安装后使用人工输入，
  `--ocr --json` 拒绝后退出并提供人工入口。
- `--manual-captcha` 从 stderr 显示的图片路径读取人工答案，跳过模型准备。
  成功登录后清理挑战；失败保留原账号。
- `--ocr --json` 一次完成自动登录，复用默认账号或授权凭据文件，成功返回 `signed_in`。
  每次最多识别、提交一次；失败退出非零。未提交且仍有效的挑战同时返回
  `captcha_required` 的两阶段恢复字段。上游拒绝后的自动化调用通过 `auth login --json`
  获取新挑战；TTY 用户明确选择人工恢复后才重新取题。
- 交互终端的识别或提交失败会保留原因并询问人工恢复；`--ocr --json` 使用机器结果模式。
  `--ocr`、`--manual-captcha`、`--challenge/--captcha` 互斥，`--manual-captcha` 使用文本模式。
- GIF 预处理最多接受 2 MiB 编码数据，源图和缩放结果分别最多 1,048,576 像素。
  超限时返回错误并沿用人工恢复流程；无效 host/proxy 参数在模型准备前报错。
- `auth login` 与 `auth check` 不会打印 JWT。
- 账号数据位于 `~/.javdb-cli/auth.json`；支持 POSIX 权限的平台使用 `0600`，Windows
  不以相同方式公开 POSIX mode bits。
- `auth use` 会修改默认账号，`auth remove` 会删除账号；两者都是明确状态变更。

### AI 两阶段登录

```bash
javdb auth login --json
javdb auth login --challenge CHALLENGE_ID --captcha USER_CODE --json
```

第一次调用退出 0，返回 `status: "captcha_required"`、`challenge_id`、`image_path`
和 `expires_at`。AI 展示本地图片，等待用户在聊天中回复验证码。第二次调用保存账号后
退出 0，返回 `status: "signed_in"`、`user_id` 和 `username`。两次调用均直接结束，
全程输出中保留账号身份信息，并保护密码和 JWT。

第二次调用复用默认账号及已保存密码。首次登录时，在第二次调用附加
`--credentials-file PATH`：私有 JSON 文件包含 `username` 和 `password`，也接受
`account` 作为 `username` 的别名。AI 直接将已授权文件路径传给 CLI，由进程读取内容。
原有用户名和密码参数继续可用。
恢复失败的 OCR 挑战时，沿用原调用的 `--credentials-file PATH`。

host、proxy 在获取验证码时确定，提交时沿用已记录的线路、代理和设备，支持跨进程继续。
状态和图片保存在 `~/.javdb-cli/login-challenges/`，POSIX 系统下目录权限为 `0700`、
文件为 `0600`；挑战状态只保存协议上下文。成功后清理挑战；提交已过期的挑战时也会清理，
过期或上游拒绝验证码后重新获取。失败时保留原账号；`--use=false` 沿用已有默认账号选择规则。
已消耗的挑战也会在提交被拒绝或持久化失败后清理。

所有 JavDB 业务命令统一携带默认账号 token。没有 token 时，公开查询继续匿名访问；
个人列表、TOP250 与写操作提前检查登录。匿名请求被拒绝时，提示运行 `javdb auth login`；
已有凭证失效时提示重新登录，显式开启 `auto_relogin=true` 后才自动重登一次。
新 token 成功持久化后重试失败操作，并发调用共享重登结果；成功项和反搜图片上传保持原样。

密码重登遇到服务端的 `UpgradeRequired` 验证码要求时，共享一次本地 OCR 登录，
资源准备与人工恢复规则沿用普通登录。非 TTY 失败退出非零，诊断包含人工恢复入口；
未提交的有效挑战可继续使用。新 token 持久化成功后才发布给并发调用。
关闭 `auto_relogin` 时继续提示显式登录。
认证成功后若挑战清理失败，新 token 仍会保存并发布，同时明确返回清理错误。
验证码提示写 stderr，业务结果继续写 stdout；定时执行交给用户的 cronjob 或外部程序。

`auth check` 通过服务端验证当前 token，直接报告验证结果。检查失败退出 1，
包括 `--json` 的 `ok=false` 情况；网络与上游错误完整保留。图片下载和反搜 provider
请求只使用各自的认证。密码和 JWT 应保持私密。

### 诊断日志与界面语言

`--log-format text|json` 选择 stderr 日志格式（默认 text），
`--log-level debug|info|warning|error` 选择级别（默认 info）。flag 优先于
`log_format` / `log_level` 配置。级别完整显示 DEBUG、INFO、WARNING、ERROR。
文本包含本地时间、命令和源码位置；JSON 每行一个对象。`NO_COLOR` 关闭终端着色。
每项失败只记录一次，多项失败另有数量汇总；命令结果与既有 JSON/NDJSON schema 继续写 stdout。

帮助、flag 说明、交互、状态与错误提示来自内嵌的英文及简体中文 JSON 文案。
依次读取 `LC_ALL`、`LC_MESSAGES`、`LANG`，`C`/`POSIX` 使用英文；环境未指定时，
macOS/Windows 读取用户首选界面语言。中文选择简体中文，其他未覆盖或未取得的语言使用英文。
API 的 `lang` / `JAVDB_LANG` 保留原有含义。命令语法、字段名和上游诊断原文保持原样。

## 只读发现

```bash
javdb search KEYWORD|IMAGE [--zone ZONE] [--sort SORT] [--filter-by FILTER] \
  [--type TYPE] [--page N] [--limit N] [--has-magnets] \
  [--magnets N] [--cnsub] [--hd] [--min-size SIZE] \
  [--image] [--source NAME] [--no-cache] [--json|--ndjson]
javdb detail NUMBER [--id] [--magnets] [--json|--ndjson]
javdb comments NUMBER [--id] [--page N] [--limit N] [--json|--ndjson]
javdb tags [--zone ZONE] [--refresh] [--json|--ndjson]
javdb browse [--zone ZONE] [--tag REF]... [--main FLAG]... [--year YYYY] \
  [--month MONTH] [--sort SORT] [--order asc|desc] [--page N] [--limit N] [--json|--ndjson]
```

`search --zone` 与 `lists search --zone` 可用 `censored`、`uncensored`、`western`、`fc2`、
`all`；非法值会在发起网络请求前被拒绝。`search --filter-by` 的文档值为 `can_play`、
`magnets`、`subtitle`、`single`；`--type` 可选 `movie`、`code`、`series`、`actor`、
`maker`、`director`、`list`。`detail --json` 会给出可传给实体命令的图关系 ID。
`tags --refresh` 会下载并改写本机公开标签缓存，故不是纯本机只读操作。

`browse --tag` 接受 tag ID、英文名或中文名；`--main` 可重复传递服务端分类掩码。
程序应使用 `--json`；制表符文本面向人阅读，不是稳定机器 schema。

`search --magnets N` 为每部搜索结果影片获取磁力：`--cnsub`、`--hd`、`--min-size`
在排序前筛选；`--min-size` 接受非负数，可带 `M`、`MB`、`G` 或 `GB` 后缀。零合法；
负数（包括负小数）会被拒绝。`N` 控制每部影片保留的磁力数量（`0` = 全部，`N` = 按
best 规则取前 N）。文本模式输出磁力 URI；`--ndjson` 输出 `kind=magnet` 信封。
`--magnets` 仅支持 movie 搜索，与非 movie `--type` 互斥。

`comments` 对所选页只调用一次影片评论接口，不会预取或自动跟随下一页。默认读取第 `1` 页、
每页 `20` 条；需要其他**单页**时传入任意正数 `--page` 与 `--limit`。`--json` 会保留该页
上游返回的完整评论对象。

人类可读的 `search` 影片行在上游提供正数时追加例如 `130m` 的正片时长；JSON/NDJSON 保留上游
的 `duration` 字段。人类可读的 `detail` 输出显示 `时长 130 分钟`。这里的正片时长与
`assets list` 探测的预览资产 `duration` 不同，后者单位为整数秒。

## 本地影片资源

```bash
javdb assets list NUMBER [SELECTOR...] [--type image|video] [--json|--ndjson]
javdb assets download [-d DIR] [-o PATH]
```

`assets list` 发现影片附带的媒体资产——缩略图、封面、预览图与预览视频——顺序固定。处理
严格为：获取全部资产 → 按 `--type`（`image` 或 `video`）过滤 → 为剩余资产生成 `1..N` 编号 →
应用 selector。selector 是过滤后列表中的 1 基位置（`1`、`1-4`、`1,3-5`，或多个 token 如
`1 3 5`）；重叠编号去重并保持列表顺序；`0`、`4-1`、`1-` 与非数字 token 明确失败，越界编号
会给出有效范围。缺省 selector 表示列出该类型的全部资产。

媒体元数据 probe 默认启用，只会对过滤与 selector 后剩余的资产发起额外的流式请求。
可用 `config get/set` 查看或调整有效配置：

```bash
javdb config get assets.probe.enabled       # 默认 true
javdb config get assets.probe.concurrency   # 默认 4
javdb config set assets.probe.enabled false
javdb config set assets.probe.concurrency 8
```

`assets.probe.concurrency` 必须为正数。probe 使用有界 worker pool，单个资产失败时只缺少对应字段，
不增加 `probe_error`；单个媒体请求自身超时同样只影响该资产，只有父 context 取消或到期才会使
命令失败。图片报告 `width`/`height`，
预览视频另报告 `duration`（整数秒）。不会从 URL、文件名、Content-Length、bitrate 或正片时长猜测值。

TTY 下输出带人类描述、`SIZE` 与 `DURATION` 列的编号表格，未知值显示 `-`；管道输出即使执行
probe，仍严格为每行一条 `TYPE<TAB>URL` 记录。`--json` 输出单个 JSON 数组、`--ndjson` 每行一个
JSON 对象；机器对象始终含 `type` 与 `url`，并在可用时增加 `width`、`height` 与视频 `duration`
（整数秒）。禁用 probe 时 JSON/NDJSON 不含这些可选字段，TTY 显示 `-`。编号只是当前列表的位置，
不是长期资产 ID。

`assets download` 从 stdin 消费 `assets list` 输出的 `TYPE<TAB>URL` 记录，逐条流式处理，
不缓存全部输入。`-d DIR`（默认
`.`）承接自动命名文件（`image-001.jpg`——扩展名来自图片魔数检测——与 `video-001.mp4`）；
`-o PATH` 将恰好一个资产写入精确路径，多于一个输入会失败。绝不覆盖已有文件；失败的下载
不留输出。stdout 每行只输出最终写入路径，无装饰文本。`.mp4` 输出为 Fast Start MP4（ftyp → moov → mdat），由 H.264/AAC 预览流经纯 Go
remux 生成——无 ffmpeg、无转码；`.ts` 保留解密后的 MPEG-TS。不支持的编码（HEVC、AC-3 等）
明确失败。仅接受已结束的单媒体 HLS playlist；master playlist、byte-range 媒体、fragmented MP4
媒体，以及未结束/直播 playlist 都会明确失败。两个命令都不会下载完整影片或磁力目标。

MP4 每段要求恰好一个 H.264 PID、至多一个 AAC-LC PID，且每个 ADTS 帧只有一个 raw data block；
只重封装 channel_configuration 1（mono）和 2（stereo），多轨、不支持的 AAC profile、block 数或
channel configuration 会明确失败。MP4 忽略 timed ID3。
TS 发布前校验媒体结构和视频时间轴，保留 ADTS 原文，不套用 MP4 的
profile/block/channel configuration 限制。

## 以图搜番

```bash
javdb search IMAGE|URL|--image [--source NAME] [--no-cache] [--json|--ndjson]
javdb cache reverse-search [--source NAME] [--clear]
```

`javdb search` 接受本地 JPEG/PNG/WEBP 图片（最大 8 MiB）、HTTP(S) 图片 URL 或 stdin
的二进制图片字节；`--image` 强制图片模式，现有文件或 HTTP(S) URL 参数自动识别。图片按原样上传
到已配置的 source：内置 AVScan provider（`https://avscan.cc/search`）或声明式外部 source，
最多三次总请求，对 HTTP 429、单次超时与临时传输错误按 30s/60s 退避。每个候选以大小写不敏感的
严格番号精确匹配联动 JavDB 并返回完整详情（不回退首项）；候选部分失败会完成全部输出后以非零退出。

配置位于 `config.toml`：

```toml
[reverse_search]
default_source = "builtin"
cache = true
cache_ttl = "720h"
retries = 3
retry_wait = "30s"
request_timeout = "60s"

[[reverse_search.sources]]
name = "custom"
url = "https://example.test/search"

[reverse_search.sources.headers]
Authorization = "Bearer ${ENV:REVERSE_SEARCH_TOKEN}"
```

header 值只支持静态文本加 `${ENV:NAME}` 引用；缺失变量只按名字报告，绝不携带值。source 名
唯一且只允许字母、数字、`-` 与 `_`；`builtin` 为保留名。响应缓存于
`~/.javdb-cli/reverse-search-cache`（`0600`，键为 source + 原图 SHA-256，TTL 30 天）；
缓存不保存原图、鉴权 header 或 JavDB 详情。`javdb cache reverse-search --clear [--source NAME]`
只清理反搜缓存。

隐私：反搜会把你的图片上传到已配置的 provider（默认内置 AVScan）。图片 URL 允许指向私网；
SDK 嵌入方必须自行施加网络边界。

## 管道协议

接受单个位置 ref 的命令也接受非 TTY stdin 批处理。输入按固定顺序分类：图片 magic、
`javdb.pipeline/v1` NDJSON 信封、逐行纯文本。位置参数与非空 stdin 同时存在是歧义错误。

```json
{"schema":"javdb.pipeline/v1","kind":"movie","ref":"ABC-123","id":"MOVIE_ID","data":{},"meta":{}}
```

稳定 kinds：`movie`、`actor`、`series`、`maker`、`director`、`code`、`list`、
`account`、`comment`、`magnet`、`download`、`config_key`、`tag`、`error`。
消费者严格检查 kind 并优先使用合法 `id`；不兼容输入生成原位 `error` 信封。批处理保持输入
顺序、单项失败继续执行，最终非零并在 stderr 输出汇总。

TTY stdout 默认使用人类可读文本；非 TTY stdout 默认输出逐行稳定记录流。`--ndjson` 与
`--json` 互斥；只有显式指定对应 flag 才输出 JSON 或 NDJSON。显式 `--json` 单项保持既有
shape，多项输入输出信封数组。消费输入的命令对原始位置参数单项保留命令既有 shape；生产者命令
（如 `browse`、`tags`、`lists`、`rankings`、`top250`、`watched`、`want`、`recent`）
不读 stdin，`--json` 保留其聚合 JSON shape，`--ndjson` 才逐条输出信封。Fan-out 命令每个
结果输出一个信封：列表记录在 `id` 放稳定 list ID，`ref` 使用显示名称并在缺失时回退到 ID，
原始对象放在 `data.list`；合集实体使用对应的单数 kind，原始对象放在 `data.entity`。
列表和合集实体都必须有非空稳定 ID；缺少 ID 时显式失败，不会生成只有名称的信封。

列表与合集的 fan-out NDJSON shape 是有意的 `javdb.pipeline/v1` machine-contract 迁移。消费
旧聚合 `data.lists`/`data.items` 的程序必须迁移为每个信封读取一个 `data.list` 或 `data.entity`；
legacy 人类输出和显式聚合 `--json` 保持既有输出 shape；list/entity 缺少稳定 ID 时显式失败，
且没有旧的聚合 NDJSON 模式。

## 实体与合集导航

```bash
javdb actor REF [ENTITY OPTIONS]
javdb series REF [ENTITY OPTIONS]
javdb maker REF [ENTITY OPTIONS]
javdb director REF [ENTITY OPTIONS]
javdb code REF [ENTITY OPTIONS]
javdb list REF [ENTITY OPTIONS]

javdb lists [--page N] [--limit N] [--sort-by ORDER] [--json|--ndjson]
javdb lists show REF [--json|--ndjson]
javdb lists search KEYWORD [--zone ZONE] [--page N] [--limit N] [--json|--ndjson]
javdb lists related NUMBER [--id] [--page N] [--limit N] [--json|--ndjson]
javdb lists simple NUMBER [--id] [--json|--ndjson]
javdb lists add -l LIST_REF NUMBER [--id] [--json|--ndjson]
javdb lists remove -l LIST_REF NUMBER [--id] [--json|--ndjson]
```

实体命令支持分区、可重复 tag/main、排序、分页、`--has-magnets` 和 JSON 输出。
无子命令的 `lists` 读取当前登录用户的合集；`list REF` 是公开或用户合集的实体片单命令。

`lists --json` 保留既有的 `{"lists":[...],"current_page":"..."}` 聚合 shape，并复用本次
已获取的页面。`lists --ndjson`、`lists search --ndjson` 与 `lists related --ndjson` 每个列表
输出一个 `kind=list` 信封，使用稳定 list ID 作为 `id`，显示名称作为 `ref`（缺失时回退到 ID），
原始列表对象放在 `data.list`。`lists related` 收到带非空 `id`
的 movie 信封时直接使用该 authoritative movie ID，不会把它重新解析成打印出的番号。原始位置
输入的 legacy 人类输出与聚合 JSON 保持不变。

`lists simple` 需要已登录账号，返回当前用户各清单及目标影片的 `has_movie` 归属状态。
位置参数 `NUMBER` 的 `--json` 保持 `{"movie_id":...,"lists":[...]}`；管道输入的
`kind=movie` 信封按上文数量规则输出 `kind=list` 信封，非 TTY 文本逐行输出清单 ID。
`lists add` 与 `lists remove` 通过 `-l`/`--list` 指定目标清单 ID 或唯一名称，支持
位置参数 `NUMBER`（或 `-i`/`--id`）以及管道输入的 `kind=movie` NDJSON 信封。

## 磁力、排行与个人状态

```bash
javdb magnets NUMBER [--id] [--cnsub] [--hd] [--min-size SIZE] [--best] [--json]
javdb rankings movies [--type TYPE] [--period day|week|month] [--has-magnets] [--json]
javdb rankings actors [--period day|week|month] [--json]
javdb rankings playback [--filter-by TYPE] [--period day|week|month] [--has-magnets] [--json]
javdb top250 [--zone ZONE] [--year YYYY] [--from RANK] [--page N] [--limit N] \
  [--ignore-watched] [--has-magnets] [--json]

javdb watched [--has-magnets]
javdb want [--has-magnets]
javdb recent [--has-magnets]
javdb collections actors|series|codes|makers|directors [--json|--ndjson]
javdb mark NUMBER --watched|--want [--score N] [--content TEXT] [--id]
javdb unmark NUMBER [--id]
```

`rankings movies --type` 与 `rankings playback --filter-by` 可用
`censored`、`uncensored`、`western` 或 `fc2`。CLI 将这些名称交给 SDK，由 SDK
映射为 App API 的数字排行分区值。三个排行命令的周期均使用 `day`、`week` 或 `month`，
内部会完成周期归一化。

`collections --ndjson` 会把五个 selector 展开为单数 kind：`actor`、`series`、`code`、
`maker`、`director`。每个信封使用 `name_zht`/`name` 投影作为 `ref`，缺失时回退到 ID，
使用投影 ID 作为 `id`，原始实体放在 `data.entity`；实体缺少稳定 ID 时显式失败。带 selector 的 `--json` 仍保留
`{"items":[...]}` 聚合 shape。

`rankings movies`、`rankings playback` 与 `top250` 使用 `--json` 时输出 `{"movies":[...]}`；
`rankings actors` 输出 `{"actors":[...]}`。这些只含结果的对象会在 `--has-magnets`
过滤后输出。`magnets` 在上游允许时支持匿名查询，已有凭证失效时统一遵循 `auto_relogin`。`top250` 需要登录。
`--best` 只从服务端返回的磁力集中选择，不会下载。
`mark`/`unmark` 会改写远程的看过/想看状态；`mark` 必须且只能传入
`--watched` 或 `--want` 之一。替他人或其他账号操作前必须确认。

接受影片 `NUMBER` 的命令会去除首尾空白，并优先按大小写不敏感的完整番号匹配。没有完整匹配时，唯一且
无歧义的格式等价番号（例如分隔符差异）也可以接受。对应多个不同影片 ID 或只有模糊候选时都会报错；命令不会
选择模糊搜索结果的首项。状态变更命令只有在原始影片引用已确认是内部 ID 时才使用 `--id`。消费 `kind=movie`
管道信封时，非空 `id` 具有权威性；`--id` 只适用于原始引用或自身没有 ID 的信封。

## 版本与更新

```bash
javdb --version
javdb update [--check] [--prerelease] [--json]
```

`javdb --version` 对正式版输出两行（`javdb version 0.7.0 (2026-08-12)` 与 Release
URL，展示版本不带 `v`），开发版输出单行且不显示 Release URL。

`update` 只在用户显式调用时执行，不会后台自动更新。`update --check` 只查询 GitHub Releases，
输出 `source`、`current_version`、`latest_version`、`latest_prerelease` 与 `update_available`。
只有 `--check` 可组合 `--json`，以获得该机器可读结果；不加 `--check` 时，仅在存在更高的所选版本后安装。

命令会保留安装渠道：Homebrew 使用 Formula，`go install` 使用精确 Release tag 重新安装，Release
压缩包只下载匹配平台的资产。压缩包安装先校验该 Release `release-manifest.json` 的 Ed25519
签名并绑定仓库/tag/平台，再按清单校验归档与解包二进制的 SHA-256，全部通过后才替换；下载的候选
二进制绝不执行。`--prerelease` 会纳入预发布 tag；Homebrew 安装无法安装该类 tag。`update` 会为
GitHub 请求独立解析 `--proxy` 与代理配置，并忽略 `--host`、`JAVDB_HOST` 和已配置的 JavDB
host，因为它不会访问 App API。

开发构建（`version=dev`）会明确拒绝自更新，应先安装已发布版本。Windows 成功替换后会暂存旧二进制
为 `.old`，下一次启动 javdb 时自动清理。

## 安全自动化流程

1. 用 `search --json` 或 `detail --json` 获取影片或图关系 ID。
2. 下一条命令仅传入返回 ID 或用户明确选定的文本，并用 `--help` 核验 flag。
3. 使用 `magnets --best --json` 前，确认磁力 URI 的用途在用户授权范围内。
4. `javdb assets download` 会写入本地资源文件：先取得明确输出路径，且不要替换已有文件。
5. 登录、刷新标签、改配置、选账号、`mark`/`unmark` 都是状态变更，执行前确认。

coding agent 的确认、凭据与错误处理规则见
[javdb-cli operator skill](../../skills/javdb-cli/SKILL.md)。

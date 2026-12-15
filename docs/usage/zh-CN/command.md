# 命令参考

[English](../en/command.md) · [文档索引](../README.md) · [快速上手](README.md)

从下表进入命令详情。大写占位符请换成实际值。用 `javdb COMMAND --help` 查阅当前版本。另见[配置](config.md)与[管道](script.md)。

`NUMBER` 表示番号，使用 `--id` 时改传已核实的内部影片 ID。`REF` 接受名称或 ID，优先使用 ID。支持批量输入的命令可从 stdin 读取目标，此时省略对应位置参数。

`KEYWORD` 为关键词，`IMAGE` 为图片路径或 URL。`USER_ID` 来自 `javdb auth list`，`LIST_ID` 来自 `javdb lists`。`MODEL@REVISION` 取自 `javdb model list`，`PURPOSE` 目前为 `captcha`。`KEY` 和 `VALUE` 的合法组合见[配置表](config.md)。方括号中的位置参数可省略。

## 匿名访问范围

2026 年 12 月 14 日，通过 SDK 在 `main` 和 `mirror` 两条线路上发送无令牌请求，结果一致：

| 匿名请求结果 | 接口 |
| --- | --- |
| 返回成功 | 影片评论（空列表）、关联清单、清单详情、清单内的影片列表 |
| 返回 `JWTVerificationError: Invalid Signature` | 影片和清单搜索、影片浏览、影片详情、磁力链接、影片榜、演员榜、播放榜、TOP250、标签分类、我的清单、简易清单、已看、想看、收藏、最近浏览 |

演员、厂商、导演和系列的影片列表返回了数据，筛选结果尚待有效 ID 核实。实体详情请求返回 `404`，匿名访问权限待确认。

按番号查询时，CLI 会先查找影片 ID，这一步可能要求登录。已知内部影片 ID 时，用 `javdb comments --id ID` 或 `javdb lists related --id ID` 直接查询。CLI 会使用已保存的默认账号令牌。

## 命令索引

| 命令 | 用途 | 示例 | 备注 |
| --- | --- | --- | --- |
| [`search`](#javdb-search) | 搜索影片（或通过 --type 搜索其他维度） | `javdb search ABC-123 --limit 5` | 以图搜索会上传图片 |
| [`detail`](#javdb-detail) | 查看影片详情和关联实体 ID | `javdb detail ABC-123 --json` | — |
| [`comments`](#javdb-comments) | 列出一页影片评论 | `javdb comments ABC-123 --page 1` | — |
| [`magnets`](#javdb-magnets) | 列出影片的磁力链接 | `javdb magnets ABC-123 --best` | — |
| [`browse`](#javdb-browse) | 按内容标签、年份或月份浏览影片 | `javdb browse --year 2024` | — |
| [`tags`](#javdb-tags) | 列出内容标签分类（ID + 英文名 + 中文名） | `javdb tags --zone censored` | `--refresh` 重建缓存 |
| [`rankings`](#javdb-rankings) | 影片、演员和播放排行榜 | `javdb rankings --help` | — |
| [`rankings movies`](#javdb-rankings-movies) | 影片排行榜 | `javdb rankings movies --period week` | — |
| [`rankings actors`](#javdb-rankings-actors) | 演员排行榜 | `javdb rankings actors --period month` | — |
| [`rankings playback`](#javdb-rankings-playback) | 播放排行榜 | `javdb rankings playback --period day` | — |
| [`top250`](#javdb-top250) | TOP250 排行榜（需要登录） | `javdb top250 --from 1` | 需登录 |
| [`actor`](#javdb-actor) | 按演员 ID 或姓名列出影片 | `javdb actor ACTOR_ID --limit 5` | — |
| [`director`](#javdb-director) | 按导演 ID 或姓名列出影片 | `javdb director DIRECTOR_ID --limit 5` | — |
| [`maker`](#javdb-maker) | 按片商 ID 或名称列出影片 | `javdb maker MAKER_ID --limit 5` | — |
| [`series`](#javdb-series) | 按系列 ID 或名称列出影片 | `javdb series SERIES_ID --limit 5` | — |
| [`code`](#javdb-code) | 列出符合番号或前缀的影片，例如 SSIS | `javdb code ABC` | — |
| [`list`](#javdb-list) | 列出用户清单中的影片 | `javdb list LIST_ID --limit 5` | 清单内的影片 |
| [`collections`](#javdb-collections) | 列出指定类别的条目：actors\|series\|codes\|makers\|directors | `javdb collections actors` | 需登录 |
| [`recent`](#javdb-recent) | 列出最近浏览的影片 | `javdb recent` | 需登录 |
| [`want`](#javdb-want) | 列出想看的影片 | `javdb want` | 需登录 |
| [`watched`](#javdb-watched) | 列出看过的影片 | `javdb watched` | 需登录 |
| [`mark`](#javdb-mark) | 将影片标记为看过（--watched）或想看（--want） | `javdb mark ABC-123 --want` | 需登录，修改远端片库 |
| [`unmark`](#javdb-unmark) | 移除影片的看过/想看标记 | `javdb unmark ABC-123` | 需登录，修改远端片库 |
| [`lists`](#javdb-lists) | 我的清单；子命令：show/search/related/simple/add/remove | `javdb lists --page 1` | 需登录 |
| [`lists show`](#javdb-lists-show) | 显示清单元数据（列出影片请用 `javdb list LIST_ID`） | `javdb lists show LIST_ID` | — |
| [`lists search`](#javdb-lists-search) | 搜索公开清单 | `javdb lists search ABC --zone all` | — |
| [`lists related`](#javdb-lists-related) | 与影片相关的公开清单 | `javdb lists related ABC-123` | — |
| [`lists simple`](#javdb-lists-simple) | 查看我的清单及指定影片在各清单中的归属状态 | `javdb lists simple ABC-123` | 需登录 |
| [`lists add`](#javdb-lists-add) | 将影片添加到指定清单 | `javdb lists add ABC-123 --list LIST_ID` | 需登录，修改远端片库 |
| [`lists remove`](#javdb-lists-remove) | 将影片从指定清单移出 | `javdb lists remove ABC-123 --list LIST_ID` | 需登录，修改远端片库 |
| [`assets`](#javdb-assets) | 查找并下载影片媒体素材 | `javdb assets --help` | — |
| [`assets list`](#javdb-assets-list) | 列出影片附带的媒体素材 | `javdb assets list ABC-123 --type image 1-4` | 管道输出类型和 URL |
| [`assets download`](#javdb-assets-download) | 从 `assets list` 管道输入下载素材 | `javdb assets download -d ./images` | 需要管道输入，写入文件 |
| [`cache`](#javdb-cache) | 查看或清除本地反向搜索缓存 | `javdb cache --help` | — |
| [`cache reverse-search`](#javdb-cache-reverse-search) | 显示或清除反向搜索响应缓存 | `javdb cache reverse-search --source builtin` | `--clear` 删除缓存 |
| [`auth`](#javdb-auth) | 账号登录与多账号管理 | `javdb auth --help` | — |
| [`auth list`](#javdb-auth-list) | 列出已保存的账号 | `javdb auth list` | — |
| [`auth check`](#javdb-auth-check) | 检查默认账号令牌（不会打印令牌） | `javdb auth check --json` | — |
| [`auth login`](#javdb-auth-login) | 使用用户名、密码及 App 验证码登录 | `javdb auth login --manual-captcha` | 修改本地状态 |
| [`auth use`](#javdb-auth-use) | 设置默认账号 | `javdb auth use USER_ID` | 修改本地状态 |
| [`auth remove`](#javdb-auth-remove) | 移除已保存的账号 | `javdb auth remove USER_ID` | 修改本地状态 |
| [`config`](#javdb-config) | 显示或编辑 config.toml | `javdb config --help` | — |
| [`config path`](#javdb-config-path) | 打印配置文件路径 | `javdb config path` | 文件缺失时创建 |
| [`config get`](#javdb-config-get) | 打印配置（或单个配置项） | `javdb config get host` | — |
| [`config set`](#javdb-config-set) | 设置配置项 | `javdb config set host auto` | 修改本地状态 |
| [`config unset`](#javdb-config-unset) | 将配置项恢复为默认值 | `javdb config unset host` | 修改本地状态 |
| [`model`](#javdb-model) | 管理受信本机模型 | `javdb model --help` | — |
| [`model list`](#javdb-model-list) | 列出可用模型、用途选择与资源状态 | `javdb model list --json` | — |
| [`model install`](#javdb-model-install) | 安装模型修订及其运行库 | `javdb model install ddddocr/common-old@r1` | 写入文件 |
| [`model use`](#javdb-model-use) | 为用途选择模型修订 | `javdb model use captcha ddddocr/common-old@r1` | 修改本地状态 |
| [`model remove`](#javdb-model-remove) | 移除模型文件，保留用途选择与共享运行库 | `javdb model remove ddddocr/common-old@r1` | 修改本地状态 |
| [`update`](#javdb-update) | 检查或安装更新 | `javdb update --check --json` | 省略 `--check` 会执行更新 |
| [`help`](#javdb-help) | 任意命令的帮助信息 | `javdb help search` | — |
| [`completion`](#javdb-completion) | 为指定的 shell 生成自动补全脚本 | `javdb completion --help` | — |
| [`completion bash`](#javdb-completion-bash) | 生成 bash 的自动补全脚本 | `javdb completion bash` | — |
| [`completion fish`](#javdb-completion-fish) | 生成 fish 的自动补全脚本 | `javdb completion fish` | — |
| [`completion powershell`](#javdb-completion-powershell) | 生成 powershell 的自动补全脚本 | `javdb completion powershell` | — |
| [`completion zsh`](#javdb-completion-zsh) | 生成 zsh 的自动补全脚本 | `javdb completion zsh` | — |

## 全局参数

所有命令都支持 `--help`。默认值为「—」表示未设置。线路、代理和日志选项沿用[配置](config.md)。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--help` / `-h` | `bool` | 否 | `false` | 显示当前命令的帮助 |
| `--host` | `string` | 否 | — | auto\|mirror\|main\|URL（默认值：配置或 auto） |
| `--log-format` | `string` | 否 | — | 日志格式：text\|json（默认 text） |
| `--log-level` | `string` | 否 | — | 日志级别：debug\|info\|warning\|error（默认 info） |
| `--proxy` | `string` | 否 | — | 代理 URL（否则使用 HTTPS_PROXY/ALL_PROXY/配置） |
| `--version` / `-v` | `bool` | 否 | `false` | javdb 的版本（仅根命令） |

## 搜索与发现

### javdb search

搜索影片（或通过 --type 搜索其他维度）

```text
javdb search KEYWORD|IMAGE
```

示例：`javdb search ABC-123 --limit 5` · 以图搜索会上传图片

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--cnsub` | `bool` | 否 | `false` | 仅显示带中文字幕的磁力链接（需要 --magnets） |
| `--filter-by` | `string` | 否 | — | can_play\|magnets\|subtitle\|single |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--hd` | `bool` | 否 | `false` | 仅显示高清磁力链接（需要 --magnets） |
| `--image` | `bool` | 否 | `false` | 将参数视为图片路径或 HTTP(S) URL |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `0` | 每页数量（0 = 服务器默认值） |
| `--magnets` | `int` | 否 | — | 为每个结果获取磁力链接：0=全部，N=按最佳规则选取前 N 个；显式指定才启用 |
| `--min-size` | `string` | 否 | — | 磁力链接最小大小，例如 2000、4GB、500MB（需要 --magnets） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--no-cache` | `bool` | 否 | `false` | 跳过反向搜索响应缓存 |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | — | relevance\|release\|score\|update\|hit |
| `--source` | `string` | 否 | — | 反向搜索来源（默认值：reverse_search.default_source） |
| `--type` | `string` | 否 | `movie` | movie\|code\|series\|actor\|maker\|director\|list |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2\|all |

### javdb detail

查看影片详情和关联实体 ID

```text
javdb detail NUMBER
```

示例：`javdb detail ABC-123 --json`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--magnets` | `bool` | 否 | `false` | 同时列出磁力链接 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb comments

列出一页影片评论

```text
javdb comments NUMBER
```

示例：`javdb comments ABC-123 --page 1`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--page` | `int` | 否 | `1` | 页码 |

### javdb magnets

列出影片的磁力链接

```text
javdb magnets NUMBER
```

示例：`javdb magnets ABC-123 --best`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--best` | `bool` | 否 | `false` | 选取最佳磁力链接（中文字幕 > 高清 > 文件大小） |
| `--cnsub` | `bool` | 否 | `false` | 仅显示带中文字幕的磁力链接 |
| `--hd` | `bool` | 否 | `false` | 仅显示高清磁力链接 |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--min-size` | `string` | 否 | — | 最小大小，例如 2000、4GB、500MB |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb browse

按内容标签、年份或月份浏览影片

```text
javdb browse
```

示例：`javdb browse --year 2024`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--month` | `string` | 否 | — | 月份 1..12 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `hit` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--year` | `string` | 否 | — | 四位数年份 |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb tags

列出内容标签分类（ID + 英文名 + 中文名）

```text
javdb tags
```

示例：`javdb tags --zone censored` · `--refresh` 重建缓存

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--refresh` | `bool` | 否 | `false` | 从 API 重新获取并重写本地 JSON |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb rankings

影片、演员和播放排行榜

```text
javdb rankings COMMAND
```

示例：`javdb rankings --help`

### javdb rankings movies

影片排行榜

```text
javdb rankings movies
```

示例：`javdb rankings movies --period week`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--period` | `string` | 否 | `day` | day\|week\|month |
| `--type` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb rankings actors

演员排行榜

```text
javdb rankings actors
```

示例：`javdb rankings actors --period month`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--period` | `string` | 否 | `day` | day\|week\|month |

### javdb rankings playback

播放排行榜

```text
javdb rankings playback
```

示例：`javdb rankings playback --period day`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--filter-by` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--period` | `string` | 否 | `day` | day\|week\|month |

### javdb top250

TOP250 排行榜（需要登录）

```text
javdb top250
```

示例：`javdb top250 --from 1` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--from` | `int` | 否 | `1` | 从此排名开始 |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--ignore-watched` | `bool` | 否 | `false` | 跳过看过的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--page` | `int` | 否 | `1` | 页码 |
| `--year` | `string` | 否 | — | 按年份筛选，例如 2023 |
| `--zone` | `string` | 否 | — | censored\|uncensored\|western\|fc2（省略则为全站） |

## 实体查询

### javdb actor

按演员 ID 或姓名列出影片

```text
javdb actor REF
```

示例：`javdb actor ACTOR_ID --limit 5`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb director

按导演 ID 或姓名列出影片

```text
javdb director REF
```

示例：`javdb director DIRECTOR_ID --limit 5`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb maker

按片商 ID 或名称列出影片

```text
javdb maker REF
```

示例：`javdb maker MAKER_ID --limit 5`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb series

按系列 ID 或名称列出影片

```text
javdb series REF
```

示例：`javdb series SERIES_ID --limit 5`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb code

列出符合番号或前缀的影片，例如 SSIS

```text
javdb code REF
```

示例：`javdb code ABC`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

### javdb list

列出用户清单中的影片

```text
javdb list REF
```

示例：`javdb list LIST_ID --limit 5` · 清单内的影片

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--all` | `bool` | 否 | `false` | 获取所有分页（有上限） |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--main` | `stringArray` | 否 | `[]` | 主分类筛选：p\|m\|c\|s\|i\|v（可重复指定） |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--order` | `string` | 否 | `desc` | asc\|desc |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort` | `string` | 否 | `release` | hit\|release\|score\|update\|want_watch_count\|watched_count |
| `--tag` | `stringArray` | 否 | `[]` | 内容标签 ID/英文名/中文名（可重复指定） |
| `--zone` | `string` | 否 | `censored` | censored\|uncensored\|western\|fc2 |

## 个人片库

### javdb collections

列出指定类别的条目：actors|series|codes|makers|directors

```text
javdb collections KIND
```

示例：`javdb collections actors` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb recent

列出最近浏览的影片

```text
javdb recent
```

示例：`javdb recent` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb want

列出想看的影片

```text
javdb want
```

示例：`javdb want` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb watched

列出看过的影片

```text
javdb watched
```

示例：`javdb watched` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--has-magnets` | `bool` | 否 | `false` | 仅保留有磁力链接的影片 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb mark

将影片标记为看过（--watched）或想看（--want）

```text
javdb mark NUMBER
```

示例：`javdb mark ABC-123 --want` · 需登录，修改远端片库

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--content` | `string` | 否 | — | 可选的评论文本 |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--score` | `int` | 否 | `0` | 可选评分 |
| `--want` | `bool` | 二选一 | `false` | 标记为想看 |
| `--watched` | `bool` | 二选一 | `false` | 标记为看过 |

### javdb unmark

移除影片的看过/想看标记

```text
javdb unmark NUMBER
```

示例：`javdb unmark ABC-123` · 需登录，修改远端片库

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb lists

我的清单；子命令：show/search/related/simple/add/remove

```text
javdb lists
```

示例：`javdb lists --page 1` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--page` | `int` | 否 | `1` | 页码 |
| `--sort-by` | `string` | 否 | `created` | created\|name\|movies_count\|views_count\|updated\|default |

### javdb lists show

显示清单元数据（列出影片请用 `javdb list LIST_ID`）

```text
javdb lists show REF
```

示例：`javdb lists show LIST_ID`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb lists search

搜索公开清单

```text
javdb lists search KEYWORD
```

示例：`javdb lists search ABC --zone all`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `0` | 每页数量 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--page` | `int` | 否 | `1` | 页码 |
| `--zone` | `string` | 否 | `all` | censored\|uncensored\|western\|fc2\|all |

### javdb lists related

与影片相关的公开清单

```text
javdb lists related NUMBER
```

示例：`javdb lists related ABC-123`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--limit` | `int` | 否 | `20` | 每页数量 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |
| `--page` | `int` | 否 | `1` | 页码 |

### javdb lists simple

查看我的清单及指定影片在各清单中的归属状态

```text
javdb lists simple NUMBER
```

示例：`javdb lists simple ABC-123` · 需登录

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb lists add

将影片添加到指定清单

```text
javdb lists add NUMBER
```

示例：`javdb lists add ABC-123 --list LIST_ID` · 需登录，修改远端片库

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--list` / `-l` | `string` | 是 | — | 目标清单 ID 或名称 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb lists remove

将影片从指定清单移出

```text
javdb lists remove NUMBER
```

示例：`javdb lists remove ABC-123 --list LIST_ID` · 需登录，修改远端片库

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--id` / `-i` | `bool` | 否 | `false` | 将参数视为内部影片 ID |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--list` / `-l` | `string` | 是 | — | 目标清单 ID 或名称 |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

## 资源与缓存

### javdb assets

查找并下载影片媒体素材

```text
javdb assets COMMAND
```

示例：`javdb assets --help`

### javdb assets list

列出影片附带的媒体素材

```text
javdb assets list NUMBER [SELECTOR...]
```

示例：`javdb assets list ABC-123 --type image 1-4` · 管道输出类型和 URL

选择器从 1 开始，可指定范围，如 `1-4`。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON 数组 |
| `--ndjson` | `bool` | 否 | `false` | 每行一个 JSON 对象 |
| `--type` | `string` | 否 | — | 按素材类型筛选：image 或 video |

### javdb assets download

从 `assets list` 管道输入下载素材

```text
javdb assets download
```

示例：`javdb assets list ABC-123 --type image 1-4 | javdb assets download -d ./images` · 写入文件

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--dir` / `-d` | `string` | 否 | `.` | 自动命名输出文件的目录 |
| `--out` / `-o` | `string` | 否 | — | 单个素材的输出路径（仅限一个素材） |

### javdb cache

查看或清除本地反向搜索缓存

```text
javdb cache COMMAND
```

示例：`javdb cache --help`

### javdb cache reverse-search

显示或清除反向搜索响应缓存

```text
javdb cache reverse-search
```

示例：`javdb cache reverse-search --source builtin` · `--clear` 删除缓存

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--clear` | `bool` | 否 | `false` | 清除缓存条目，而非显示统计信息 |
| `--source` | `string` | 否 | — | 限制为单个反向搜索来源 |

## 账号管理

### javdb auth

账号登录与多账号管理

```text
javdb auth COMMAND
```

示例：`javdb auth --help`

### javdb auth list

列出已保存的账号

```text
javdb auth list
```

示例：`javdb auth list`

### javdb auth check

检查默认账号令牌（不会打印令牌）

```text
javdb auth check
```

示例：`javdb auth check --json`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |

### javdb auth login

使用用户名、密码及 App 验证码登录

```text
javdb auth login
```

示例：`javdb auth login --manual-captcha` · 修改本地状态

两阶段登录先用 `--json` 获取挑战，再同时提交 `--challenge` 和 `--captcha`。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--captcha` | `string` | 否 | — | 用户为 --challenge 提供的验证码答案 |
| `--challenge` | `string` | 否 | — | auth login --json 返回的验证码挑战 ID |
| `--credentials-file` | `string` | 否 | — | 含 username（或 account）和 password 的私有 JSON 文件 |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--manual-captcha` | `bool` | 否 | `false` | 人工输入验证码 |
| `--ocr` | `bool` | 否 | `false` | 自动识别验证码；配合 --json 一次完成登录 |
| `--password` / `-p` | `string` | 否 | — | 密码；优先用 `--credentials-file`，避免写入命令历史 |
| `--use` | `bool` | 否 | `true` | 登录后设为默认账号 |
| `--username` / `-u` | `string` | 否 | — | 用户名/邮箱 |

### javdb auth use

设置默认账号

```text
javdb auth use USER_ID
```

示例：`javdb auth use USER_ID` · 修改本地状态

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb auth remove

移除已保存的账号

```text
javdb auth remove USER_ID
```

示例：`javdb auth remove USER_ID` · 修改本地状态

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

## 配置与模型

### javdb config

显示或编辑 config.toml

```text
javdb config COMMAND
```

示例：`javdb config --help`

### javdb config path

打印配置文件路径

```text
javdb config path
```

示例：`javdb config path` · 文件缺失时创建

### javdb config get

打印配置（或单个配置项）

```text
javdb config get [KEY]
```

示例：`javdb config get host`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb config set

设置配置项

```text
javdb config set KEY VALUE
```

示例：`javdb config set host auto` · 修改本地状态

### javdb config unset

将配置项恢复为默认值

```text
javdb config unset KEY
```

示例：`javdb config unset host` · 修改本地状态

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON |
| `--ndjson` | `bool` | 否 | `false` | 输出管道用的 NDJSON 封装记录（javdb.pipeline/v1） |

### javdb model

管理受信本机模型

```text
javdb model COMMAND
```

示例：`javdb model --help`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--json` | `bool` | 否 | `false` | 机器可读的 JSON，适用于全部模型子命令 |

### javdb model list

列出可用模型、用途选择与资源状态

```text
javdb model list
```

示例：`javdb model list --json`

### javdb model install

安装模型修订及其运行库

```text
javdb model install MODEL@REVISION
```

示例：`javdb model install ddddocr/common-old@r1` · 写入文件

### javdb model use

为用途选择模型修订

```text
javdb model use PURPOSE MODEL@REVISION
```

示例：`javdb model use captcha ddddocr/common-old@r1` · 修改本地状态

### javdb model remove

移除模型文件，保留用途选择与共享运行库

```text
javdb model remove MODEL@REVISION
```

示例：`javdb model remove ddddocr/common-old@r1` · 修改本地状态

## 辅助工具

### javdb update

检查或安装更新

```text
javdb update
```

示例：`javdb update --check --json` · 省略 `--check` 会执行更新

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--check` | `bool` | 否 | `false` | 检查更新，但不安装 |
| `--json` | `bool` | 否 | `false` | 以 JSON 格式打印更新检查状态（需要 --check） |
| `--prerelease` | `bool` | 否 | `false` | 包含预发布版本更新 |

### javdb help

任意命令的帮助信息

```text
javdb help [COMMAND]
```

示例：`javdb help search`

### javdb completion

为指定的 shell 生成自动补全脚本

```text
javdb completion COMMAND
```

示例：`javdb completion --help`

### javdb completion bash

生成 bash 的自动补全脚本

```text
javdb completion bash
```

示例：`javdb completion bash`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | 否 | `false` | 禁用补全描述 |

### javdb completion fish

生成 fish 的自动补全脚本

```text
javdb completion fish
```

示例：`javdb completion fish`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | 否 | `false` | 禁用补全描述 |

### javdb completion powershell

生成 powershell 的自动补全脚本

```text
javdb completion powershell
```

示例：`javdb completion powershell`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | 否 | `false` | 禁用补全描述 |

### javdb completion zsh

生成 zsh 的自动补全脚本

```text
javdb completion zsh
```

示例：`javdb completion zsh`

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| `--no-descriptions` | `bool` | 否 | `false` | 禁用补全描述 |

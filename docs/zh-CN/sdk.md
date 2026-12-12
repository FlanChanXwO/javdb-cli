# javdb Go SDK

[文档导航](index.md) · [English](../en/sdk.md)

公开入口为 `github.com/FlanChanXwO/javdb-cli/sdk`（`package javdb`）。CLI 与 SDK
共用同进程 JavDB 源实现。应用应固定已发布的模块 tag。

## 创建与查询

```go
import (
    "context"
    "github.com/FlanChanXwO/javdb-cli/sdk"
    "github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

client, err := javdb.New(javdb.WithHost(javdb.HostMirror))
if err != nil { return err }
ctx := context.Background()
page, err := client.Movies().Search(ctx, movie.SearchRequest{
    Keyword: "ABC-123",
    Page: 1,
})
if err != nil { return err }
for _, item := range page.Items {
    // item.ID、item.Number、item.Title、item.ReleaseDate、item.Fields
}
```

`New` 保持离线构造，默认使用 mirror、英文和 20 秒请求超时。选项包括 `WithHost`、
`WithToken`、`WithProxy`、`WithDeviceUUID`、`WithTimeout`、`WithLanguage`、
`WithImageSearch`。host 支持 `mirror`、`main` 或明确的 base URL。需要跨进程提交
登录挑战时，由应用提供稳定的设备 UUID。凭据、设备、线路和标签缓存由调用方持久化。

## 领域与结果

| 入口 | 操作 |
| --- | --- |
| `Movies()` | `Get`、`ResolveNumber`、`ResolveNumberExact`、`Search`、`ListMagnets`、`ListReviews` |
| `Entities()` | actor、series、maker、director、code、list 的 `Search`、`Resolve`、`Get`、`ListMovies`、`AllMovies` |
| `Lists()` | `ListMine`、`ListRelated`、`Get`、`ListMemberships`、`AddMovie`、`RemoveMovie` |
| `Library()` | `UpdateEntry`、`RemoveEntry`、`AllWatched`、`AllWantToWatch`、`ListRecent`、`AllCollected` |
| `Tags()` | `Fetch` 拉取双语目录，磁盘写入由调用方决定 |
| `Rankings()` | `ListMovies`、`ListActors`、`ListPlaybackMovies`、`Top250` |
| `Auth()` | `FetchCaptcha`、`LoginWithCaptcha`、`Login`、`Check`、`ResolveUserID`、`Token`、`SetToken`、`DeviceUUID` |
| `Media()` | `List`、`Download`、`Probe` |
| `ImageSearch()` | `Search`、`SearchAndLink` |
| `Routing()` | `Select` 显式发现与验证线路 |
| `JavDB()` | `GetMovie` 同时返回原生数据、HTTP 原始响应与影片投影。`Search`、`Browse`、`ListMovieReviews` 接收 JavDB 专属查询选项。 |

公开叶包定义领域请求、具名模型和窄接口。只取详情的调用方可接收 `movie.Reader`，
关键词搜索用 `movie.Searcher`，精确番号查询用 `movie.ExactNumberResolver`。
`client.Movies()` 同时满足这些接口。`movie.Movie`、`movie.Magnet`、
`movie.Review`、`entity.Entity`、`list.List` 提供源内 ID 和实际使用的字段；
`Fields` 保留完整源对象。页结果 `Data` 保留全部响应维度及分页字段。
后续操作直接使用同一来源返回的 ID。

`ResolveNumber` 去除首尾空白，优先匹配大小写不敏感的完整番号，再接受唯一的格式等价
番号。`ResolveNumberExact` 要求大小写不敏感的完整相等。缺失与歧义均返回错误。
图片联动始终使用精确匹配。

搜索、浏览、实体作品、片单页和评论各请求指定的一页。`Movies().Search` 接收关键词和页码。
使用分区、排序、搜索维度或服务端条数参数时，将 `sdk/javdb` 导入为 `native`，调用
`client.JavDB().Search(ctx, native.SearchQuery{Keyword: "ABC-123", Zone: native.ZoneCensored, Dimension: native.DimensionMovie, Limit: 5})`。
`JavDB().Search` 返回 `native.SearchResult`：`Movies` 仅投影 `movies` 维度，`Data` 保留全部
原生维度与分页字段，以及出错时已取得的数据。`Movies().Search` 继续返回 `movie.Page`。

```go
result, err := client.JavDB().Search(ctx, native.SearchQuery{
    Keyword: "演员名", Dimension: "actor",
})
// err 非 nil 时也可检查 result.Data["actors"]。
// result.Movies 仅包含响应中 movies 维度的影片。
if err != nil { return err }
```

标签与日期筛选使用 `native.BrowseQuery`，实体作品查询使用 `native.EntityMoviesQuery`。
`Movies().ListReviews` 用 `movie.ReviewsRequest{Page: 1}` 指定页码，默认每页 20 条。
需要指定条数时，调用 `JavDB().ListMovieReviews(ctx, movieID, native.ReviewQuery{Page: 1, Limit: 10})`。显式的
`AllMovies`、`AllWatched`、`AllWantToWatch`、`AllCollected` 聚合既有分页，并同时保留
部分结果与错误；`ListRecent` 使用现有无分页端点。查询设置沿用各端点实际默认值。
排行接受 zone 名或数字字符串，周期接受 `day|week|month` 或 `daily|weekly|monthly`。

## 原生响应与错误

```go
response, err := client.JavDB().GetMovie(ctx, movieID)
// err 非 nil 时也可检查 response。
// response.Raw.StatusCode、response.Raw.Header、response.Raw.Body
// response.Data["movie"]、response.Movie.ID、response.Movie.Fields
if err != nil { return err }
```

`Data` 为 `map[string]json.RawMessage`，保留未知字段和 JSON 数字。`Raw.Body` 保存
业务信封解码前实际收到的字节。原生数据和通用投影来自同一次请求，共享当前 token、
设备、代理及 transport。HTTP、业务、解码与读取错误均连同可用响应返回；读取失败保留
已收到的字节。媒体继续采用流式读取。认证响应和私有字段应保存在应用的私有数据区，
避免写入日志。

```go
var rejected *apierror.AuthRequired
if errors.As(err, &rejected) {
    // 执行应用选定的登录流程。
}
var upstream *apierror.Error
if errors.As(err, &upstream) {
    // upstream.Action、upstream.Message 保留服务端错误。
}
```

错误类型来自 `sdk/apierror`；取消与底层错误链可通过 `errors.Is`、`errors.As` 判断。

## 认证

```go
challenge, err := client.Auth().FetchCaptcha(ctx)
if err != nil { return err }
// 展示 challenge.Image（GIF），收集 answer。
token, err := client.Auth().LoginWithCaptcha(ctx,
    username, password, challenge.Key, answer)
if err != nil { return err }
```

取题与提交使用同一线路、设备。验证码答案只提交一次。登录成功更新共享 token；失败或
取消保留当前 token。`ExpiresIn` 为服务端有效期。`Auth().Check` 只验证当前 token。
接受密码协议的服务端可使用 `Auth().Login`。OCR 模型准备、挑战文件、token 持久化和
共享重登策略归 CLI/session 或宿主应用管理。

## 片单与个人库写入

```go
memberships, err := client.Lists().ListMemberships(ctx, movieID)
if err != nil { return err }
err = client.Lists().AddMovie(ctx, listID, movieID)
// RemoveMovie 使用同一 listID、movieID 组合。
review, err := client.Library().UpdateEntry(ctx, movieID, library.UpdateRequest{
    Status: library.StatusWatched, Score: 5, Content: "评论内容",
})
```

从 `sdk/library` 导入 `UpdateRequest`。Status 为 `watched` 或 `want_watch`；状态、
评分和评论沿用一次合并提交。片单增删各提交一次远程写操作。宿主应用应取得账号写入授权。

## 线路与标签

`client.Routing().Select(ctx, routing.SelectOptions{PreferredHost: cachedHost,
Proxy: proxy, DeviceUUID: deviceUUID, Language: "en"})` 首次验证已有线路成功时，
`PreferredHostReused` 为 true，立即复用并跳过发现与全量测速。验证失败后发现并探测候选，
返回最快成功 URL，标记为 false，即使后来胜出的 URL 仍为 preferred host。`Timeout` 作用于
每次 probe，零值沿用 transport 默认值；测速零重试。以返回的具体 host 创建业务
client。`New(WithHost("auto"))` 保持离线。

`client.Tags().Fetch(ctx, "censored")` 拉取英文、繁体中文并返回 `tag.Taxonomy`。
缓存目录由调用方决定；CLI 保留现有标签缓存格式与刷新策略。

## 媒体

`Media().List` 返回 `media.Asset{Type, URL}`，顺序为缩略图、可选封面、预览图、
预览视频。`media.AssetsFromMovie(detail)` 从已有 `movie.Movie` 提取同一序列，
`media.AssetDescriptions(detail)` 返回对应的 TTY 标签，`media.DetectImageFormat(path)` 识别
本地图片格式。

`Media().Download(ctx, asset, target)` 返回写入字节数。图片在必要的 XOR 还原与验证
完成后原子发布，并保留已有目标。`.ts` 输出已解密验证的 MPEG-TS，`.mp4` 使用纯 Go
Fast Start remux，沿用 H.264/AAC-LC、每段一个 H.264 PID、至多一个 AAC PID、每个
ADTS 帧一个 raw data block，以及 AAC 单双声道约束。MP4 忽略 timed ID3；TS 沿用
自身的编码验证规则。取消时清理私有临时文件。

`Media().Probe(ctx, assets, media.ProbeOptions{Concurrency: 4})` 以固定
worker 流式探测、保留顺序并按 Type+URL 去重。并发零值使用 4；单项错误使元数据保持
未知，父 context 取消终止整次操作。每个 `media.AssetWithMetadata` 保留资源与元数据，
`Metadata.DurationSeconds` 为舍入后的整数秒。

## 以图搜番

`ImageSearch().Search(ctx, imagesearch.Request{Image: bytes,
Filename: "frame.jpg"})` 上传不超过 8 MiB 的 JPEG/PNG/WEBP，默认 provider 为 AVScan。
`SearchAndLink` 进一步为每个候选精确解析番号，保留 provider 顺序与逐项错误。
`imagesearch.LinkOptions{SkipMovieDetail: true}` 只解析 ID。

`imagesearch.LinkCandidates(ctx, resolver, response, options)` 经窄接口 `MovieResolver`
关联已有候选。CLI session 通过 `auth.WithRequestRecovery` 注入认证恢复，
重新登录后只重试被拒绝的 JavDB 请求，provider 上传保持单次。
`WithImageSearch(imagesearch.Options{MaxAttempts: 3})` 注入缓存及 provider 配置。
`MaxAttempts` 包含首次请求；小于等于零时使用三次总尝试。CLI TOML 键仍为
`reverse_search.retries`，继续表示总请求次数。缓存键继续按 source 隔离，
`BypassCache` 跳过读写，代理同时作用于 provider 请求。宿主应用负责上传授权与图片 URL
的出站访问策略。

## 破坏性迁移

保留 `/sdk` 作为构造入口，按使用的领域导入叶包。`MovieDetail` 迁至 `Movies().Get`，
`Search` 迁至 `Movies().Search(ctx, movie.SearchRequest{...})`，带来源筛选条件的搜索
使用 `JavDB().Search(ctx, native.SearchQuery{...})`。`SimpleLists` 迁至
`Lists().ListMemberships`，`Mark` 迁至 `Library().UpdateEntry`。消费具名结果字段，
展示边界按需投影完整 `Fields`。错误改用 `apierror` 类型，认证、媒体、反搜、选线模型
改从相应叶包导入；原生数据及 HTTP 响应经 `JavDB()` 获取。

旧 `Client.API()`、扁平方法、内部路径与废弃别名已经移除。CLI 命令、JSON、
`javdb.pipeline/v1`、资源流以及账号、配置、缓存文件继续沿用原有行为和格式。

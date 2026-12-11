# javdb Go SDK

[Documentation](../index.md) · [简体中文](../zh-CN/sdk.md)

The public SDK is imported from `github.com/FlanChanXwO/javdb-cli/sdk` and
declares `package javdb`. It is the same remote capability surface used by the
CLI; it does not load `auth.json` or manage local accounts for an application.

## Install and construct

Pin an exact published tag in applications:

```bash
go get github.com/FlanChanXwO/javdb-cli/sdk@vX.Y.Z
```

## Migrating from `/javdb`

This is a breaking import-path migration. Replace
`github.com/FlanChanXwO/javdb-cli/javdb` with
`github.com/FlanChanXwO/javdb-cli/sdk` in each import declaration, then resolve
dependencies at a release containing this move. The package name, public types,
and documented methods remain `javdb`, so selectors such as `javdb.New` do not
change. The former `/javdb` import path is no longer supported.

```go
client, err := javdb.New(
    javdb.WithHost(javdb.HostMirror),
    javdb.WithProxy("http://127.0.0.1:7890"),
    javdb.WithToken(existingJWT),
    javdb.WithLang("en"),
    javdb.WithDeviceUUID(stableDeviceUUID),
)
if err != nil {
    return err
}
```

Use `HostMain` or an explicit base URL only when the caller intends that route.
`WithTimeout` configures the HTTP client. For a stable device identity across
processes, a caller may use `javdb.LoadOrCreateDeviceUUID(path)` and pass the
returned value through `WithDeviceUUID`.

## Explicit auto host selection

`SelectAutoHost` explicitly probes the App API and returns the fastest host URL;
`javdb.New` never selects a host by itself, and `javdb.New(javdb.WithHost("auto"))`
does not go online. After a selection, construct the client with the concrete host:

```go
result, err := javdb.SelectAutoHost(ctx, javdb.AutoHostOptions{
    PreferredHost: cachedHost, // optional; the last verified host to reuse
    Proxy:         proxy,
    DeviceUUID:    deviceUUID,
    Lang:          "en",
})
if err != nil {
    return err
}
client, err := javdb.New(javdb.WithHost(result.Host), javdb.WithToken(token))
if err != nil {
    return err
}
```

`AutoHostOptions.PreferredHost` is verified first. When it succeeds, the SDK
returns that same host immediately with `result.ReusedPreferred == true`; it does
not probe or rank the remaining candidates, and the caller does not need to
rewrite its route cache. Only when the preferred host cannot be reused does the
SDK discover and probe candidates, then return the fastest successful host with
`ReusedPreferred == false`. The SDK never persists either result. `Latency` is
the returned host's single `/startup` request duration. Selection probes use zero
retries so latency samples are never polluted by retries. `AutoHostOptions.Timeout`
applies to every probe request, including preferred-host validation; zero uses the
transport's existing 20-second default. A cancelled context aborts selection immediately.

## Authentication

```go
ctx := context.Background()
challenge, err := client.FetchLoginCaptcha(ctx)
if err != nil {
    return err
}
```

Present `challenge.Image` (decoded GIF bytes) to the user and collect `answer`.
`challenge.ExpiresIn` is the server-reported validity duration. Keep the same
client and submit that challenge's key with the answer:

```go
token, err := client.LoginWithCaptcha(ctx, username, password, challenge.Key, answer)
if err != nil {
    return err
}
userID, username, err := client.ResolveUserID(ctx)
```

Successful login stores the token on the client. The existing
`Login(ctx, username, password)` method retains the password-only protocol for
callers whose server accepts it. Captcha retrieval and both login methods honor
context cancellation. The caller owns credentials and persistence. Do not put a
JWT or password in a log, panic, error wrapper, or test fixture.

`client.CheckAuth(ctx)` verifies the current token with the server and returns
an authentication error when rejected; it never refreshes or persists credentials.
`ResolveUserID` remains an identity resolver and can decode local JWT claims.
`LinkImageCandidates(ctx, resolver, response, opts)` links an existing reverse-search
response using an `ImageMovieResolver` (`ResolveMovieIDExact`, `MovieDetail`).
It preserves candidate order and partial errors, allowing caller-owned authentication
without repeating the provider upload. `SearchByImage` retains its existing behavior.

## Operations

All `Client` operations that perform network requests forward `ctx`
cancellation and deadlines to the underlying App API transport (passing a `nil`
context falls back to `context.Background()`).

| Capability | Methods |
| --- | --- |
| Discovery | `Search`, `MovieDetail`, `ResolveMovieID`, `Browse`, `ResolveTags` |
| Reviews | `MovieComments` |
| Local movie assets | `MovieAssets`, `DownloadMovieAsset`, `MovieAsset`, `MovieAssetsFromDetail`, `MovieAssetDescriptions`, `ImageAssetFormat` |
| Entity graph | `ResolveEntity`, `EntityDetail`, `EntityMovies`, `AllEntityMovies` |
| Magnets | `MovieMagnets`, `FilterMagnets`, `PickBestMagnet`, `RankMagnets`, `MagnetURI` |
| Rankings | `RankingsMovies`, `RankingsActors`, `RankingsPlayback`, `Top250` |
| Personal state | `WatchedMovies`, `WantMovies`, `Mark`, `Unmark`, `Collected`, `RecentViewed` |
| Lists | `MyLists`, `ListInfo`, `RelatedLists`, `SimpleLists`, `AddToList`, `RemoveFromList` |
| Tag taxonomy | `RefreshTagTaxonomy`, `LoadOrRefreshTaxonomy` |

`ResolveMovieID(ctx, number)` trims surrounding whitespace and first tries a
case-insensitive full-number match. If no exact match exists, one unambiguous
formatting-equivalent number (such as a separator difference) is accepted.
Multiple distinct movie IDs or fuzzy-only candidates return an error; the
resolver never falls back to the first search result.

`RankingsMovies` and `RankingsPlayback` accept the zone names `censored`,
`uncensored`, `western`, and `fc2`, as well as an already numeric string. Known
names are normalized before the request. All three ranking methods accept
`day`, `week`, or `month`, as well as the API forms `daily`, `weekly`, or
`monthly`. `RankingPeriod` exposes the short-to-API mapping; `ActorPeriod`
remains as a deprecated compatibility alias.

Many list operations return `SearchResult`, with helpers for the response
dimension:

```go
result, err := client.Search(ctx, "SSIS", javdb.SearchOptions{
    Zone:  "censored",
    Limit: 10,
})
movies := result.Movies()
actors := result.Named("actors")
```

`MovieComments(ctx, movieID, page, limit)` requests exactly one page and never
walks subsequent pages. Non-positive values use page `1` and limit `20`, which
matches the CLI's one-page default.

`MovieAssets(ctx, movieID)` returns the movie's media assets as a minimal
`MovieAsset{Type, URL}` sequence in a fixed order:
thumbnail, cover (when the detail provides one), every preview image
(`large_url` preferred, falling back to `thumb_url`), then the preview video.
Missing items are skipped, so the length varies per movie. `Type` is only
`"image"` or `"video"`. The model deliberately carries no metadata such as
dimensions, duration, id, index, or role.

`DownloadMovieAsset(ctx, asset, target)` downloads one asset to an exact path
and returns the written byte count. Images are validated (XOR unwrap when the
CDN obfuscates, then magic-byte checks) and published atomically without any
format conversion. Videos select the output format by target extension:
`.ts` keeps the decrypted, validated MPEG-TS; `.mp4` produces a fast-start MP4
(ftyp → moov → mdat) via a pure-Go remux of the H.264/AAC stream — no ffmpeg,
no transcoding; any other extension returns
`unsupported video output format`. Unsupported codecs (HEVC, AC-3, ...) fail
explicitly. Context cancellation stops every stage and leaves no output file.

MP4 requires exactly one H.264 PID and at most one AAC-LC PID per segment,
with one raw data block per ADTS frame. Only channel configurations 1 (mono)
and 2 (stereo) are remuxed; extra tracks or unsupported AAC profiles, block
counts, or channel configurations fail explicitly. Timed ID3 is ignored in MP4.
TS publication validates the media structure and video timeline
while preserving ADTS bytes without the MP4
profile/block/channel-configuration restrictions.

`ProbeMovieAssets(ctx, assets, options)` probes selected image and preview-video
assets with a fixed worker pool, preserving input order and deduplicating by
`Type + URL`. `MovieAssetProbeOptions.Concurrency == 0` uses the default `4`;
negative values are rejected. Metadata is best-effort per asset, including a
media request that times out on its own; cancelling or expiring the caller's
context fails the whole call. Image dimensions are reported
as `Width`/`Height`; preview-video `Duration` is an integer number of seconds,
rounded from the HLS duration. The method streams headers/segments and does not
download complete image or video payloads.

`MovieAssetsFromDetail` / `MovieAssetDescriptions` map an already-fetched
detail map to the same asset sequence and TTY-only description texts; keep
descriptions out of machine output. `ImageAssetFormat(path)` reports the
detected image format for local naming.

```go
assets, err := client.MovieAssets(ctx, movieID)
if err != nil {
    return err
}
for _, asset := range assets {
    if asset.Type == "video" {
        _, err := client.DownloadMovieAsset(ctx, asset, "/chosen/output/preview.mp4")
        return err
    }
}
```

This API writes only thumbnail/preview assets; it does not download a full movie
or a magnet target. This is a breaking change: the path-per-type
`DownloadMovieAssets`, `MovieAssetDownloadOptions`, and
`MovieAssetDownloadResult` API was removed without aliases.

Methods that update watch/want state or refresh the local public tag cache are
mutations. Call them only when the application has explicit authority to do so.
Local asset writes are local file writes and likewise require an explicitly
chosen destination from the application user.

## Errors and compatibility

```go
var authRequired *javdb.AuthRequired
if errors.As(err, &authRequired) {
    // Re-authenticate through the caller's chosen credential flow.
}

var apiError *javdb.APIError
if errors.As(err, &apiError) {
    // The App API returned success:0 with a server-side failure.
}
```

The public package is the supported integration boundary. `internal/` paths,
wire payloads, signing details, and the `Client.API` escape hatch are not a
stable external contract. Pin a module version and use documented methods and
types in integrations.

## Reverse image search

The SDK exposes image reverse search with strict JavDB linking through the same
`Client`:

```go
result, err := client.SearchByImage(ctx, javdb.ReverseSearchRequest{
    Image:    imageBytes, // raw JPEG/PNG/WEBP, ≤ 8 MiB
    Filename: "frame.jpg",
    Source:   javdb.ReverseSearchSource{Name: "builtin"}, // or a custom HTTP source
}, javdb.ImageSearchOptions{})
if err != nil {
    // Top-level provider failure; never a fabricated empty result.
}
for _, match := range result.Matches {
    // match.Candidate.VideoCode, match.MovieID, match.Movie, match.Error
}
```

- `ReverseSearch` uploads the raw image to the selected source (built-in AVScan
  or a declared external HTTP(S) source) and returns normalized candidates and
  frames. Sources use the fixed multipart field `file`.
- `SearchByImage` runs strict, case-insensitive, full-equality number matching
  (`ResolveMovieIDExact` — no first-hit fallback) for every candidate
  concurrently and restores provider order; per-candidate failures are
  `ImageSearchError` values and never abort the batch. Set
  `ImageSearchOptions{SkipMovieDetail: true}` to resolve only the movie ID
  without fetching full details — useful when only the ID is needed (e.g.
  magnet lookups).
- `ReverseSearchCache` is an injectable interface (`Get`/`Put` keyed by
  `"<source>:<image SHA-256>"` so different providers never share entries);
  the SDK never reads `~/.javdb-cli`. A cache hit skips the provider;
  `BypassCache` disables it per request. The cache must never store the
  original image, auth headers, or JavDB details.
- `ReverseSearchOptions` configures retries (3 total requests), the 30s/60s
  backoff, and the 60s per-request timeout. `WithReverseSearch` injects them;
  `javdb.New` itself never touches the network.
- `WithProxy`'s proxy is reused for provider requests.

Privacy and network boundary: reverse search uploads your image to the
configured provider (AVScan by default), and image URLs may target private
networks. Embedding servers must enforce their own egress boundary.

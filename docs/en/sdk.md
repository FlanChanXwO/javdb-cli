# javdb Go SDK

[Documentation](index.md) · [简体中文](../zh-CN/sdk.md)

Import `github.com/FlanChanXwO/javdb-cli/sdk` (`package javdb`). The CLI uses the
same `javdb.Client` implementation. Pin a published module tag in applications.

## Construct and query

```go
import (
    "context"
    "github.com/FlanChanXwO/javdb-cli/sdk"
    "github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

client, err := javdb.New(javdb.WithHost(javdb.HostMirror))
if err != nil { return err }
ctx := context.Background()
page, err := client.SearchMovies(ctx, movie.SearchRequest{
    Keyword: "ABC-123",
    Page: 1,
})
if err != nil { return err }
for _, item := range page.Items {
    // item.ID, item.Number, item.Title, item.ReleaseDate, item.Fields
}
```

`New` performs no network requests. Its defaults remain mirror host, English and
a 20-second request timeout. Options are `WithHost`, `WithToken`, `WithProxy`,
`WithDeviceUUID`, `WithTimeout`, `WithLanguage` and `WithImageSearch`. A host can be
`mirror`, `main` or an explicit base URL. Pass a stable application-owned device
UUID when login challenges must survive across processes. The application owns
credential, device, route and taxonomy persistence.

## Domains and results

| Domain | Methods on `*javdb.Client` |
| --- | --- |
| Movies | `GetMovie`, `ResolveMovieNumber`, `ResolveMovieNumberExact`, `SearchMovies`, `ListMovieMagnets`, `ListMovieReviews` |
| Entities | `ResolveEntity`, `GetEntity`, `SearchEntities`, `ListEntityMovies`, `AllEntityMovies` |
| Lists | `ListMyLists`, `ListRelatedLists`, `GetList`, `ListMovieMemberships`, `AddMovieToList`, `RemoveMovieFromList` |
| Library | `UpdateLibraryEntry`, `RemoveLibraryEntry`, `AllWatched`, `AllWantToWatch`, `ListRecentMovies`, `AllCollected` |
| Rankings | `ListMovieRankings`, `ListActorRankings`, `ListPlaybackRankings`, `Top250` |
| Media | `ListMovieAssets`, `DownloadAsset`, `ProbeAssets` |
| ImageSearch | `SearchByImage`, `SearchAndLinkImage` |
| Tags | `FetchTaxonomy` |
| Routing | `SelectHost` |
| Auth | `Login`, `LoginWithCaptcha`, `FetchCaptcha`, `CheckAuth`, `ResolveUserID`, `Token`, `SetToken`, `DeviceUUID` |
| JavDB | `GetMovieResponse`, `Search`, `Browse`, `QueryMovieReviews` |

All methods share one client. Import the models you need and define narrow interfaces at the call site. `movie.Movie`,
`movie.Magnet`, `movie.Review`, `entity.Entity` and
`list.List` expose stable source-local identity and consumed fields. Their
`Fields` retain complete source objects for application-specific data. Page
`Data` retains every response dimension and pagination field. IDs belong to the
source; pass them unchanged to subsequent operations.

`ResolveMovieNumber` trims whitespace and prefers case-insensitive full equality,
then accepts one unambiguous formatting-equivalent number. `ResolveMovieNumberExact`
requires case-insensitive full equality. Missing and ambiguous matches return
errors. Image linking always uses exact matching.

Search, browse, entity/list pages and `ListMovieReviews` each fetch one page.
`SearchMovies` accepts keyword and page. For zone, sort, dimension or limit controls, import `sdk/javdb` as `javdbapi` and use `client.Search`.
`javdbapi.SearchResult.Data` retains all dimensions, pagination and any data received with an error.
For typed results, read `page.Items` from `SearchMovies` or `SearchEntities`.

```go
result, err := client.Search(ctx, javdbapi.SearchQuery{
    Keyword: "Actor name", Dimension: "actor",
})
// Inspect result.Data["actors"] even when err != nil.
if err != nil { return err }
```

Use `javdbapi.BrowseQuery` for tags and date filters and `javdbapi.EntityMoviesQuery`
for entity filmographies. `ListMovieReviews` uses `movie.ReviewsRequest{Page: 1}`
with the source's default of 20 reviews. Set an explicit page size with
`QueryMovieReviews(ctx, movieID, javdbapi.ReviewQuery{Page: 1, Limit: 10})`.
Explicit `AllEntityMovies`, `AllWatched`,
`AllWantToWatch` and `AllCollected` aggregate the existing source pages and retain
partial results with errors. `ListRecentMovies` returns the existing unpaged endpoint.
JavDB query settings retain their endpoint-specific defaults. Rankings accept
zone names and numeric zone strings; periods accept `day|week|month` or
`daily|weekly|monthly`.

## Native responses and errors

```go
response, err := client.GetMovieResponse(ctx, movieID)
// Inspect response even when err != nil.
// response.Raw.StatusCode, response.Raw.Header, response.Raw.Body
// response.Data["movie"], response.Movie.ID, response.Movie.Fields
if err != nil { return err }
```

`Data` is `map[string]json.RawMessage`, preserving unknown source fields and JSON
numbers. `Raw.Body` contains actual response bytes captured before envelope
decoding. Native data and the common projection come from that same request,
using the client's current token, device, proxy and transport. HTTP, business,
decode and read failures return available data alongside the error; a failed
body read retains partial bytes. Streaming media follows its existing streaming
path. Treat authenticated raw bodies and private fields as private application
data and keep them out of logs.

```go
var rejected *apierror.AuthRequired
if errors.As(err, &rejected) {
    // Run the application's chosen login flow.
}
var upstream *apierror.Error
if errors.As(err, &upstream) {
    // upstream.Action and upstream.Message retain the server failure.
}
```

Import errors from `sdk/apierror`. Context cancellation and wrapped underlying
errors remain observable with `errors.Is` and `errors.As`.

## Authentication

```go
challenge, err := client.FetchCaptcha(ctx)
if err != nil { return err }
// Present challenge.Image (GIF bytes) and collect answer.
token, err := client.LoginWithCaptcha(ctx,
    username, password, challenge.Key, answer)
if err != nil { return err }
```

Use the same host and device that issued the challenge. Login submits the answer
once. Successful login updates the shared token; failed or cancelled login
leaves the current token unchanged. `ExpiresIn` is the server-reported lifetime.
`CheckAuth` verifies the token without refreshing or persisting it. Password-only
`Login` remains available for servers accepting that protocol. OCR model
preparation, challenge files, token persistence and shared re-login policy belong
to CLI/session or the embedding application.

## Membership and library writes

```go
memberships, err := client.ListMovieMemberships(ctx, movieID)
if err != nil { return err }
err = client.AddMovieToList(ctx, listID, movieID)
// RemoveMovie uses the same list/movie identity pair.
review, err := client.UpdateLibraryEntry(ctx, movieID, library.UpdateRequest{
    Status: library.StatusWatched, Score: 5, Content: "Review text",
})
```

Import `sdk/library` for `UpdateRequest`. Status is `watched` or `want_watch`.
Status, score and content are submitted together in the existing single remote
operation. Membership mutations each submit one remote write. Authorize account
mutations explicitly in the embedding application.

## Routes and tags

`client.SelectHost(ctx, routing.SelectOptions{PreferredHost: cachedHost,
Proxy: proxy, DeviceUUID: deviceUUID, Language: "en"})` verifies the preferred host
first. When this initial verification succeeds, `PreferredHostReused` is true and
selection returns immediately, skipping discovery and full probing. Otherwise it
discovers and probes candidates, returning the fastest successful URL with the flag
false, even if that URL is the preferred host. `Timeout` applies per
probe, zero retains the transport default, and probes use zero retries. Construct
a new client with the returned concrete host. `New(WithHost("auto"))` stays offline.

`client.FetchTaxonomy(ctx, "censored")` fetches English and Traditional Chinese
names into `tag.Taxonomy`. The caller decides whether and where to cache it. CLI tag
resolution retains the existing on-disk taxonomy format and refresh policy.

## Media

`ListMovieAssets` returns `media.Asset{Type, URL}` in thumbnail, optional cover,
preview image, then preview video order. `media.AssetsFromMovie(detail)` extracts
the same assets from an already-fetched `movie.Movie`; `media.AssetDescriptions(detail)`
returns matching TTY labels. `media.DetectImageFormat(path)` identifies a local image.

`DownloadAsset(ctx, asset, target)` returns written bytes. Images undergo XOR
restoration where needed and validation before atomic no-replace publication.
Video targets use `.ts` for validated decrypted MPEG-TS and `.mp4` for pure-Go
Fast Start remux, preserving H.264/AAC-LC restrictions, one H.264 PID and at most
one AAC PID per segment, one raw data block per ADTS frame, and mono/stereo AAC.
Timed ID3 is ignored for MP4. TS retains its existing codec validation rules.
Cancellation cleans private temporary files and existing destinations remain intact.

`ProbeAssets(ctx, assets, media.ProbeOptions{Concurrency: 4})` streams
metadata with bounded workers, preserving order and deduplicating Type+URL.
Zero concurrency uses four workers. Per-asset failures leave metadata unknown;
parent cancellation fails the operation. Each `media.AssetWithMetadata` retains the asset and
its metadata; `Metadata.DurationSeconds` is rounded integer seconds.

## Reverse image search

`SearchByImage(ctx, imagesearch.Request{Image: bytes,
Filename: "frame.jpg"})` uploads JPEG/PNG/WEBP bytes up to 8 MiB to the selected
provider; the default is AVScan. `SearchAndLinkImage` additionally resolves every
candidate through strict movie-number matching, preserving provider order and
per-candidate errors. `imagesearch.LinkOptions{SkipMovieDetail: true}` resolves IDs only.

`imagesearch.LinkCandidates(ctx, resolver, response, options)` links already-fetched
candidates through the narrow `MovieResolver` interface. CLI session attaches
its authentication policy through `auth.WithRequestRecovery`. After re-login,
it retries the rejected JavDB request and keeps the provider upload single.
Inject a cache and provider settings with `WithImageSearch(imagesearch.Options{MaxAttempts: 3})`.
`MaxAttempts` includes the initial request; values <= 0 use three total attempts.
The CLI TOML key remains `reverse_search.retries`, with the same total-attempt meaning.
Cache keys retain source isolation; `BypassCache` skips reads and writes. The
client proxy also applies to provider requests. Authorize uploads and enforce
application egress policy when accepting image URLs from users.

## Breaking migration

Keep the root `/sdk` import for construction, then import each used leaf domain.
Replace flat calls such as `MovieDetail` with `GetMovie`, keyword `Search`
with `SearchMovies(ctx, movie.SearchRequest{...})`, filtered search with
`Search(ctx, javdbapi.SearchQuery{...})`, `SimpleLists` with
`ListMovieMemberships`, and `Mark` with `UpdateLibraryEntry`. Read named
result fields or explicitly project `Fields` at a presentation boundary.
Replace root error types with `apierror` types, and root auth/media/image/routing
models with their leaf package types. Use `GetMovieResponse` for native data and raw HTTP.
The former `Client.API()`, obsolete signatures, internal paths and deprecated aliases
are removed. CLI commands, JSON, `javdb.pipeline/v1`, resource streams and
persisted account/config/cache formats retain their established behavior.

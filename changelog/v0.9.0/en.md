# v0.9.0 — 2026-12-13

## Breaking changes

- Linux users need glibc to start `javdb`, even for commands that do not load a model. On Alpine or other musl systems, switch to a glibc environment or use the official Debian-based container. ([#121](https://github.com/FlanChanXwO/javdb-cli/pull/121))
- The Go SDK removes `Client.API()`. Call methods directly on `*javdb.Client`. Replace `Search(ctx, keyword, options)` with `SearchMovies(ctx, movie.SearchRequest{Keyword: keyword})` and read `page.Items`. For filters or other dimensions, pass a `SearchQuery` from `sdk/javdb` to `Search` and read `result.Data`. ([#123](https://github.com/FlanChanXwO/javdb-cli/pull/123))
- Migrate `WithLang` to `WithLanguage`, `WithReverseSearch` to `WithImageSearch`, and `FetchLoginCaptcha` to `FetchCaptcha`. Replace `MovieDetail` with `GetMovie` with an internal ID, or `GetMovieResponse` for the projection, data and raw response in one call. See the [SDK reference](https://pkg.go.dev/github.com/FlanChanXwO/javdb-cli@v0.9.0/sdk) for the new domain types. ([#123](https://github.com/FlanChanXwO/javdb-cli/pull/123))

## Added

- Check which of your lists contain a movie with `javdb lists simple NUMBER`. Add or remove it with `javdb lists add NUMBER --list LIST_ID` or `javdb lists remove NUMBER --list LIST_ID`. The SDK exposes `ListMovieMemberships`, `AddMovieToList` and `RemoveMovieFromList`. ([#120](https://github.com/FlanChanXwO/javdb-cli/pull/120))
- Interactive sign-in now uses local captcha recognition. The first use downloads the model and runtime if needed. Use `javdb auth login --manual-captcha` for manual entry, or `javdb model list` to inspect installed resources. Automation can opt in with `--ocr --json`; `--json` alone keeps the two-step flow. ([#121](https://github.com/FlanChanXwO/javdb-cli/pull/121))
- Configure captcha retries under `[captcha.retry]`. Choose random, fixed, linear or exponential delays. Set `max_retries = 0` for one attempt. After automatic attempts run out, interactive users can switch to manual entry. Cancellation, invalid credentials and rate limiting stop the attempt immediately. ([#125](https://github.com/FlanChanXwO/javdb-cli/pull/125))

## Changed

- Captcha preprocessing uses Lanczos resampling. The default is now five retries after the first attempt, with a random 500 ms to 1 s wait before each retry. ([#126](https://github.com/FlanChanXwO/javdb-cli/pull/126))
- SDK requests propagate context cancellation and deadlines to the underlying API calls. ([#119](https://github.com/FlanChanXwO/javdb-cli/pull/119))
- The [bilingual guides](https://github.com/FlanChanXwO/javdb-cli/tree/v0.9.0/docs/usage) now include installation instructions, a command index, configuration tables, and Bash and Python examples. ([#124](https://github.com/FlanChanXwO/javdb-cli/pull/124))
- The javdb-cli Skill bundles guidance on pipelines, partial failures and troubleshooting so agents can consult local help without a source checkout. ([#127](https://github.com/FlanChanXwO/javdb-cli/pull/127))

## Fixed

- On first use, the CLI selects `zh-CN` for Chinese locales and `en` otherwise, both for the first API request and for new configuration files. Existing settings are preserved. Use `javdb config set lang zh-CN` to switch an existing installation. ([#128](https://github.com/FlanChanXwO/javdb-cli/pull/128))

## New Contributors

- [@monkeyagent-x](https://github.com/monkeyagent-x) made their first contribution. ([#119](https://github.com/FlanChanXwO/javdb-cli/pull/119))

**Full Changelog**: [v0.8.6...v0.9.0](https://github.com/FlanChanXwO/javdb-cli/compare/v0.8.6...v0.9.0)

<!-- internal: https://github.com/FlanChanXwO/javdb-cli/pull/122 https://github.com/FlanChanXwO/javdb-cli/pull/129 https://github.com/FlanChanXwO/javdb-cli/pull/130 -->

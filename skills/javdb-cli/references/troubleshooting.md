# Errors, Network, and Routing

Inspect exit status and actual stderr before parsing output. An authentication, network, validation, or filesystem failure is not an empty successful result.

- **Missing binary:** report it; use [install.md](install.md) only for an explicit install/repair request.
- **Authentication:** diagnose with `auth check --json` when needed. Use [auth.md](auth.md) for requested login; do not read `auth.json` or enable auto-relogin automatically.
- **Host routing:** CLI `host` defaults to `auto`; it validates/reuses a cached route or explicitly discovers a replacement. Fixed `main`, `mirror`, or a custom URL changes the destination. Do not confuse this with the SDK's mirror default or change it without the requested scope.
- **Proxy:** use `--proxy URL` only for the supplied/authorized proxy on this invocation. Supported schemes: HTTP(S), SOCKS4/4A/5/5H. SOCKS needs an explicit port. Persisting `https_proxy` is a separate configuration write. Do not assume a developer's loopback proxy exists on the execution host, and do not replace a rejected blank proxy with a silent direct connection.
- **Authentication recovery:** every business command uses the default token. Anonymous rejection prompts `javdb auth login`; invalid saved credentials prompt re-login. Explicit `auto_relogin=true` enables one shared re-login and replays only failed JavDB operations, preserving successful items and provider uploads.
- **API/status/format failures:** report the redacted cause. Do not invent retry counts, request caps, browser scraping, or a silent source fallback.
- **Output parsing:** failed commands need not produce JSON. Default piped text and `--ndjson` are different protocols; match the consumer and retain per-item failures and final status.
- **Image search:** upload requires an authorized source; cache hits do not prove current upstream availability. A partial candidate failure can coexist with valid output and a nonzero exit.
- **Assets:** see [media.md](media.md) for optional probe metadata versus verified download success. Existing targets and unsupported media must fail visibly, not be overwritten or disguised as empty files.
- **Updates:** use the read-only check first; a signature/hash/source failure blocks replacement. Do not reroute data-host configuration or manually execute an unverified archive as a workaround.

Keep credentials, source images, signed/private URLs, account files, and raw responses out of diagnostic artifacts. Report what remains unverified rather than claiming a repair after changing unrelated configuration.

## Inspect configuration without changing it

Run `javdb config get host` for the configured route. Flags override environment, then file, then defaults. `--host` overrides `JAVDB_HOST`. `--proxy` overrides `HTTPS_PROXY`, `https_proxy`, `ALL_PROXY` and `all_proxy` in that order. Report only the relevant setting; proxy URLs may contain credentials. Release updates use separate transport.

Use `javdb cache reverse-search --source NAME` for source-specific statistics. See [discovery](discover.md) for cache bypass and [state changes](state.md) before clearing any entries.

# Pipelines and batch results

Choose the format accepted by the next command. Verify both ends with local `--help`.


Use the user's requested scope. Supply a positive `--limit` only when supported and appropriate to that scope; never add an arbitrary limit, page cap, timeout, or retry to save context. `--all` is command-specific and only for an explicit exhaustive traversal. `comments` reads one selected page (default page 1, limit 20), not an automatic all-pages loop.

TTY stdout defaults to human-readable text. Piped stdout normally uses stable text references/URIs; **explicit `--ndjson`** selects `javdb.pipeline/v1` envelopes. `--json` retains the command's aggregate/legacy shape where applicable and is mutually exclusive with `--ndjson`. Inspect exit status before parsing: failures may leave stdout empty. Diagnostics use stderr with `--log-format text|json` (default text) and `--log-level debug|info|warning|error` (default info). Help/prompts follow system locale: English or Simplified Chinese. `lang` controls API responses separately; keep machine field names and codes unchanged.

Most data commands accept non-TTY batch input. Explicit positional arguments plus non-empty stdin are ambiguous and fail. Login, password prompts, and `config set` are outside this generic pipeline path. Batch failures can preserve successful items and still exit nonzero; report both rather than calling them empty results.

Movie/list/entity envelopes carry their actual kind and stable ID; list/entity payloads live in `data.list`/`data.entity`. Missing stable IDs fail, while a missing display name can use the ID as `ref`. A known movie ID bypasses number resolution; never infer one from a title. Assets use a separate `TYPE<TAB>URL` stream.

## Follow matches by internal ID

```bash
set -o pipefail
javdb search ABC-123 --ndjson | javdb detail --ndjson
```

For a list of numbers, feed one per line:

```bash
set -o pipefail
printf '%s\n' ABC-123 DEF-456 | javdb detail --ndjson
```

Preserve input order. For each `javdb.pipeline/v1` record, check `kind` before reading the payload. For `kind=error` retain the affected reference and `data.command`, `data.stage`, `data.code` and redacted `data.message`. Keep valid records even on exit 1. In Bash, capture `statuses=("${PIPESTATUS[@]}")` immediately after the pipeline if you need per-stage exit codes.

Never forward a failed record as a new write target. For a media pipe use [the asset stream](media.md); for routing or authentication errors see [troubleshooting](troubleshooting.md).

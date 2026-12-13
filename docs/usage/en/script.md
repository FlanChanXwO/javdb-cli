# Scripting & automation

[简体中文](../zh-CN/script.md) · [All guides](../README.md) · [Getting started](README.md)

Run the examples separately with `javdb` on PATH. Bash uses `jq` for JSON. Python 3 uses only the standard library; save a block as `example.py` and run `uv run example.py`. Replace the sample numbers before querying.

## Choose an output format

| Invocation | stdout | Use |
| --- | --- | --- |
| `javdb search ABC-123` in a terminal | Human-readable rows | Inspect matches |
| `javdb search ABC-123 > matches.txt` | Text references | Simple input, varies by command |
| `javdb search ABC-123 --json` | One object with `movies` | Process a whole page |
| `javdb search ABC-123 --ndjson` | One `javdb.pipeline/v1` record per line | Preserve IDs across stages |
| `javdb assets list ABC-123` in a pipe | `TYPE<TAB>URL` | Feed `assets download` |

Use one JSON mode at a time. A movie record has `kind=movie`, `ref` (number) and `id` (internal ID). Payloads vary by command. Keep diagnostics and prompts on stderr. Exit 0 means success; exit 1 may still leave valid records. Inspect `kind=error` and the exit status of each stage.

## Extract movie IDs

```bash
set -eo pipefail
javdb search ABC-123 --json | jq -r '.movies[] | .id'
```

```python
import json
import subprocess

result = subprocess.run(
    ["javdb", "search", "ABC-123", "--json"],
    stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, check=True,
)
for movie in json.loads(result.stdout)["movies"]:
    print(movie["id"])
```

## Batch details and partial failures

Pass targets as arguments or through stdin, never both. The first pipeline preserves IDs. The second example reads numbers, one per line, and separates failed records from successes.

```bash
set -eo pipefail
javdb search ABC-123 --ndjson | javdb detail --ndjson
```

```bash
set -o pipefail
printf '%s\n' ABC-123 DEF-456 | javdb detail --ndjson |
  jq -c 'if .kind == "error" then (stderr | empty) else . end'
```

```python
import json
import subprocess
import sys

with subprocess.Popen(
    ["javdb", "detail", "--ndjson"],
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8",
) as proc:
    proc.stdin.write("ABC-123\nDEF-456\n")
    proc.stdin.close()
    for line in proc.stdout:
        record = json.loads(line)
        target = sys.stderr if record["kind"] == "error" else sys.stdout
        print(line, end="", file=target)
sys.exit(proc.returncode)
```

## Save selected images

These commands write files under `./images`. Existing files are preserved. For one selected asset you can use `-o PATH` instead.

```bash
set -eo pipefail
javdb assets list ABC-123 --type image 1-2 | javdb assets download -d ./images
```

```python
import subprocess

assets = subprocess.run(
    ["javdb", "assets", "list", "ABC-123", "--type", "image", "1-2"],
    stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, check=True,
)
if assets.stdout:
    subprocess.run(
        ["javdb", "assets", "download", "-d", "./images"],
        input=assets.stdout, check=True,
    )
```

## Unattended jobs

Public queries can run anonymously. For private lists, prepare the account interactively and check `javdb auth check --json` before running a job. See [sign-in](README.md). Keep credentials and private URLs out of logs. Do not retry a write with an uncertain outcome.

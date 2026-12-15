# 脚本与自动化

[English](../en/script.md) · [文档索引](../README.md) · [快速上手](README.md)

请将 `javdb` 加入 PATH，各示例可单独运行。Bash 使用 `jq` 处理 JSON。Python 3 仅使用标准库，将代码块保存为 `example.py` 后运行 `uv run example.py`。查询前请替换示例番号。

## 选择输出格式

| 调用方式 | stdout | 用途 |
| --- | --- | --- |
| 在终端运行 `javdb search ABC-123` | 供人阅读的行 | 浏览结果 |
| `javdb search ABC-123 > matches.txt` | 文本引用 | 简单输入，具体格式取决于命令 |
| `javdb search ABC-123 --json` | 含 `movies` 的单个对象 | 整页处理 |
| `javdb search ABC-123 --ndjson` | 每行一条 `javdb.pipeline/v1` 记录 | 跨命令传递 ID |
| 管道中的 `javdb assets list ABC-123` | `TYPE<TAB>URL` | 交给 `assets download` |

两种 JSON 模式互斥。影片记录使用 `kind=movie`，`ref` 是番号，`id` 是内部 ID。载荷随命令变化。诊断和提示保留在 stderr。退出码 0 表示成功，退出码 1 时仍可能有有效结果。请同时检查 `kind=error` 和每个阶段的退出状态。

## 提取影片 ID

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

## 批量查询与部分失败

位置参数和标准输入任选其一。第一条管道保留 ID；第二个例子每行传入一个番号，分别处理成功与失败记录。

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

## 保存选中的图片

以下命令会写入 `./images`，已有文件会保留。只选中一项时可改用 `-o PATH`。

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

## 非交互式任务

运行搜索、详情、磁力链接或个人清单脚本前，先交互式[登录](README.md)，任务开始时用 `javdb auth check --json` 校验账号。凭据和私有 URL 应避开日志。写操作结果不明确时，先核实状态再决定是否重试。

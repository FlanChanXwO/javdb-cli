# 开发与本地验证

使用 [go.mod](../../go.mod) 指定的工具链。先运行受影响包的测试；按改动范围补充下表中的检查。默认使用离线夹具，安装缺失依赖前先取得授权。

## 环境与快速验证

| 何时运行 | 命令 | 验证目标 |
| --- | --- | --- |
| 修改单个包 | `go test ./internal/record -count=1` | 将示例路径替换为实际包；按需用 `-run` 定位用例 |
| 修改共享契约或公共 SDK | `go test ./...`、`go vet ./...` | 全仓行为与静态检查 |
| 修改并发协调、认证或文件生命周期 | `go test -race ./...` | 在支持竞态检测的平台检查共享状态 |
| 修改 CLI 入口或构建参数 | `sh scripts/build.sh`、`./build/javdb --version` | 核对版本、提交与构建时间；Windows 产物为 `build/javdb.exe` |
| 修改发行工具或版本日志 | `go test ./scripts/...`、`sh scripts/test-releasenotes.sh` | 脚本逻辑与版本索引 |
| 修改平台或归档 | `sh scripts/test-build-platform.sh`、`sh scripts/test-package-release.sh` | 目标平台、归档内容和异常输入 |
| 修改 Formula 或工作流 | `sh scripts/test-homebrew-formula.sh`、`sh scripts/test-workflows.sh` | Homebrew 模板与 [CI 规则](ci.md) |
| 已安装 pre-commit | `pre-commit run --all-files` | 交付前核对仓库钩子 |

若本机 `gopls check ./...` 把 `./...` 当作文件路径，改用 `rg --files -g '*.go' -0 | xargs -0 gopls check`。Go 标准库安全修复需用修复后的工具链重新构建并替换已安装的 CLI。

## 本机状态与在线验证

| 路径 | 内容 |
| --- | --- |
| `~/.javdb-cli/auth.json` | 账号、密码和 JWT；支持 POSIX 权限的平台为 `0600`。 |
| `~/.javdb-cli/config.toml` | 线路、代理、自动补登、语言、日志、重试及 `[models.use]` 用途绑定。 |
| `~/.javdb-cli/models/<模型 ID>/<修订>/` | 权重、字符表与安装记录。 |
| `~/.javdb-cli/runtimes/<运行库>/<版本>/<系统>-<架构>/` | 独立共享的原生运行库。 |
| `~/.javdb-cli/cache/model-downloads/` | 本次安装的临时下载和解包目录。 |
| `~/.javdb-cli/login-challenges/` | 人工与 OCR 共用的私有挑战状态和图片。 |
| `~/.javdb-cli/route.json` | auto 选线缓存，只保存已验证的 host URL（`0600`）。 |
| `~/.javdb-cli/device_uuid` | 稳定的公开 device UUID。 |
| `~/.javdb-cli/device.json` | 自动登记得到的设备 `device_id` 与 `device_secret`（`0600`），签名使用。 |
| `~/.javdb-cli/tags-*.json` | 公开标签目录缓存，不含密钥。 |
| `~/.javdb-cli/reverse-search-cache/` | 按来源和原图摘要区分的反搜响应缓存。 |

保存配置时，写入方对固定路径 `config.toml.lock` 加进程间排他锁，在锁内重读配置、合并显式修改并原子替换文件。进程退出时系统释放锁。

真实 API 抽查可能使用本机账号、更新 token、写入标签缓存或改变远端状态。先确认目标、凭据来源和授权范围；日志、夹具和 PR 只使用脱敏或合成数据。

## 模型资源与原生验证

| 核对项 | 来源与检查方式 |
| --- | --- |
| 权重与字符表 | [固定上游修订](https://github.com/sml2h3/ddddocr/tree/c40f56f95412e10bcb9bd0bd24411e92f896d238) 的 `common_old.onnx` 与 `charsets.py` 中的 `CHARSET_OLD` 配对；字符表按原序转为 UTF-8 JSON 数组 |
| 运行库 | Microsoft ONNX Runtime `v1.23.2` 六个平台的 CPU 归档。归档摘要来自官方 Release；动态库摘要取自校验通过的对应归档 |
| 安装与升级 | [嵌入清单](../../internal/models/catalog.json) 固定字节数和摘要，安装时核对实际文件。旧收据可缺新增元数据；更新资源时新增修订，随 CLI 发行 |
| 下载边界 | 十分钟期限覆盖响应体读取；成功响应受清单字节数约束，错误正文超过 1 MiB 时报告内容不完整 |
| 原生环境 | `CGO_ENABLED=0` 构建的 Linux 二进制启动仍依赖 glibc 加载器，使用项目的 Debian 镜像验证；纯 musl 环境缺少该加载器 |
| 实验数据 | 500 张样本与 Python `lower5` 对照结果留在实验目录；普通测试和生产运行均独立于实验环境 |

## 本地构建演练

下列示例只在本地生成产物。发行目标、归档校验、签名和发布步骤见[发行指南](release.md)。

### 单平台归档

```bash
mkdir -p dist
sh scripts/build-platform.sh \
  --version 0.2.0 \
  --target darwin/arm64 \
  --output-dir dist
```

### Docker 镜像

在支持 `linux/amd64` 的环境运行。除 Dockerfile 外，镜像构建输入由 [.dockerignore](../../.dockerignore) 限定为 `dist/javdb` 与 `LICENSE`，本机配置和密钥留在上下文之外。

```bash
mkdir -p dist
sh scripts/build-release.sh \
  --version 0.2.0 \
  --target linux/amd64 \
  --output dist/javdb
docker build --build-arg REVISION="$(git rev-parse HEAD)" --build-arg VERSION=v0.2.0 -t javdb-cli .
```

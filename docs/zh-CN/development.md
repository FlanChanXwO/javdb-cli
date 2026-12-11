# 开发指南

[文档导航](index.md) · [English](../en/development.md)

从 checkout 构建本地 CLI 时，使用 `go.mod` 声明的 Go 版本（当前为 `1.27.3`），
在仓库根目录运行：

```sh
sh scripts/build.sh
./build/javdb --version
```

产物为 `build/javdb`，Windows 为 `build/javdb.exe`。版本输出包含源码提交和构建时间。
构建脚本使用 `CGO_ENABLED=0`。

Linux 二进制启动需要 glibc，项目容器使用 Debian。

## 验证改动

先运行修改包的测试，再执行相关回归检查。以下命令提供全仓验证：

```sh
go test ./...
go test -race ./...
go vet ./...
```

普通验证使用合成数据和本地测试服务。真实 API 验证使用明确授权的账号与目标。
`auth.json` 含密码和 JWT，其内容应留在私有存储中，日志、夹具和 PR 使用合成数据。

若已安装 `pre-commit`，运行仓库现有钩子：

```sh
pre-commit run --all-files
```

新增提交测试覆盖主路径集成流程和公开 SDK Example。本地单元与回归检查放在忽略的
`*_local_test.go`，临时工具放在 `tmp/test/`。完整规则见[测试提交规则](../agent/standards/tests.md)。

## 定位实现

| 位置 | 职责 |
| --- | --- |
| `cmd/javdb/` | 二进制入口 |
| `internal/cli/` | 命令、输入与展示 |
| `sdk/` | CLI 与外部应用共用的公开 Go SDK |
| `internal/session/` | 配置、client 装配与认证生命周期 |
| `internal/i18n/` | CLI 英文与简体中文文案 |

修改包边界前，阅读[架构说明](../maintainers/architecture.md)中的详细归属。

## 准备贡献

分支命名、依赖批准、提交消息、PR 元数据和适用检查见[贡献指南](../../CONTRIBUTING.zh-CN.md)。
修改行为时，同步英文和简体中文公开指南。

目标构建、归档内容、容器、CI 与发行操作见[维护与发行指南](../maintainers/development.md)。
Agent 协作和编码规则独立放在 [`docs/agent/`](../agent/README.md)。

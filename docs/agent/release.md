# 发行与恢复

先确认目标版本、上一标签、源码提交和授权范围。合并发行准备 PR、创建标签、发布、修改仓库描述和回写历史 Release 都是独立的远端写操作。仅做本地演练时使用[开发指南](development.md#本地构建演练)。

## 版本日志与来源审计

常规 PR 只写变更与验证结果。`changelog/unreleased/` 是可选草稿区；发行说明以[版本化双语日志](../../changelog/README.zh-CN.md)为准。

| `go run ./scripts/releasenotes` 子命令 | 输入与结果 | 权限 |
| --- | --- | --- |
| `audit` | 用 `--repo`、`--from`、`--to` 核对上个标签之后至目标提交的 PR 来源。首版省略起点 | 读取仓库与 GitHub PR |
| `validate` | 检查双语正文和内部来源注释；`--audit` 绑定审计报告 | 本地读取 |
| `render` | 渲染发布正文，移除内部来源注释 | 本地读取 |
| `sync-history` | 比对历史 Release 与渲染结果，默认预演；`--apply` 才回写正文 | 预演只读，写入需单独授权 |

1. 用 `sh scripts/previous-release-tag.sh vX.Y.Z` 确认上一标签。审计实际提交区间，核对首次外部贡献者及首次合并 PR。若 squash 提交缺少直接关联，仅接受标题末尾的 `(#N)` 且对应 PR 的 `merge_commit_sha` 精确匹配。
2. 在发行准备 PR 中编辑 `changelog/vX.Y.Z/en.md` 和 `zh-CN.md`，更新两个索引，清理已发布草稿。两种语言的内部来源集合须一致。同步核对[渠道版本](#渠道与恢复)。
3. 执行 `sh scripts/test-releasenotes.sh` 和带审计报告的 `validate`。合并后以最终 `main` 提交重新执行 `audit`，再用同一份报告执行 `validate --audit`。来源缺失或 API 读取失败时，先解决再打标签。
4. 历史回写先预演明确版本，获准后执行 `sync-history --apply` 并回读双语正文。保留原标签和已发布资产。本地只读操作使用只读 `GH_TOKEN`，Actions 审计使用受限的 `github.token`。

[工具入口](../../scripts/releasenotes/main.go) 分派命令，业务实现位于 [scripts/internal/releasenotes](../../scripts/internal/releasenotes)。

## 发行流程

[Release](../../.github/workflows/release.yml) 接受稳定标签推送或指定已有 `release_tag` 的手动运行。[releaseversion](../../internal/releaseversion) 校验 `vX.Y.Z`；[tools/release](../../tools/release) 核对不可变标签、默认分支提交历史、已发布状态和产物来源。

| 阶段 | 输入与操作 | 进入下一步的条件 |
| --- | --- | --- |
| `validate` | 校验标签指向的提交，从该提交的 [ci/platforms.json](../../ci/platforms.json) 读取发行和容器矩阵 | 标签提交可追溯至默认分支，平台由清单能力决定 |
| `build`、`build_production`、`release_notes_audit` | 并行运行原生验证、生产构建和双语来源审计 | 测试、适用平台的 race、vet、打包与日志审计通过；验证缓存以 `go.sum` 为依据，生产构建使用独立 runner、干净检出并关闭缓存 |
| `build_container` | 从同次运行的 `verified-release-linux-*` 归档提取对应平台的 `javdb` | 在 amd64 与 arm64 原生 runner 上验证容器，保存 `verified-container-*` |
| `prepare_release` | 汇总已验证归档、镜像和日志，复核标签提交及默认分支历史 | 生成校验文件和不可变的 `release/release-handoff.json` |
| `approve_release` | 在 `release-approval` 环境进行一次人工审批 | 审批针对已准备的产物 |
| `publish` | 在 `release` 环境签名，核对归档集合和准备阶段的校验文件 | 公开并验证 GitHub Release，触发各渠道发布 |

## 产物与更新器

| 产物 | 构建与校验约定 |
| --- | --- |
| 平台归档 | [build-platform.sh](../../scripts/build-platform.sh) 按精确目标构建、命名并输出路径。使用 `CGO_ENABLED=0`、`-trimpath`、`-buildvcs=false`；归档只含目标二进制、`LICENSE` 和 `README.md` |
| 归档边界 | [package-release.sh](../../scripts/package-release.sh) 拒绝非法目标、错误二进制名、符号链接输出和已存在的资产名。Windows Git Bash 使用预装的 `7z` 创建 ZIP |
| 容器 | [Dockerfile](../../Dockerfile) 固定 Debian Bookworm Slim 镜像摘要。验证 `javdb` 用户（UID 1000）、`/home/javdb/.javdb-cli`（0700）、可写的 `/work`、入口 `/usr/local/bin/javdb`、版本、许可证和 OCI 标签 |
| 签名清单 | [发行包安装器](../../internal/update/archive/installer.go) 依次验证官方 URL、`release-manifest.json` 对应的 `release-manifest.sig`、仓库与标签及平台绑定、归档和解包后二进制的完整性。通过后在同目录暂存并原子替换，全程不执行候选程序 |
| `checksums.txt` | 从清单派生，供 Homebrew、人工校验及 v0.6.0 更新器使用。v0.6.1 引入签名清单验证；当前版本用根命令 `--version` 报告版本 |

修改资产命名、平台、清单或校验文件时，同步核对更新器测试、[CI 范围](ci.md)、相关脚本及[英文](../usage/en/install.md)和[中文安装页](../usage/zh-CN/install.md)。发行耗时以真实 Release 运行结果为准。

## 发布签名密钥

[签名工具](../../scripts/sign-release) 使用 Ed25519。仓库仅保存[生产公钥环](../../internal/update/manifest/keyring.go)和测试专用夹具。生产私钥只保存在授权的密钥存储中，禁止写入仓库、日志、产物或发行说明。

### 首次登记

1. 在受控环境生成 32 字节随机 seed，用标准 Base64 编码并安全保存。`JAVDB_RELEASE_ED25519_PRIVATE_KEYS` 接收这些字符串组成的 JSON 数组。
2. 通过安全注入该环境变量，运行 `go run ./scripts/sign-release --show-keys` 核对公开的 `key_id` 与 `public_key_hex`。将后者解码为 32 字节公钥并登记到 `DefaultKeyring`。空公钥环会拒绝全部远程清单。
3. 由管理员将数组配置为 GitHub `release` 环境的同名 secret。审批位于 `release-approval`，只有发布阶段的签名步骤读取密钥。

### 正常轮换

1. 在旧密钥仍可信时，将新 seed 作为数组的第二项，保留旧项。
2. 发布同时内置新旧公钥的版本。过渡期用两把私钥双签，签名按 `key_id` 排序。
3. 确认最低支持升级版本已信任新公钥后，再停止旧密钥签名。

### 密钥泄露

1. 立即暂停发行，撤下受影响的 seed，排查其暴露范围。泄露密钥不再参与任何签名，包括过渡双签。参见 [OWASP 密钥事件处置](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)。
2. 移除受影响的公钥，登记可信替代公钥，核对发布产物和签名环境后，仅使用可信密钥签发修复版本。
3. 旧客户端仍可能信任泄露密钥。仅信任旧密钥的客户端需通过独立可信渠道核实并安装修复版；远端清单无法替换客户端内嵌的公钥环。

## 渠道与恢复

三个发布器由成功的 Release 独立触发。手动恢复时传入原始正整数 `release_run_id`，核对仓库、运行 ID、attempt、标签、提交及原运行 head。恢复任务自身的 head 可以不同。复用已验证的产物，避免从 `latest` 或标签猜测来源。

| 渠道 | 发布内容 | 失败时先核对 |
| --- | --- | --- |
| [GHCR 与 Docker Hub](../../.github/workflows/publish-dockerhub.yml) | 同一批 `linux/amd64` 和 `linux/arm64` 镜像及多架构 manifest | 匹配原运行的 `verified-container-*`，直接发布已验证镜像 |
| [Homebrew](../../.github/workflows/publish-homebrew.yml) | 用已发布校验文件渲染并验证 Formula，启用时更新 tap | 版本、归档名、校验文件、tap 写入开关 |
| [ClawHub](../../.github/workflows/publish-clawhub.yml) | 检出精确标签；`clawhub@0.23.1` 无凭据预演，最终发布步骤才读取 `CLAWHUB_TOKEN` | 核对发行区间内 `skills/javdb-cli/` 的变更、技能版本与发布结果。令牌仅配置为仓库或受保护环境的 secret |

若技能有变化，[SKILL.md](../../skills/javdb-cli/SKILL.md) 的 `version` 与目标发行版本一致；无变化则保留原版本并跳过发布。两份安装页的 ClawHub 命令均以该字段为准。

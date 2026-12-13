---
name: javdb-cli-release-notes
description: 准备 javdb-cli 双语版本记录、审计来源、执行已授权发行或恢复下游发布时读取。
---

# 准备发行与版本记录

读取根 AGENTS.md、[发行指南](../../../docs/agent/release.md)和实际发行工作流。确认目标版本、上一 tag、源码提交与已授权操作。

## 准备与审计

1. 用 `sh scripts/previous-release-tag.sh vX.Y.Z` 确定上个版本，通过 `go run ./scripts/releasenotes audit` 审计准确范围，参数以实际 help 为准，结果放临时目录。squash 来源核对真实 PR 的 merge_commit_sha。
2. 按 `changelog/README.md` 更新对应版本的 `en.md`、`zh-CN.md` 与导航。公开内容说明用户变化，内部来源放尾部 `<!-- internal: ... -->`；两种语言来源集合一致，render 隐去内部备注。
3. 依据上个 tag 之前的合并历史核对首次外部贡献者，附用户资料和首次合并 PR。清理已发布草稿。
4. 产品技能自上一发行变化时，将 `SKILL.md` 的 `version` 更新为已批准的 SemVer；未变化时保留原版本，确认发布器跳过该技能。[英文](../../../docs/usage/en/install.md)和[中文安装页](../../../docs/usage/zh-CN/install.md)的 ClawHub 版本均与技能的 `version` 一致。
5. 运行 `sh scripts/test-releasenotes.sh` 和工具 validate，提供版本、前一 tag、目录及对应 audit。tag 前对最终合并提交重跑 audit 和 `validate --audit`，来源缺口与 API 失败需先解决。

普通 PR 沿用变更与验证说明；`changelog/unreleased/` 是可选手工草稿目录。

## 发布与恢复

Release 支持 tag push 和已授权 release_tag dispatch，均验证源码来源。测试、归档、容器和不可变 handoff 先于 release-approval，签名与发布沿用批准的产物身份。

Homebrew、ClawHub 和容器发布分别检查结果；恢复使用原 Release run ID，容器发布覆盖 GHCR/Docker Hub，遵守稳定版和预发布提升规则。

历史正文通过既有 validate、audit、render、sync-history 操作。先对明确版本 dry-run，仅授权的 `--apply` 修改远端正文，完成后回读与本地双语渲染比对。tag、资产和历史改写各按明确授权执行。

交付版本、来源、run、验证及渠道状态；token、签名密钥和账号凭据留在私有环境。

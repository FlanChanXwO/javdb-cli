<!--
标题采用 type(scope): 中文摘要；破坏性变更加 !，在兼容段独立写 BREAKING CHANGE: 影响及迁移方式。
Use type(scope): followed by a Simplified Chinese summary. For breaking changes, add ! and a separate BREAKING CHANGE: paragraph describing the impact and migration in Compatibility and risks.
-->
<!-- Closes #123 -->

## 变更与原因 / Changes

<!--
说明解决的问题、实际变化与原因。
Describe the problem, the resulting behavior, and why the change is needed.
-->

## 验证 / Verification

<!--
写实际命令、平台和结果；列新增提交测试行数及本地未提交测试，说明规范审查覆盖的文件与关键契约。
Report the commands, platforms, and actual results; include added committed test lines, local uncommitted tests, and the files and key contracts covered by the standards review.
按需真实验证继续使用 commands 围栏；已运行证据使用普通代码围栏。
Use a commands fence for requested live verification; use ordinary code fences for evidence from completed checks.
-->

## 兼容性与风险 / Compatibility and risks

<!--
说明 CLI、SDK、配置、数据与运行方式的影响和必要恢复方法；无影响时写“无”。
Describe effects on the CLI, SDK, configuration, data, and execution, plus any required recovery steps. Write "None" if there is no impact.
-->

## 检查清单 / Checklist

- [ ] 改动在已确认范围内，不含凭据、真实用户数据或本地临时测试
  The change stays within the agreed scope and includes no credentials, real user data, or local temporary tests.
- [ ] 没有新增依赖，或已取得维护者明确批准并说明用途
  No new dependencies, or their purpose is documented and a maintainer explicitly approved them.
- [ ] 已按编码规范检查包文档、命名、注释与测试提交范围，或本次不涉及代码
  Package documentation, naming, comments, and committed test scope follow the coding standards, or this change contains no code.
- [ ] 相关契约、文档和生成源已同步，或本次不需要同步
  Related contracts, documentation, and generation sources are synchronized, or no synchronization is needed.

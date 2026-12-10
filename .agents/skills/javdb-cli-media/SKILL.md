---
name: javdb-cli-media
description: 修改 javdb-cli 图片、HLS、TS/MP4、资源探测与文件发布行为时读取。
---

# 维护媒体处理

读取根 AGENTS.md、`internal/cli/assets`、公共 SDK 资源方法和受影响媒体实现，沿真实路径确定所有者。

- `assets list` 先应用筛选，再执行可选探测；探测失败时可选宽高/时长保持缺失。下载成功必须满足完整验证。
- 管道格式为 `TYPE<TAB>URL`；download 的 `-d` 生成名称，`-o` 接受单个资源，stdout 只列成功最终路径。
- 图片完成必要 XOR 还原后解码验证。HLS 核对 playlist、key、IV、padding、segment、媒体模型和最终容器。
- 保留 MP4 的 H.264/AAC-LC、PID、ADTS-block、单双声道约束，TS 保留模式沿用自己的契约。Timed ID3 不是 MP4 音轨。
- 文件采用 no-replace 原子发布，已有目标保留，临时文件私有且失败清理，取消与损坏错误可区分。
- spool 降低载荷保留量，当前 PES 和样本元数据仍驻留内存；性能结论依据测量。

按[测试提交规则](../../../docs/agent/standards/tests.md)复用完整合成夹具，先复现真实失败，再修复并验证相关媒体、SDK 和 CLI 主路径。按实际契约选择合法/损坏输入、时间戳、轨道变化、取消、短写和清理用例。

传输、探测与并发变化使用相应 race、请求数量或内存证据。真实预览请求按授权保护签名 URL 与 key。完成[审查](../javdb-cli-review/SKILL.md)并同步受影响指南及产品技能，保持缩略图和预览的既有能力范围。

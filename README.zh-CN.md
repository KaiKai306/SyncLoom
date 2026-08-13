# SyncLoom

> 先规划，再安全同步。

[English](README.md)

SyncLoom 是一个处于实验阶段、面向内容且与后端无关的同步编排器，目标是安全同步文件、结构化内容和媒体资源。

它面向“两端都可能独立发生修改、不能直接覆盖”的场景。SyncLoom 不会静默选择胜出端，而是计划生成可检查的同步方案，经审批后幂等执行、验证结果，并在provider能力允许时提供可验证回滚。

## 项目状态

SyncLoom 当前处于 **pre-alpha源码候选阶段**。核心与CLI使用Go 1.26；v0公共契约和包结构仍属实验接口，后续可能发生破坏性变化。

目前没有可安装版本。项目会在开发过程中持续公开早期版本；除非明确说明，否则不应将这些版本用于生产环境。

### 实验性 JSON 依赖

v0.1 A-Preview 候选通过内部 facade 选用了实验性 `github.com/go-json-experiment/json`，精确固定为 `v0.0.0-20260623181947-01eb4420fa68`（commit `01eb4420fa68cc49437c0f7b50647364cb2bae38`）。上游明确警告：公开可用模块不应依赖这个实验性模块。精确固定版本、facade 隔离和测试都不会消除该警告。不保证上游稳定性或支持，也不保证 SyncLoom 能持续维护、在固定时间内响应或一定成功修复。SyncLoom 自己拥有持久身份语义和正式向量，并可冻结、禁用、替换、迁移或退役该内部实现。

对于每个未来 Preview 发布，release/security 证据最长连续有效 30 天，官方上游信号最长连续有效 56 天；重大事件可以更早使其失效。每个此类发布都必须带有静态 `valid_through`。到期后若没有更新且可归属的项目记录，该发布线应视为 **FROZEN / STATUS NOT CURRENT**，不得解释为 `ACTIVE-PREVIEW`。

当前候选尚未发布，因此没有绑定发布的 `valid_through`。当前状态仍是 **SELECTED-PENDING-GATES**：正式候选绑定的安全/SBOM/分发审查以及原生 Linux、真实 macOS 一致性尚未获接受。详见[实验依赖披露](docs/experimental-dependency.md)、[ADR 0002](docs/adr/0002-route-a1-changeset-identity.md)和[第三方通知](THIRD_PARTY_NOTICES.md)。

## 技术方向

- **核心与CLI：** 使用Go，计划为Windows、Linux和macOS提供独立可执行文件。
- **公共契约：** 使用版本化JSON Schema和语言无关的golden fixtures。
- **Adapter边界：** 使用版本化JSON Lines或stdin/stdout RPC，不依赖Go原生plugin ABI。
- **Git与云传输：** 组合成熟Git工具和受控rclone集成，不重新实现传输协议。
- **其他语言：** 未来SDK可以封装公共契约和进程接口，但不得重新实现同步决策逻辑。

当前源码候选使用Go 1.26、schema v0和adapter protocol v0。

## SyncLoom解决什么问题

SyncLoom计划为内容同步提供一套确定性的控制流程：

```text
扫描
  → 规范化
  → 与上一次共同基线比较
  → 生成计划
  → 审批
  → 执行
  → 验证
  → 提交新的共同基线
```

规划中的能力包括：

- 基于共同三方基线的双向变更判断；
- 面向文件系统、Git及后续云存储的通用adapter；
- Markdown和结构化数据的内容感知diff；
- 基于稳定内容hash的媒体manifest；
- 可序列化、可检查的changeset；
- 显式处理冲突，禁止静默last-write-wins；
- 幂等apply操作和可验证apply receipt；
- 删除预算、tombstone、目录边界和恢复保护；
- 适合自动化程序及AI工具调用的稳定CLI/API契约。

## 安全原则

SyncLoom将采用保守的默认行为：

- plan与apply相互分离；
- 冲突不会静默覆盖内容；
- 二进制冲突默认保留双方版本；
- 删除必须有明确依据并受可配置阈值限制；
- 同步状态只引用凭据，不保存凭据；
- 日志不得泄露secret或敏感内容；
- 如实报告provider限制，不承诺不存在的全局事务；
- 验证通过后才能接受新的同步基线。

## 初步路线图

### v0.1 — 核心与本地/Git工作流

- 版本化核心契约；
- 三方基线和changeset模型；
- filesystem adapter；
- Git adapter；
- plan/apply/verify CLI流程；
- 初步Markdown、结构化内容和媒体处理。

### v0.2 — 云端传输

- 基于rclone或等价能力的cloud adapter；
- provider能力协商；
- 更完整的删除、恢复和传输证据。

### v0.3 — Adapter生态

- 稳定adapter SDK；
- 版本化机器API；
- 第三方adapter和兼容政策；
- 更完整的审计与来源证明。

路线图用于说明方向。pre-alpha阶段可能根据验证结果调整契约。

## 非目标

SyncLoom不打算成为：

- CMS编辑界面；
- 实时协作编辑器或CRDT系统；
- 托管账号平台；
- Git、rclone、Syncthing或成熟传输引擎的替代品；
- 桌面网盘同步客户端。

项目会优先组合成熟的传输和Git工具，自身负责同步计划、安全策略和验证语义。

## 公开项目边界

本仓库的示例和fixture只使用中性的Markdown、JSON、YAML及媒体内容。项目不会把私人网站、私有CMS配置、生产目录、凭据或用户数据作为公开示例。

## 参与贡献

项目刚刚开始。贡献、issue、安全和兼容政策将在首批公共契约提出后补充。

在此之前，请将仓库视为持续演进的设计和实现空间。

## 许可证

SyncLoom采用 **Apache License 2.0**，详见 [LICENSE](LICENSE)。目前仍没有可安装版本。

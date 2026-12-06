# Proposal

## Why

v0.2.0 已经能安装、连接和展示世界地图，但安装后的第一屏仍缺少明确的“干净首次启动”契约，发布页也把 macOS `.app` 内部文件和 Linux 包元数据一起当成了下载资产。项目同时缺少可验证的 native UI 设计规范与并行开发边界，继续加页面会放大返工。

## What Changes

- 固化首次启动契约：安装包只包含程序与图标；不内置订阅、节点、流量、到期时间或演示设置；空状态必须能直接添加订阅。
- 发布流水线只上传用户可安装/可运行的文件（Windows exe、macOS dmg、Linux deb/rpm/tar.gz），并生成 `checksums.txt`；下载站提供各平台直达链接。
- 建立 MyGo native UI 的 `DESIGN.md`：颜色、字体、8pt 间距、圆角、组件状态、页面骨架、地图页、空状态、动效和反模式；只借鉴 OpenDesign 的 DESIGN.md 方法，不引入 Electron/HTML 运行时。
- 新增“测试”页：通过当前混合端口并发探测 Google、ChatGPT、Claude、Gemini 等常用服务，显示可访问性、HTTP 状态与延迟；不把测试结果写盘，不上传任何订阅信息。
- 启用 OpenSpec 的 spec-driven 流程，并把工作拆成最多 32 条互不重叠的文件 lane；所有 lane 共用同一套验收门禁（`go test ./...`、`go tool mygo vet .`、`openspec validate --all`）。
- **BREAKING**：发布资产列表收紧。旧版本中误传的 macOS `.app` 内部文件不再出现在 Release。

## Capabilities

### New Capabilities

- `app-bootstrap`: 首次启动的数据边界、空状态和设置持久化行为。
- `release-distribution`: 版本、安装包、Release 资产、校验和与下载站的一致性。
- `native-design-system`: MyGo native UI 的 token、布局、组件、页面与动效契约。
- `service-probe`: 通过当前代理出口测试常用服务的可访问性、HTTP 状态与延迟。

### Modified Capabilities

<!-- v0.2.0 尚无已归档的 OpenSpec capability；本次先建立上述三项基线。 -->

## Impact

- 代码：`internal/ui/*`、`internal/app/*`、`internal/settings/*`、`internal/profile/*`（仅在不改变用户数据格式时做空状态与验证）；新增测试页与 `internal/app/probe.go`。
- 构建：`.github/workflows/build.yml` 的 release 上传过滤与校验和。
- 文档：`DESIGN.md`、`openspec/`、`AGENTS.md`、`README.md`、`docs/index.html`。
- 流程：新增 `OPENSPEC_CONCURRENCY=32`、32-lane 文件所有权与合并规则；不改变 mihomo 版本 `v1.19.34`。
- 兼容性：用户数据目录与 `settings.json` / `profiles.json` 格式保持不变；不清理用户已有订阅。

# Design

## Context

v0.2.0 的功能已经落地，但工程侧有三处结构性缺口：首次启动只有“代码里没写死数据”的隐式保证，没有可重复的空目录验收；Release job 把所有构建产物直接上传，导致 `.app` 内部文件混进下载列表；UI 规则散落在 `theme.go`、各页面和截图参考里，无法支撑 32 条并行 lane 同时改界面。详见 `proposal.md`。

当前约束：Go + MyGo native UI；不使用 Web 技术栈；mihomo 固定 `v1.19.34`；用户数据目录格式不能破坏；Cloudflare 只用 `cf` CLI。

## Goals / Non-Goals

**Goals:**

- 把“干净安装”变成可用临时数据目录重复验证的行为契约。
- 让 Release 资产可预测、可校验，并让下载页与标签版本同步。
- 用一份 native `DESIGN.md` 固定 token、布局、组件和空状态。
- 让最多 32 条 lane 在不互相覆盖文件的前提下并行，并共用同一套门禁。

**Non-Goals:**

- 不引入 React/Vue/Electron/OpenDesign 运行时，也不把 UI 改成 HTML。
- 不重写现有业务层，不改变订阅 YAML 与 `profiles.json` 格式。
- 不在本次补齐 Clash Verge 的“测试/解锁”页。
- 不承诺 macOS/Linux 已完成真机验收；仍标注为实验性构建。

## Decisions

### 1. 首次启动契约用临时数据目录验证，不做“隐藏演示数据”开关

`settings.Load` 在文件不存在时返回默认值，`profile.Open` 只创建空目录，`app.New` 只在已有订阅时自动选第一个。保持这条路径，新增一个可重复的验收脚本：把 `APPDATA` 指向临时目录启动已构建 exe，断言 `profiles/profiles.json` 不存在或为空、`settings.json` 的 `activeProfile` 为空，并截取空首页/空订阅页。

备选方案是加 `--demo` 参数或内置示例订阅；否决，因为安装包会重新携带演示内容，和 Clash Verge 的干净安装相反。

### 2. 安装包只装程序，演示数据只存在于 gitignored 的截图环境

本机 `%APPDATA%\VPN233` 里的 `test01` 是截图造出来的，不属于仓库或安装包。实施时先整目录备份到 `build/`，再用空目录做首次启动验收；验收后把本机数据恢复为“空订阅 + 默认设置”，保留 `core/` 内核缓存以免重复下载。源码树和安装脚本不引用 `reference/`、`build/`。

### 3. Release 按“平台目录 + 允许后缀”筛选，而不是上传 `build/*`

构建 job 仍上传完整 artifact 供排查；release job 改成 `dist/<artifact>/...` 分目录下载，只匹配：

- `windows-amd64/*.exe`
- `darwin-universal/*.dmg`
- `linux-amd64/*.deb`、`*.rpm`、`*.tar.gz`

匹配为空时 job 失败；匹配后生成 `checksums.txt` 再统一上传。备选方案是让 MyGo 只产出安装包，否决，因为调试仍需要完整 `.app`/包目录。

### 4. DESIGN.md 是 native UI 的唯一设计源，OpenDesign 只借格式

`DESIGN.md` 采用 OpenDesign 的九段式结构（品牌、颜色、字体、间距、布局、组件、动效、语气、反模式），但所有值映射到 `internal/ui/theme.go` 与 MyGo 控件，不描述 HTML/CSS 实现。OpenDesign 的 Electron 工作台和 HTML 产物与本项目运行时冲突，不安装、不接入；只保留其“先写设计契约再写页面”的流程。

### 5. 32 并发用“文件所有权 lane”而不是 32 个 agent 随便改同一棵树

每条 lane 有唯一 ID、目标、允许修改的文件/目录、验收命令和合并顺序。共享文件（`ui.go`、`theme.go`、`go.mod`、`mygo.json`、workflow）只由集成 lane 修改；页面 lane 只能改自己的 `internal/ui/<page>.go` 与对应 spec。需要隔离时用 `git worktree`，每条 lane 一个分支；集成 lane 按顺序 cherry-pick/merge，每合一条跑一次 `go test ./...` 与 `go tool mygo vet .`。

`OPENSPEC_CONCURRENCY=32` 只控制批量校验并行度，不等于 32 个写盘 agent；写盘并发由 lane 所有权控制。

### 6. OpenSpec 的 delta 与主 spec 分离，归档时再合并

本次 `v03-parallel-delivery` 只写 `openspec/changes/.../specs/*/spec.md` 的 ADDED Requirements；验证通过并完成实现后执行 `openspec archive`，由 CLI 合并到 `openspec/specs/`。这样主 spec 不会被未完成实现污染。

### 7. 服务测试走本地混合端口，不引入第三方测速 API

测试页用 `http.Client` + `Proxy: http://127.0.0.1:<mixedPort>` 直接请求固定 HTTPS URL，测的是“当前出口 + 当前规则”的真实结果。403/429 只要有 HTTP 响应就算可访问，避免把 Cloudflare 质询误判成断网；5xx、超时、DNS/TLS 错误才算失败。备选方案是接第三方解锁检测 API，否决：会泄露订阅出口信息，也增加外部依赖。

## Risks / Trade-offs

- [32 lane 同时改 UI 导致合并冲突] → 文件所有权表 + 共享文件只读；冲突超过 3 个文件时拆 lane 或改为串行。
- [空目录验收依赖 Windows `APPDATA`] → 脚本只在 Windows 跑；macOS/Linux 用对应的 `HOME`/XDG 目录另写 smoke，不假装已真机验证。
- [Release 过滤误删合法产物] → 先 dry-run 列出匹配文件；零匹配直接失败；保留完整 CI artifact 作为回溯。
- [设计规范写成“理想值”但代码未达标] → `DESIGN.md` 明确现状/目标；新增页面必须按规范，旧页面逐步收敛，不一次性重写。
- [OpenSpec 校验并发过高导致内存/进程压力] → 默认 32 仅用于 CI/批量校验；本机可用 `--concurrency 8` 覆盖。

## Migration Plan

1. 备份本机 `%APPDATA%\VPN233` 到 `build/appdata-backup-*`。
2. 合并文档、OpenSpec、DESIGN.md 与 CI 过滤；不改用户数据格式。
3. 用空 `APPDATA` 启动 v0.2.0 构建，验收空状态；恢复备份后清掉 `test01` 与伪造 usage。
4. 发布 v0.3.0 时按新过滤规则生成资产；下载页同步版本与平台链接。
5. 回滚：Release 资产可重新上传旧文件；代码回滚到 `v0.2.0` 标签；用户数据无迁移，无需回滚脚本。

## Open Questions

- Clash Verge 的“测试/解锁”页是否进入 v0.4，而不是本次 v0.3。
- macOS/Linux 何时做真机验收并去掉“实验性”标签。

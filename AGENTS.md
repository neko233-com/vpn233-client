# AGENTS.md

VPN233 是一个 Go + MyGo（native UI）的 mihomo 桌面客户端。动手前先读：

- `.agents/skills/mygo-maintenance/SKILL.md` —— 元素生命周期、Handle、Tester、vet。
- `.agents/skills/mygo-native-modules/SKILL.md` —— 只有要写原生模块时才需要。

## 命令

```powershell
go tool mygo dev        # 热重载
go test ./...           # 必须全绿
go tool mygo vet .      # 必须无输出
task check              # 提交前门禁（test + vet）
go tool mygo build      # 本机出包
```

## 架构红线

- `ui.Element` 只活一个构建帧。禁止存进 struct、包变量、闭包长期引用或 goroutine。
  - 需要跨帧身份：`ui.Handle`。
  - 需要跨帧回调：`ui.Services`。
  - 需要保存的只允许是普通状态（string/int/bool/slice/map/struct）。
- 其它 goroutine 改状态必须 `a.Post(func(){...})` 或 `win.Update(func(){...})`，不要直接碰 UI。
- `internal/app` 不能 import `internal/ui`；业务与视图保持单向依赖。
- 列表项加 key；页面切换时给父容器换 key，避免子键串页。
- 视图里不要做阻塞 IO；下载、请求、重启内核都开 goroutine，结果回主线程。
- 颜色只用 `internal/ui/theme.go` 的 token，不硬编码。

## 内核

- 版本固定 `internal/core/manager.go` 的 `PinnedCoreVersion`，当前 `v1.19.34`。
- 下载 asset 命名：Windows 为 `mihomo-windows-<arch>[-compatible]-<ver>.zip`；macOS/Linux 为 `.gz`；amd64 用 `-compatible` 变体。
- 改版本前先用 `gh api repos/MetaCubeX/mihomo/releases/latest` 核对 asset 名。
- 运行配置由 `internal/core/config.go` 覆写：端口、allow-lan、ipv6、mode、log-level、external-controller、secret、bind-address、profile.store-selected，缺 DNS 时补 fake-ip。
- 不要修改用户订阅原文；运行时配置写到 `profiles/runtime.yaml`。

## 数据目录

- Windows: `%APPDATA%\VPN233`
- macOS: `~/Library/Application Support/VPN233`
- Linux: `~/.local/share/VPN233`

其中 `settings.json`、`profiles/profiles.json`、`profiles/<id>.yaml`、`profiles/runtime.yaml`、`core/`、`logs/`。不要把这些提交进仓库。

## 提交与发布

- 提交前：`gofmt -w .`、`go test ./...`、`go tool mygo vet .`。
- 版本在 `mygo.json`；tag 用 `vX.Y.Z`。
- 发布：`go tool mygo build -version vX.Y.Z`，产物在 `build/windows-amd64/`；然后 `gh release create` / `gh release upload`。
- 官网在 `docs/`（GitHub Pages + Cloudflare Pages）。改 UI 文案或功能时同步更新 `docs/index.html` 与 README。

## 不要做

- 不要提交 `build/`、`*.syso`、日志、订阅、`settings.json`。
- 不要把 secret、token、私有订阅 URL 写进代码或文档。
- 不要用 wrangler；Cloudflare 相关操作使用 `cf` CLI。
- 不要在没有真机验证的情况下声称 macOS / Linux 已完全可用；目前只做了交叉编译检查。

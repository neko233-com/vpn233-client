# AGENTS.md

VPN233 是一个 Go + MyGo（native UI）的 mihomo 桌面客户端。动手前先读：

- `.agents/skills/mygo-maintenance/SKILL.md` —— 元素生命周期、Handle、Tester、vet。
- `.agents/skills/mygo-native-modules/SKILL.md` —— 只有要写原生模块时才需要。
- `DESIGN.md` —— 黑白 token、间距、组件、10 个页面骨架；新增页面先读。

## 命令

```powershell
go tool mygo dev        # 热重载
go test ./...           # 必须全绿
go tool mygo vet .      # 必须无输出
task check              # 提交前门禁（test + vet + OpenSpec）
openspec validate --all --strict --concurrency 32
go tool mygo build      # 本机出包
.\scripts\build-msi.ps1 # 本机系统级 MSI（需管理员安装验收）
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
- 颜色只用 `internal/ui/theme.go` 的 token，不硬编码；地图色在 `mapColors()`。

## OpenSpec 与 32 并发

- 行为变更先写 `openspec/changes/<change>/`：proposal → specs → design → tasks；完成后 `openspec archive`。
- 校验：`openspec validate --all --strict --concurrency 32`；批量并发上限 32。
- 并行 lane 见 `.agents/parallel/lanes.md` 与 `lanes.json`；一条 lane 只写自己的文件，`L00` 只做合并与最终门禁。
- 新建 lane：`.\scripts\new-lane.ps1 -Lane L03 -Slug map-view`；检查：`.\scripts\parallel-check.ps1 -Lane L03`。
- 共享文件（`ui.go`、`theme.go`、`widgets.go`、`main.go`、`mygo.json`、workflow）只由 owner lane 修改。
- 服务测试页在 `internal/ui/testing.go` + `internal/app/probe.go`；只允许固定 HTTPS URL，结果不落盘。
- 进程页在 `internal/ui/processes.go`，PID/启动时间来自 `internal/core/manager.go`，Windows 内存来自 `internal/proc`；结束内核与退出应用必须二次确认。
- 响应式断点按内容区宽度：`internal/ui/layout.go` 的 `contentWidth`；最小窗口 1000×660。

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

其中 `settings.json`、`runtime-ports.json`、`profiles/profiles.json`、`profiles/<id>.yaml`、`profiles/runtime.yaml`、`core/`、`logs/`。不要把这些提交进仓库。安装包不含任何订阅或演示设置；首次启动只创建默认 `settings.json` 与空 `profiles/`。
- 项目中不得出现任何订阅信息：仓库、代码、文档、测试、截图与安装包都不允许写入真实或示例订阅链接、token、节点名、账号、流量数字或到期日期。需要演示时只用泛化占位文字（如“订阅地址”），不要写 `token=` 或看起来像真实订阅的 URL；测试数据只在运行时内存中构造，不落盘、不提交。

## 提交与发布

- 提交前：`gofmt -w .`、`go test ./...`、`go tool mygo vet .`。
- 版本在 `mygo.json`；tag 用 `vX.Y.Z`。
- 发布：push tag `vX.Y.Z` 会触发 `.github/workflows/build.yml`：三平台交叉构建、生成签名更新清单、自动创建 release 并上传产物。不要在 CI 之外重复 `gh release create`。
- Windows x86（含 x64）本机是发布闸门：每次发布前必须先在本地产出 MSI 安装包并升级安装到当前版本，逐项验证 VPN 开关、节点切换、连通测试、托盘与国际化的实际行为，确认无问题后才 push tag 让 CI 发布。CI 只证明能构建，不能替代本机安装验收；本机没验收通过一律不发布。MSI 用 `scripts/build-msi.ps1 -Version vX.Y.Z -SourceDir build/windows-amd64 -OutDir build/msi` 生成；系统级安装到 `C:\VPN\VPN233`，需要管理员权限。Windows 不再发布便携包或 NSIS 安装器。
- 官网在 `docs/`（源文件随 GitHub 仓库托管，Cloudflare Worker `vpn233` 发布），发布用 `cf deploy docs`，域名 `vpn.neko233.com`。改 UI 文案或功能时同步更新 `docs/index.html` 与 README。

## 网络与 git 代理

- **不要设置 git 全局 `http.proxy` / `https.proxy`**：代理端口会随客户端变化，客户端卸载后旧端口会让 clone / push 全部失败。确实需要代理时只在单次命令里临时指定：`git -c http.proxy=http://127.0.0.1:<port> clone ...`，用完即弃。
- 本机当前代理客户端是 VPN233，混合端口 `127.0.0.1:7770`；旧 Clash Verge（7897）已卸载，不要再引用它的端口。
- 修改源码后若本机已安装旧版，需升级安装到同一版本再验收；CI 只证明能构建，不等于本机行为已验证。

## 不要做

- 不要提交 `build/`、`*.syso`、日志、订阅、`settings.json`。
- 不要把 secret、token、私有订阅 URL 写进代码或文档；项目中不允许存在任何订阅信息。
- 本地调试产生的订阅、配置、日志、截图、token 一律放在仓库外的数据目录；确需放进仓库目录时只能放 `.local_data/`，该目录已在 `.gitignore` 中忽略，禁止提交。
- 不要用 wrangler；Cloudflare 相关操作使用 `cf` CLI。
- 不要在没有真机验证的情况下声称 macOS / Linux 已完全可用；目前只做了交叉编译检查。
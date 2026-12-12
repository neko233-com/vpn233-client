# VPN233

一个用 Go 与 [MyGo](https://github.com/egoist/mygo) 写的 vpn233-engine 桌面客户端。原生界面，无 Electron，无账号。

<p>
  <a href="https://github.com/neko233-com/vpn233-client/releases"><img alt="release" src="https://img.shields.io/github/v/release/neko233-com/vpn233-client?style=flat-square&color=3f6b0a"></a>
  <a href="LICENSE"><img alt="license" src="https://img.shields.io/badge/license-GPL--3.0-3f6b0a?style=flat-square"></a>
  <img alt="go" src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square">
  <img alt="mihomo" src="https://img.shields.io/badge/mihomo-v1.19.34-c8f75a?style=flat-square">
</p>

官网与下载页：[vpn.neko233.com](https://vpn.neko233.com)

![VPN233 首页](docs/assets/home.png)

## 有什么

- **订阅**：远程订阅、本地 YAML、自动更新、手动更新、流量与到期字段读取；每个远程订阅可单独开关自动更新，并选择 6 小时到 7 天的间隔。
- **代理**：策略组列表、当前节点、节点测速、节点搜索、切换即时生效；内核随应用常驻，策略组默认自动选中第一个可用节点，节点页没有“连接”这一步。
- **地图**：正射投影地球仪，按住左右拖动旋转，双击复位；按节点名称离线定位城市。地区圆点可直接点击选中（悬停高亮+城市名），右侧分布按默认/延迟/地区/节点数排序，点当前地区再切最快节点。
- **DNS**：原生 IPv6、Fake-IP/兼容模式、DoH/DoT 主备 DNS、默认 DNS 与自定义 Hosts；DNS 页可一键恢复推荐或切换国内/全球 DoH。
- **测试**：经当前出口并发测试 Google、ChatGPT、Claude、Gemini、YouTube、GitHub 等服务，读取轻量 `robots.txt` / `generate_204` 端点，显示 HTTP 状态、延迟与真实错误分类；4xx 显示「有响应」，5xx/超时/DNS/TLS/拒连分别标注。
- **进程**：显示 VPN233 与 vpn233-engine 的 PID、内存、运行时长；支持结束内核、重启内核、隐藏到托盘与退出应用。
- **连接**：实时连接表、每连接上下行速度、过滤、单条关闭与全部关闭；关闭后保留最近 300 条历史、关闭时间与最终流量，可切到「已关闭」查看或清空。
- **规则**：按类型 / 域名 / 策略搜索，直接看每条请求走哪条路。
- **日志**：订阅 vpn233-engine 的 `/logs` WebSocket，120ms 批量刷新、最多 800 行、单行省略；点击任意行看完整日志并复制。
- **一键开启 VPN**：全局接管，安装阶段注册 helper，运行时零 UAC，安装器一次管理员授权。开启前若 Clash Verge 在跑，先停它的服务、结束内核与窗口并置为按需启动，同一时刻只留一个隧道。
- **桌面**：托盘常驻、关闭到托盘、单实例、第二次点开图标唤起已有窗口、默认开机启动并显示前台主窗口（登录项随安装路径自愈，Windows 注册表 / macOS LaunchAgent / Linux XDG autostart）、内核随应用启动（可关）、`--hidden` 静默启动。
- **自动更新**：启动后后台检查 GitHub Release，设置页可手动检查、自动检查、自动下载安装；更新包用 Ed25519 签名，替换安装目录时保留订阅与设置。
- **安装方式**：Windows 只提供系统级 MSI。双击 `VPN233-<版本>-x64.msi`，确认一次 Windows UAC 后自动安装、注册虚拟网卡 helper 并启动，没有下一步；固定安装到 `C:\VPN\VPN233`。不再提供便携包或 NSIS 安装器。
- **内核**：安装包内置 vpn233-engine `v1.19.34`，首次启动释放到数据目录并常驻运行（只读节点/规则/日志，不接管流量）；开关就是「开启 VPN／关闭 VPN」，「关闭 VPN」只取消接管、不停内核；缺失时自动下载，也支持自定义路径；连续轮询失败会显示内核无响应/已退出，可直接重启恢复。
- **界面**：黑白灰骨架 + 一个蓝强调色的原生侧边栏与卡片，11 个页面；顶栏常驻 VPN 开关，首页首屏也有大号开关，不用滚动；正文放大一档，浅色 / 深色跟随系统，无 WebView。

## 下载

到 [Releases](https://github.com/neko233-com/vpn233-client/releases) 下载：

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `VPN233-0.9.25-x64.msi`（系统级 MSI，含内核，需要管理员） |
| macOS Universal | `vpn233-0.8.1.dmg`（实验性） |
| Linux amd64 | `vpn233_0.8.1_amd64.deb` / `vpn233-0.8.1-1.x86_64.rpm` / `vpn233-0.8.1-linux-amd64.tar.gz`（实验性） |

每个安装包的 SHA-256 在 Release 的 `checksums.txt`。

> v0.8.1 没有代码签名。Windows SmartScreen 可能提示“未知发布者”，选择“更多信息 → 仍要运行”。
> 安装后没有演示订阅或假流量；首次启动从空订阅开始，这点和 Clash Verge 一致。

## 快速开始

1. 打开 VPN233，进入「订阅」。
2. 「添加订阅」粘贴 Clash / Mihomo 订阅链接，或「导入文件」选择本地 YAML。
3. 点「使用」；内核随即常驻，节点、规则、日志直接可读，没有「连接」这一步。
4. 点右上角「开启 VPN」，全部流量走 VPN；授权在安装阶段完成注册，之后切换不再弹 UAC。开启时会退出正在运行的 Clash Verge（设置里可关）。
5. 关闭 VPN 只取消接管，内核继续跑；真正停内核只在「进程」页。

默认端口：混合端口 `7770`，控制器 `127.0.0.1:7771`（随机 secret，仅本机）；与 Clash Verge / Clash for Windows 的 7890/7897 错开，可同时运行。端口被别的程序占用时，应用自动改用下一个空闲端口并写回设置，不需要手动改。

安装包内置 vpn233-engine 与规则库（`Country.mmdb`、`geosite.dat`、`geoip.metadb`），首次启动直接释放到数据目录。规则库缺失时内核会尝试联网下载，在受限网络下会卡在启动阶段，所以内置是必需的。

## 无界面自检

窗口开着也能跑，适合脚本与排障：

```powershell
vpn233.exe --cli state                          # 内核是否在跑、版本、实际端口
vpn233.exe --cli http https://www.google.com/generate_204
vpn233.exe --cli http https://www.youtube.com/  # 走混合端口取一次，打印状态码与耗时
```

GUI 子系统无法直接回显时加 `--out out.txt`；退出码 0 表示正常。

## 从源码构建

要求 Go 1.27.3+；无需 Node、Bun、WebView2。

```powershell
git clone https://github.com/neko233-com/vpn233-client
cd vpn233-client
powershell -File scripts/fetch-core.ps1   # 把固定版本 mihomo 放进 resources
go tool mygo dev          # 热重载开发
go test ./...             # 视图与配置测试
go tool mygo vet .        # UI 生命周期检查
go tool mygo build -skip-installer  # 本机出包（Windows 再用 MSI 脚本）
.\scripts\build-msi.ps1 -Version v0.9.25   # 本机 MSI（Windows 安装验收）
```

也可以用 [go-task](https://taskfile.dev)：

```powershell
task check                # test + vet + OpenSpec
task build                # 本机打包
task package              # 三平台打包
task msi                  # 本机 MSI（build/windows-amd64 已存在时）
```

## 设计规范与 OpenSpec

- 界面契约在 [DESIGN.md](DESIGN.md)：黑白骨架 + 强调色 token、间距、组件状态、11 个页面骨架、空状态与反模式。新增页面先读它，再改 `internal/ui/theme.go` 和页面。
- OpenSpec 入口在 `openspec/`：`openspec list`、`openspec show 2026-12-06-v04-vercel-ui`、`openspec validate --all --strict --concurrency 32`。
- 32 并发开发规则在 `.agents/parallel/lanes.md`；一条 lane 只写自己的文件，`L00` 只做合并与最终门禁。
- 只借鉴 OpenDesign 的 `DESIGN.md` 方法，不引入 Electron/HTML 运行时；评估见 `docs/design/open-design-evaluation.md`。

## 结构

```
main.go                    窗口、托盘、单实例、关闭行为
internal/app/              全局状态与业务（不 import ui），probe.go 做服务连通性测试
internal/core/             mihomo 下载、启动、REST/WS API、配置改写
internal/profile/          订阅与本地配置存储
internal/proc/             Windows 进程工作集读取（其它平台返回 0）
internal/settings/         settings.json
internal/sysproxy/         三平台系统代理
internal/ui/               页面与控件（theme / widgets / dashboard / testing / ...）
docs/                      下载站源文件（Cloudflare Worker vpn233）
openspec/                  spec-driven 变更与能力规范
.agents/parallel/          32-lane 文件所有权与合并规则
```

几条硬规则：

- `ui.Element` 只活一个构建帧，绝不存进 struct / 包变量 / goroutine；跨帧用 `ui.Handle` 或把状态放 `app.App`。
- 其它 goroutine 改状态必须 `a.Post` / `win.Update` 回主线程。
- `internal/app` 不依赖 `internal/ui`，业务逻辑保持可单测。
- 内核版本固定在 `internal/core/manager.go` 的 `PinnedCoreVersion`，升级前先核对各平台 asset 命名。

更细的维护约定见 [AGENTS.md](AGENTS.md)，MyGo 规则见 `.agents/skills/mygo-maintenance/SKILL.md`。

## 发布

```powershell
task check
go tool mygo build -version v0.9.25 -skip-installer
.\scripts\build-msi.ps1 -Version v0.9.25   # Windows 本机安装验收
# 安装 MSI 并验证 VPN 开关、节点、测试、托盘后：
git tag v0.9.25
git push origin main --tags
```

推送 tag 后，GitHub Actions 会在 Windows / macOS / Linux 三端构建并上传到对应 Release；Windows 只上传系统级 MSI。

## 已知限制

- 只有中文界面，i18n 尚未接入。
- macOS / Linux 已做交叉编译检查，但还没有在真机上完整回归。
- 提权 helper 在安装阶段由管理员安装器注册；首次开启 VPN 不需 UAC。安装器本身会请求一次管理员授权。
- 系统代理关闭时不会恢复用户原先的手动代理设置，只清空 VPN233 写入的值。
- 地图位置按节点名称离线推断，名称不含城市或国家时会显示“未定位”，不会请求 GeoIP 服务；地球仪只展示正射投影可见半球，拖动可转到另一侧。

## 致谢

- [mihomo](https://github.com/Watfaq/clash-rs) —— 代理内核。
- [MyGo](https://github.com/egoist/mygo) —— Go 原生 GUI 框架。
- [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) —— 产品形态参考。
- [bowel](https://github.com/21stware/bowel) —— 官网视觉参考。

## License

[GPL-3.0](LICENSE)。请遵守当地法律法规，仅用于合法的网络访问。
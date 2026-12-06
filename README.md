# VPN233

一个用 Go 与 [MyGo](https://github.com/egoist/mygo) 写的 mihomo 桌面客户端。原生界面，单文件，无 Electron，无账号。

<p>
  <a href="https://github.com/neko233-com/vpn233-client/releases"><img alt="release" src="https://img.shields.io/github/v/release/neko233-com/vpn233-client?style=flat-square&color=3f6b0a"></a>
  <a href="LICENSE"><img alt="license" src="https://img.shields.io/badge/license-GPL--3.0-3f6b0a?style=flat-square"></a>
  <img alt="go" src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square">
  <img alt="mihomo" src="https://img.shields.io/badge/mihomo-v1.19.34-c8f75a?style=flat-square">
</p>

官网与下载页：[vpn.neko233.com](https://vpn.neko233.com)

![VPN233 首页](docs/assets/home.png)

## 有什么

- **订阅**：远程订阅、本地 YAML、自动更新、手动更新、流量与到期字段读取。
- **代理**：策略组列表、当前节点、节点测速、节点搜索、切换即时生效。
- **地图**：按节点名称离线定位城市，世界地图预览节点分布，点两次切换该地区最快节点。
- **连接**：实时连接表、每连接上下行速度、过滤、单条关闭与全部关闭。
- **规则**：按类型 / 域名 / 策略搜索，直接看每条请求走哪条路。
- **日志**：订阅 mihomo 的 `/logs` WebSocket，级别过滤、关键词筛选、自动滚到底。
- **接管**：系统代理（Windows 注册表 / macOS networksetup / Linux gsettings），TUN（需管理员）。
- **桌面**：托盘常驻、关闭到托盘、单实例、开机启动、启动即连接。
- **内核**：固定 mihomo `v1.19.34`，首次连接自动下载对应平台内核，也支持自定义路径。
- **界面**：Clash Verge 风格侧边栏与卡片，浅色 / 深色跟随系统，无 WebView。

## 下载

到 [Releases](https://github.com/neko233-com/vpn233-client/releases) 下载：

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `vpn233-setup-0.2.0-amd64.exe`（NSIS 安装包）/ `VPN233.exe`（免安装） |
| macOS | CI 构建产物（Apple Silicon / Intel） |
| Linux | CI 构建产物（amd64 / arm64、deb / rpm） |

> v0.2.0 没有代码签名。Windows SmartScreen 可能提示“未知发布者”，选择“更多信息 → 仍要运行”。

## 快速开始

1. 打开 VPN233，进入「订阅」。
2. 「添加订阅」粘贴 Clash / Mihomo 订阅链接，或「导入文件」选择本地 YAML。
3. 点「使用」，回到首页点电源按钮。
4. 首次连接会下载 mihomo 内核；下载完成后自动拉起，状态变成「代理中」。
5. 需要全局接管时，在设置里打开「系统代理」；TUN 需要以管理员身份运行。

默认端口：混合端口 `7890`，控制器 `127.0.0.1:9097`（随机 secret，仅本机）。

## 从源码构建

要求 Go 1.27.3+；无需 Node、Bun、WebView2。

```powershell
git clone https://github.com/neko233-com/vpn233-client
cd vpn233-client
go tool mygo dev          # 热重载开发
go test ./...             # 视图与配置测试
go tool mygo vet .        # UI 生命周期检查
go tool mygo build        # 本机出包，产物在 build/<os>-<arch>/
```

也可以用 [go-task](https://taskfile.dev)：

```powershell
task check                # test + vet
task build                # 本机打包
task package              # 三平台打包
```

## 结构

```
main.go                    窗口、托盘、单实例、关闭行为
internal/app/              全局状态与业务（不 import ui）
internal/core/             mihomo 下载、启动、REST/WS API、配置改写
internal/profile/          订阅与本地配置存储
internal/settings/         settings.json
internal/sysproxy/         三平台系统代理
internal/ui/               页面与控件（theme / widgets / dashboard / ...）
docs/                      GitHub Pages 下载站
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
go tool mygo build -version v0.2.0
git tag v0.2.0
git push origin main --tags
```

推送 tag 后，GitHub Actions 会在 Windows / macOS / Linux 三端构建并上传到对应 Release。也可以本地打包后手动 `gh release upload`。

## 已知限制

- 只有中文界面，i18n 尚未接入。
- macOS / Linux 已做交叉编译检查，但还没有在真机上完整回归。
- TUN 不会自动提权；普通权限下开关会保持关闭并提示。
- 系统代理关闭时不会恢复用户原先的手动代理设置，只清空 VPN233 写入的值。
- 地图位置按节点名称离线推断，名称不含城市或国家时会显示“未定位”，不会请求 GeoIP 服务。

## 致谢

- [mihomo](https://github.com/MetaCubeX/mihomo) —— 代理内核。
- [MyGo](https://github.com/egoist/mygo) —— Go 原生 GUI 框架。
- [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) —— 产品形态参考。
- [bowel](https://github.com/21stware/bowel) —— 官网视觉参考。

## License

[GPL-3.0](LICENSE)。请遵守当地法律法规，仅用于合法的网络访问。

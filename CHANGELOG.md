# Changelog

## 0.9.32 — 系统代理优先，不再全局接管直连网络

- Windows 默认改为系统代理（WinINET）而不是 TUN：直连网络完全保留，代理内核故障也不会让浏览器之外的进程（包括维护本项目的 agent）断网。TUN 仍可在设置里显式开启。
- 旧配置一次性迁移到系统代理；托盘开关同时反映两种模式，点击时默认启用系统代理。
- 启动时不先跑 tasklist/taskkill：端口空闲时直接跳过孤儿进程清理，减少启动与右键菜单延迟。
- 顶层 IPv6 与 TUN IPv6 在 DNS 不发 AAAA 时一并关闭，避免 IPv6 先超时。
- helper 不再同步启动 PowerShell 配置防火墙。

## 0.9.31 — 防火墙规则不再阻塞 TUN 启动

- helper 每次启动不再同步调用 PowerShell 检查/添加防火墙规则：本机 PowerShell 冷启动可达数分钟，helper 会卡在规则检查上，内核始终起不来。规则改由安装时异步添加，helper 不再等待。
- 修复 0.9.30 引入的启动回归。

## 0.9.30 — TUN 防火墙放行与端口就绪

- 安装/helper 启动时为 `C:\ProgramData\VPN233\vpn233-engine.exe` 和安装目录内核各添加一条幂等的入站防火墙放行规则。缺少该规则时 Windows 会丢弃相当一部分经 TUN 进入的 TCP 流：小请求偶尔能过，Google 完整 TLS 大量超时。加规则后本机 10/10 与 4/4 全部 204。
- 内核进程一启动就写入实际 mixed/controller 端口，不再等 API 响应（TUN 首次启动可能要几分钟），避免外部工具误读旧的 7773/7772。
- TUN 等待超时后再探测一次 API，避免把刚开始响应的内核当成失败并杀掉。

## 0.9.29 — TUN MTU 修复

- Windows TUN 的 MTU 从 clash-rs 默认的 65535 改为 1500。65535 会让 smoltcp 发出远超链路 MTU 的 TCP 分段，小请求（204）能过，Google 这类完整 TLS 握手会被丢弃，表现为 TUN 模式下偶发全部超时。
- 该设置随每次运行时配置写入，覆盖订阅自带的 tun.mtu。

## 0.9.28 — DNS 与启动稳定性

- DNS 改为 UDP 优先（223.5.5.5 / 119.29.29.29），DoH 作为备用；不再把大陆不可达的 Google/Cloudflare DoH 放在 fallback 路径，避免非 CN 域名解析先等超时。
- 旧版默认 DNS 配置自动迁移到新顺序，自定义 DNS 不受影响。
- 清理残留内核的 tasklist/taskkill 全部加超时，进程枚举卡住时不再阻塞整个 TUN 启动。
- TUN 模式下修改 DNS/网络配置改为完整重启内核：clash-rs 的 PUT /configs 会关闭 netstack 且不重建，热重载后适配器还在但所有连接都会失败。

## 0.9.27 — TUN 首启等待、DNS 热重载与节点自动优化

- TUN 启动等待从 25 秒提高到 180 秒：首次启动需要复制/校验内核、注册 helper，杀毒软件扫描时更慢，不再过早判定失败并杀掉仍在启动的内核。
- 内核声明 `SAFE_PATHS`，DNS 页保存后可真正热重载 `profiles/runtime.yaml`，不必整核重启。
- 自动选节点更激进：当前节点虽可用但超过 1.5 秒时，仍会切到明显更快的节点。
- DNS 默认不再返回 AAAA（IPv6 解析改为默认关闭）：多数机场节点没有 IPv6 出口，返回 AAAA 会让浏览器先等 IPv6 超时；需要 IPv6 的用户可在 DNS 页打开。

## 0.9.26 — 启动自动选可用节点，TUN 启动不再卡住

- 内核启动后自动检查当前节点：当前节点不可用时按延迟选出最快可达节点并切换，解决「内核在跑、控制器正常、但所有网站超时」。
- url-test / fallback 组写入 lazy，跳过启动时逐节点预检，首屏启动更快。
- 虚拟网卡 helper 对 sc/tasklist/taskkill 全部加超时，服务管理器卡死时不再让 TUN 启动等上几分钟。
- 数据库/日志里保留自动切换提示，方便定位失效节点。

## 0.9.25 — Clash Verge 迁移与一键修复

- 从 Clash Verge 导入时优先导入远程订阅 URL（当前配置优先），不再只复制冻结的合并 YAML。
- 设置页新增「一键修复」：停止残留内核、清理 tun 状态、重新释放内置 vpn233-engine、重启并接管。
- 安装包继续只包含 vpn233-engine，不再包含 mihomo。

## 0.9.24 — 切换 vpn233-engine（Rust / clash-lib）

- Windows/macOS/Linux 内核从 mihomo 切换为 vpn233-engine（独立仓库，使用 clash-rs 的 clash-lib）。
- 进程名统一为 vpn233-engine；继续使用 mihomo 兼容配置与控制器 API。
- 安装包只内置 vpn233-engine，不再下载/运行 mihomo。
- 保留系统级 MSI、一次 UAC、自动注册 helper 与启动。

## 0.9.23

- 修复节点测速经常整组失败（504 `all proxies timeout`）：改为逐节点限并发测速（8 路），单个节点超时不再拖垮整组，已测出的结果也会保留。
- 单节点超时从 4 秒提高到 6 秒，覆盖 AnyTLS / Hysteria2 的握手与 TLS 时间；测速地址改为 HTTPS（`cp.cloudflare.com/generate_204`），避免中间设备劫持明文 204。
- 首选地址全部超时时自动改用 `www.gstatic.com/generate_204` 重试一次；结果提示改为「N 成功 / M 超时」，全部失败时提示换节点或检查网络。
- 节点列表默认按延迟从低到高排序（仍可切回默认顺序、名称、地区）。


## 0.9.22 — 安装后自动注册与启动

- Windows 系统级 MSI 增加两个 WiX 自定义动作：安装时注册当前用户的虚拟网卡 helper，安装完成后以普通用户权限启动 VPN233；用户只需在开始时确认一次 UAC。
- 不再需要单独的自制 Setup.exe；安装、helper 注册、启动全部由 WiX MSI 完成。
- 卸载仍执行 --uninstall-cleanup，清理 helper、计划任务和安装目录。
- 新增 DNS 页：原生 IPv6、Fake-IP/兼容模式、主/备/默认 DNS（IP、DoH、DoT）、自定义 Hosts；支持一键恢复推荐、国内 DoH、全球 DoH，保存后热重载内核。
- IPv6 默认开启：顶层 ipv6、dns.ipv6、AAAA 解析与 TUN IPv6 一起生效，优先使用 IPv6 降低 IPv4 连接数限制。
- 修复 TUN helper 偶发启动失败：首次没有写出 tun.pid 时自动结束并重试一次，避免“VPN 开着但界面连不上内核”。
- 修复内核被结束后不自动重启：TUN helper 清理 tun.pid 时现在会通知 app；重启失败自动重试一次并写入日志。
- 修复偶发黑窗：mihomo -v 版本探测与 Clash Verge 的 tasklist 探测全部隐藏窗口。

## 0.9.21 — 系统级 MSI、体积与安装信息修正

- Windows 只发布系统级 MSI：安装到 C:\VPN\VPN233，写入 HKLM，需要管理员权限；不再发布便携 exe、Windows tar.gz 面向用户的便携包，也不再发布 NSIS 安装器。
- MSI 改用 WiX high 压缩：同一套文件从约 39 MB 降到约 27 MB。
- MSI 内置 .mygo-files 并保留可写权限，自动更新仍可替换应用文件。
- MSI 安装时授予 Users 修改目录权限；卸载时运行 --uninstall-cleanup，一并移除 ProgramData helper、计划任务与安装目录。
- 修复安装器把「应用和功能」版本写死为 0.8.1：现在读取安装后 VPN233.exe 的文件版本。
- 增加打包校验：build-msi.ps1 输出 MSI 的 SHA-256，方便发布前核对。

## 0.9.20 — 安静清晰的界面重构（覆盖 0.9.19 苹果风配色）

- 颜色收敛为黑白灰骨架 + 一个蓝强调色 + 上传紫/状态色；撤销 0.9.19 的 11 组苹果风色相与功能着色，协议、策略组类型、动作按钮、日志级别不再按类型上色。
- 字号整体放大一档（正文 13、卡片标题 15、页面标题 22），统一 Segoe UI / 微软雅黑字族，卡片与列表行同步放大。
- 首页第一张卡就是 VPN 开关（含代理模式），顶栏常驻同一个开关：任何页面不用滚动就能开关 VPN；删除首页底部需要滚动才能点到的重复 VPN 卡片。
- 保留 0.9.19 的 Ctrl+1~0 / Ctrl+P 快捷键与内核启动优化。
- 自动检查更新间隔从 24 小时改为 10 分钟，设置页写明间隔。
- 修复内核连不上：导入 Clash Verge 配置时残留的 external-controller-pipe / controller-cors / external-ui 会抢走 TCP 控制器，现在统一删除，只保留 127.0.0.1 的 HTTP 控制器。
- 修复端口漂移后 UI 与 CLI 仍访问旧端口的问题：内核实际绑定的 mixed/controller 端口写进 runtime-ports.json，后台轮询、测速、系统代理与 --cli state 全部使用真实端口。
- 内核退出时启动流程提前失败并带上 core 的最后错误，不再让用户对着“处理中”等十几秒。
- 新增 scripts/build-msi.ps1：本机可产出 per-user/per-machine MSI，配合 AGENTS 的 Windows 本机安装验收闸门。
- 同步更新 DESIGN.md、README 与官网文案；删除仓库里的旧版截图。

## 0.9.19

- 主题全面改版：不再固定 Vercel 黑白骨架，改为跟随系统的苹果风浅色/深色分层配色；主按钮用系统蓝，卡片圆角与间距加大。
- 语义色从 6 组扩到 11 组：首页/订阅/节点/测试/地图/连接/流量/规则/日志/进程/设置各有稳定色相；协议标签、策略组类型、额度条也各自独立用色。
- 共享组件重做：卡片、页头图标底、pill、分段控件、统计块、进度条的尺寸与层次统一放大；侧栏导航项加高，选中态更清楚。
- 新增全局快捷键：Ctrl+1~0 切换十个页面，Ctrl+P 打开进程页。
- 性能：图表色板改为按主题缓存，避免连接/排行页面每帧重复分配；内核启动前清理残留 helper 仅在确实存在旧状态时执行，干净启动少一次 schtasks 往返。

## 0.9.18
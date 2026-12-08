# 任务

## 1. 组色

- [x] 1.1 `theme.go` 增加 `pageGroup()`、`groupTone()`、`trafficTones()`、`colorDown/Up()`，浅深两套色值。
- [x] 1.2 侧栏 `navItem` 使用组色图标、组色 16% 选中底、组色粗体标签和 3px 竖条。
- [x] 1.3 页头标题左侧 3px 组色竖条。
- [x] 1.4 `cardHeader` 改为接收组名，图标底 `Soft`、图标 `Base`；全站 15 个调用点按语义分组。
- [x] 1.5 统计 tile、图表、miniTraffic、上传/下载图标统一 Flow/Policy。
- [x] 1.6 订阅/节点/测试/地图/连接/规则/日志/进程的选中态与空态图标改用组色。
- [x] 1.7 `DESIGN.md` 色彩契约与反模式同步。

## 2. 内核常驻

- [x] 2.1 `settings.CoreAutostart`（默认 true），设置页替换原「启动即连接」为「内核随应用启动」。
- [x] 2.2 `App.WarmCore()`：静默启动内核，强制 `SystemProxy=false`、`Tun=false`，失败只写 `LastError`。
- [x] 2.3 `main.go` 按接管设置选择 `Start()` 或 `WarmCore()`。
- [x] 2.4 `App.Disconnect()`：关系统代理、关 TUN（必要时重启内核），不停内核。
- [x] 2.5 顶栏状态三态（未启动 / 内核就绪 / 代理中）与按钮三态（连接 / 接管 / 断开）。

## 3. 节点页

- [x] 3.1 节点页不渲染顶栏主按钮。
- [x] 3.2 主选择组 `Now` 为空时自动选第一个真实节点，`autoPicked` 防重试，重连后重置。
- [x] 3.3 节点页空态文案与 Route 组色图标。

## 4. 文案与验证

- [x] 4.1 全站“连接后才有数据”的空态改为“内核就绪 / 有流量后”。
- [x] 4.2 `go test ./...`、`go tool mygo vet .`、`gofmt` 全绿。
- [x] 4.3 真实 Clash Verge 配置经 `PatchConfig` 后 `mihomo -t` rule + TUN 双通过（`scripts/verify-verge-config.ps1`）。
- [x] 4.4 本机临时订阅实测：启动自动起内核、节点页无连接按钮、默认选中 HK-01，验证后已还原用户数据。

## 5. 端口避让

- [x] 5.1 默认端口 7890/9097 → 7770/7771，README、设置页文案、控制器注释同步。
- [x] 5.2 旧默认值一次性迁移，自定义端口保留；`settings` 包两条测试覆盖。
- [x] 5.3 端口占用自动顺延（先占控制器、再挑混合端口），实际端口写回设置。
- [x] 5.4 `profiles.json` 相对路径按数据目录解析，避免手改配置导致内核起不来。
- [x] 5.5 实机验证：mihomo 监听 127.0.0.1:7770/7771，`/version` 与 `/proxies` 可达，Proxy 组自动选中 HK-01；旧 7890 设置自动迁移。
## 6. 自洽运行

- [x] 6.1 安装包内置规则库，启动时复制到 `core/`，已有文件不覆盖。
- [x] 6.2 顶栏去「连接」：启动内核 / 接管网络 / 取消接管。
- [x] 6.3 内核崩溃自愈（连续 3 次停止并报原因），主动停内核不触发。
- [x] 6.4 `--cli state`、`--cli http <url>`、`--out`，GUI 子系统下 AttachConsole。
- [x] 6.5 实测：Verge 配置 → 内置规则库 → 7772/7771 → google 204 / youtube 200；kill 内核后自动恢复。
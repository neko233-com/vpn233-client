# v0.9 组色语义与内核常驻

## Why

纯黑白界面在 10 个页面、多个卡片之间只能靠读标题区分功能区，扫视成本高；同时节点页要求用户先点「连接」才能看到节点，和 Clash Verge “打开即有节点、选中即生效”的体验不一致。

## What Changes

- 视觉：黑白骨架保留，新增 6 个低饱和功能组色（Home / Route / Flow / Policy / Diag / System），只用于导航图标、页头竖条、卡片头图标底、选中态与图表系列色；主按钮仍黑/白。
- 图表：下载固定 Flow 青、上传固定 Policy 紫，避免上传线与“延迟偏高”的警告色语义冲突。
- 内核：新增 `coreAutostart`（默认开）。应用启动后静默运行 mihomo，不自动接管系统代理或 TUN；用户原有接管设置仍生效。
- 节点页：去掉顶栏「连接/断开」动作，点节点即切换出口；策略组在当前节点为空时自动选中第一个真实节点（跳过 DIRECT/REJECT）。
- 接管语义：顶栏主按钮三态（连接 / 接管 / 断开），「断开」只取消系统代理与 TUN，不停内核；停内核只保留在进程页「结束内核」。
- 端口：默认混合端口 7890 → 7770、控制器 9097 → 7771，避开 Clash Verge（7897/7898/7899）与 Clash for Windows（7890），两者可同时运行；旧默认值加载时一次性迁移，自定义端口不受影响；启动内核前先探测端口占用，占用时直接报出端口号。
- 文案：所有“连接后才有数据”的空态改为“内核就绪/有流量后”，与常驻模型一致。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `native-shell`：主题由纯黑白改为 6 组语义色；节点页无连接动作；内核常驻与接管分离。
- `native-design-system`：token 规则增加组色与图表系列色约束。
- `app-bootstrap`：启动流程新增静默暖内核，且不改变用户接管设置。

## Impact

- `internal/ui/theme.go`：`groupTone()`、`pageGroup()`、`trafficTones()`。
- `internal/ui/{ui,dashboard,proxies,profiles,testing,connections,logs,rules,settings,worldmap,widgets}.go`：组色调用、节点页按钮移除、状态三态、空态文案。
- `internal/app/{app,connections}.go`：`WarmCore()`、`Disconnect()`、默认节点自动选择。
- `internal/settings/settings.go`：`coreAutostart` 字段；默认端口 7770/7771 与旧默认值迁移。
- `internal/app/app.go`：`checkPort()` 端口前置探测。
- `internal/profile/profile.go`：`profiles.json` 里的相对路径按数据目录解析。
- `main.go`：启动时按接管设置选择 `Start()` 或 `WarmCore()`。
- `DESIGN.md`、`README.md`：色彩契约与行为说明。
- 不做：内核常驻不引入后台服务/开机自启代理；不改 mihomo 版本与配置覆写逻辑。

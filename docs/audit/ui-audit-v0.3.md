# VPN233 v0.3.0 UI 审计报告

- 审计对象：`vpn233-client` @ `9055292`（v0.3.0）
- 审计日期：2026-12-06
- 审计方式：4 路并行只读审计（首页/节点/地图、连接/订阅/规则/日志、测试/设置、发布资产与官网）
- 审计边界：只读。未修改任何代码与配置，未 commit/push，未改动 `build/`，未启动应用，未对真实站点发起探测
- 分级：P0 = 阻断发布或用户可见硬错误；P1 = 明显体验或契约偏差；P2 = 打磨项
- 总量：**P0 0 条 / P1 6 条 / P2 42 条**

## 一、用户诉求核对：测试 tab

反馈"漏了一个测试 tab，用来测试 google / chatgpt / claude / gemini 等是否能连接以及延迟"——逐层核对结果是**功能没漏，文档计数漏了**。

| 核对项 | 结论 | 证据 |
| --- | --- | --- |
| 代码里是否存在 | 存在，非占位 | `internal/ui/ui.go:22`（`PageTests`）、`internal/ui/testing.go:26`、`internal/app/probe.go:57` |
| 是否可达 | 侧边栏第 8 项 + 烧瓶图标 + 选中态 + 启动页可选项 | `ui.go:224`、`widgets.go:20`、`settings.go:130`、`ui.go:89,109-110,132-133` |
| 功能是否真实 | 12 个目标并行走 mihomo 混合端口探测，卡片显示延迟/HTTP 码/上次测试时间/单项重测 | `probe.go:40-65,113-122`；`testing.go:83-117` |
| 403 语义 | 符合 v0.3.0 既定设计（有 HTTP 响应且 status < 500 即"可达"），仅文案建议优化 | `probe.go:35-37`、`testing.go:207` |

对外呈现也已具备：官网 `docs/index.html:489-492` 引用 `assets/tests.png`，`docs/index.html:623-624` 有 FAQ 说明，`DESIGN.md:66,149-152` 已是 9 页、含测试页骨架。

唯一陈旧点：`.agents/parallel/lanes.md:19` 的 L12 验收仍写"8 页导航测试"（A1-P2-17 同源，文档计数过期，不影响运行）。审计后已修正为 9 页；若用户是在旧包或旧截图里看到缺页，属发布物版本问题，不是当前代码问题。

## 二、九页结论总表

| 页面 | 实现文件 | 结论 | P0 | P1 | P2 |
| --- | --- | --- | --- | --- | --- |
| 首页 | `internal/ui/dashboard.go` | 有偏差：主流程可达，空态四件套与空值表达不达标 | 0 | 1 | 7 |
| 节点 | `internal/ui/proxies.go` | 基本符合：自动测速触发时机与窄窗排布有偏差 | 0 | 0 | 5 |
| 地图 | `internal/ui/worldmap.go` | 有偏差：空态字号、图例单位、初始选中态不达标 | 0 | 0 | 4 |
| 连接 | `internal/ui/connections.go` | 有偏差：列与数据链符合契约，轮询报错被静默吞掉 | 0 | 1 | 5 |
| 订阅 | `internal/ui/profiles.go` | 有偏差：字段与操作链完整、无假数据，到期/用量状态化不足 | 0 | 1 | 4 |
| 规则 | `internal/ui/rules.go` | 基本符合：列表来自 `/rules` 实时接口，失败态与 Key 稳定性有问题 | 0 | 0 | 2 |
| 日志 | `internal/ui/logs.go` | 有偏差：日志真实且有上限，换行截断、级别选项、清空确认不达标 | 0 | 1 | 3 |
| 测试 | `internal/ui/testing.go` | 基本可用：导航/代理链路正确，端点偏重、错误分类过粗 | 0 | 2 | 5 |
| 设置 | `internal/ui/settings.go` | 基本符合：两栏布局与落盘链路完整，多为打磨项 | 0 | 0 | 2 |
| 共用（header） | `internal/ui/ui.go` | 标题字号越档 | 0 | 0 | 1 |

四页数据链核验结论：连接、订阅、规则、日志均来自实时 API 或本地存储，**无假行、假流量、假日志**；日志上限 800 行，列表已做视口虚拟化；侧栏 9 项含测试页，全部可达并正确高亮。

## 三、三项硬验收

| 验收项 | 结论 | 证据 |
| --- | --- | --- |
| 安装包不含演示数据 | **通过** | `7z l` 列 setup exe / tar.gz 条目：无 `profiles.json`、`test01.yaml`、`direct.yaml`、`core.log`、`crash.log`、`cache.db`；仅含 `geoip.metadb` 等正常资源；首启空数据启动，不播种示例订阅 |
| 403 语义 | **通过（设计一致）**，文案可优化 | `probe.go:35-37` 定义 `<500` 即可达；`docs/assets/tests.png` 中 Claude `403`、Gemini `429` 判为可达属预期；仅"可访问"措辞易误解，见 A3-P2-01 |
| 官网下载链接 | **通过** | 7 个下载 URL 逐项 HEAD 返回 200，文件名与 Release 资产逐一匹配 |

Release 资产核对：5 个安装包（setup exe / dmg / deb / rpm / tar.gz）+ Windows 免安装版 `VPN233.exe` + `checksums.txt`；本地文件哈希、Release API 返回大小三方一致，checksums 全覆盖；`mygo.json`、README、官网、release notes、tag 五处版本号均为 0.3.0。`VPN233.exe` 是刻意的免安装绿色版，官网与 README 双入口并存，非冗余资产。

## 四、P1 清单（6 条）

| ID | 页面 | 问题 | 位置 |
| --- | --- | --- | --- |
| A2-P1-03 | 连接 | `/connections` 轮询失败静默 `continue`，陈旧列表与速率继续显示且无任何提示 | `internal/app/app.go:873-875` |
| A3-P1-01 | 测试 | 12 个探测目标中 10 个打站点首页重 HTML，延迟含整页 TTFB，与节点测速的 204 口径不可比 | `internal/app/probe.go:42-52` |
| A3-P1-02 | 测试 | 网络错误不分类（DNS/拒连/TLS/代理无响应全为"连接失败"）；client 12s 超时可能误标"连接失败"而非"超时" | `internal/app/probe.go:71,85-91` |
| A2-P1-01 | 日志 | 长消息未单行截断，固定 28 行高内换行被裁掉，关键报错尾部不可见 | `internal/ui/logs.go:64` |
| A2-P1-02 | 订阅 | 到期不分档：无临近/过期着色、无剩余天数，用户无法判断是否将过期 | `internal/ui/profiles.go:106-108` |
| A1-P1-01 | 首页 | "当前节点"空态缺图标与主入口，用户不知道去哪选节点 | `internal/ui/dashboard.go:244-249` |

## 五、P2 索引（42 条，明细见第六节）

| ID | 页面/对象 | 问题 |
| --- | --- | --- |
| A1-P2-01 | 首页 | 禁用词"机场"残留（`dashboard.go:159,198`） |
| A1-P2-02 | 首页 | 订阅空态缺图标（`dashboard.go:166-173`） |
| A1-P2-03 | 首页 | 空闲速率/流量用 `0` 而非契约 `—`（`dashboard.go:123-129`） |
| A1-P2-04 | 首页 | 活跃连接 tile 数值无单位（`dashboard.go:125`） |
| A1-P2-05 | 首页 | 嵌套两层 Scroll，双滚动条风险（`dashboard.go:37-43`） |
| A1-P2-06/07 | 首页 | 圆角 9 硬编码；header 与卡片模式切换器重复 |
| A1-P2-08 | 节点 | 视图构建里自动触发本组测速（`proxies.go:63-66`） |
| A1-P2-09 | 节点 | 表头+搜索+两按钮窄窗无换行（`proxies.go:105-122`） |
| A1-P2-10 | 节点 | 超长名截断无 hover 详情（`proxies.go:87,90,143`） |
| A1-P2-11/12 | 节点 | 分组行圆角 7/字号 8；搜索 label 与 placeholder 重复 |
| A1-P2-13 | 地图 | 空态标题 11px、解释 9px，低于 15-16/10-11 档位（`worldmap.go:141-142`） |
| A1-P2-14 | 地图 | 图例 `<150ms` 数字与单位无空格（`worldmap.go:236-239`） |
| A1-P2-15/16 | 地图 | 初始自动选中首个地区；主地图卡无空态 |
| A1-P2-17 | 共用 | header 主标题 22px 超出 page title 15 档位（`ui.go:289`） |
| A2-P2-01 | 连接 | "已关闭"分段为占位死页（`connections.go:43-49`） |
| A2-P2-02 | 连接 | 未运行/无匹配空态缺四件套（`connections.go:50-61`） |
| A2-P2-03 | 连接 | 网络为空默认标 TCP，可能误标（`connections.go:79-82`） |
| A2-P2-04 | 连接 | 行内 × 按钮未保证 28×28 热区（`connections.go:104`） |
| A2-P2-05 | 连接 | 过滤未覆盖 DestIP 与 rulePayload（`connections.go:19-23`） |
| A2-P2-06 | 订阅 | `Traffic` 字段从不写入，UI 分支为死代码（`profiles.go:97-98`） |
| A2-P2-07 | 订阅 | 无远程订阅时"全部更新"仍报成功（`app.go:657-666`） |
| A2-P2-08 | 订阅 | 超总量时百分比可 >100%（`profiles.go:94`） |
| A2-P2-09 | 订阅 | `profiles.png` 陈旧：本地卡不可能有流量条/到期（`docs/assets/profiles.png`） |
| A2-P2-10 | 规则 | 列表 Key 含索引，过滤后身份不稳定（`rules.go:58`） |
| A2-P2-11 | 规则 | 加载失败与空列表同形，未用 `RulesLoaded` 区分（`rules.go:51-55`） |
| A2-P2-12 | 日志 | 级别下拉缺 CORE，stdout 行无法单独过滤（`logs.go:32,79-80`） |
| A2-P2-13 | 日志 | 行数统计显示总数而非过滤后行数（`logs.go:34`） |
| A2-P2-14 | 日志 | "清空"无二次确认（`logs.go:35-37`） |
| A3-P2-01 | 测试 | 403/401/404/429 文案"可访问"易误解，建议"有响应/可达"+风控提示（`probe.go:33-37`；`testing.go:79,207`） |
| A3-P2-02 | 测试 | 探测 ctx 未随断开取消，在飞请求仍写回 UI（`testing.go:165-181`） |
| A3-P2-03 | 测试 | 失败项仍渲染出错前残余耗时 ms（`testing.go:99-104`） |
| A3-P2-04 | 测试 | 并发探测无信号量限流（`probe.go:110-126`） |
| A3-P2-05 | 测试 | 无页面快捷键 / 托盘入口（`main.go:92-111`） |
| A3-P2-06 | 设置 | 内核版本空值回退硬编码 `v1.19.34`（`settings.go:210-212`） |
| A3-P2-07 | 设置 | 下拉/端口本地缓存值运行中不同步（`settings.go:24-29,75`） |
| A4-P2-01 | Release/Git | 标签未含 glob 修复提交，从标签重跑 CI 有产物匹配风险 |
| A4-P2-02 | 官网 | 品牌图标与灯箱图片 alt 为空 |
| A4-P2-03 | 官网下载区 | 下载行未附单文件 SHA-256，仅全局 checksums 链接 |
| A4-P2-04 | Release notes | "只上传…"文案与免安装版并存事实轻微矛盾 |

## 六、逐页详审

> 以下为四组并行审计的原始记录，按页面归属排列；条目字段为页面 / 严重级 / 现象与证据 / 文件行号 / 复现 / 修复建议。

> 组 A1：首页 / 节点 / 地图


- 审计范围：`internal/ui/dashboard.go`、`internal/ui/proxies.go`、`internal/ui/worldmap.go`、`internal/ui/worldmap_data.go`；共用件 `ui.go` / `theme.go` / `widgets.go` 仅在影响这三页时引用。
- 只读审计：未改仓库文件、未构建、未启动应用、未发起网络探测。
- 核查状态分支：未连接、连接中(Busy)、已连接(Running)、无订阅、无策略组/无节点、搜索无匹配、无定位节点、空闲速率为 0、延迟 0/未测速、超长名称（截断路径）。
- 假数据核查：三页代码均读取 `app.App` 实时状态（`Profiles / Groups / Proxies / Delays / History / Nodes()`），未发现硬编码假节点、假延迟、假流量、假订阅；`worldmap_data.go` 仅为 Natural Earth 110m 陆地 bitmask，无城市假数据。
- 死按钮核查：首页（管理/更新订阅/复制链接/测速/换一个/系统代理/TUN/快捷入口）、节点页（分组行/节点卡/测速全部/测速本组/搜索框）、地图页（地区行/去添加订阅）均已接到 `app.App` 方法或页面跳转，未发现死按钮、假开关。

### 页面：首页（internal/ui/dashboard.go）

#### 结论：有偏差 — 主流程可达，空态四件套与空值表达不达标，存在文案与冗余滚动问题

#### A1-P1-01 当前节点空态缺图标与主入口，不满足空状态四件套
- 页面：首页
- 严重级：P1
- 现象与证据：未选节点时只渲染标题「尚未选择节点」+ 一句解释，既无 28–40px 图标，也无主入口按钮；用户在该卡片上没有任何可点动作，只能依赖 header 的连接按钮。DESIGN.md:108 规定空状态固定四件套：图标 + 标题 + 解释 + 一个主入口；DESIGN.md:109 要求文案告知下一步做什么。
- 文件/行号：internal/ui/dashboard.go:244-249（对照合规样例同文件 :166-173）
- 复现：清空订阅/未选择节点，打开首页 → 右侧「当前节点」卡只显示两行文字，无图标、无按钮。
- 修复建议：补一个 28–32px muted 图标；主入口给「去选择节点」（跳 `PageProxies`）或在无订阅时给「添加订阅」。

#### A1-P2-01 文案使用被禁止的营销词「机场」
- 页面：首页
- 严重级：P2
- 现象与证据：订阅卡副标题「配置与机场流量」、未上报流量时 kvRow「机场未上报」。DESIGN.md:170 明确不写「机场」，统一用「订阅」「节点」「出口」。
- 文件/行号：internal/ui/dashboard.go:159、:198
- 复现：首页 → 当前订阅卡头部副标；订阅未上报流量时第二行「机场未上报」。
- 修复建议：改为「配置与订阅流量」「订阅未上报流量」。

#### A1-P2-02 订阅空态缺图标（四件套缺一项）
- 页面：首页
- 严重级：P2
- 现象与证据：无订阅分支有标题、解释、主按钮「添加订阅」，但缺 28–40px 图标；其余三项合规。
- 文件/行号：internal/ui/dashboard.go:166-173
- 复现：无订阅打开首页 → 「还没有订阅」居中文字 + 蓝色按钮，卡内无图标。
- 修复建议：补 iconLayers/iconPlus 一类 28–32px muted 图标。

#### A1-P2-03 空闲速率/流量用 `0` 展示，未按契约用 `—`
- 页面：首页
- 严重级：P2
- 现象与证据：未连接时上传/下载速度显示 `0 B/s`，上传量/下载量显示 `0 B`，活跃连接显示 `0`；DESIGN.md:97 规定统计 tile 空值用 `—`，不要用 `0` 冒充数据。`delayText` 对 0 已正确返回 `—`（widgets.go:130-135），速率/流量未对齐同一规则。first-run.png 底部可见 `0 B/s`、`0 B`。
- 文件/行号：internal/ui/dashboard.go:123-125、:128-129；格式化 internal/ui/widgets.go:137-150
- 复现：未连接打开首页 → 流量统计下六个 tile：速度 `0 B/s`、本次连接流量 `0 B`、活跃连接 `0`；在线时长已正确显示 `—`（:130-134）。
- 修复建议：`Running=false` 或对应计数为 0 时数值位渲染 `—`，单位/备注保留。

#### A1-P2-04 活跃连接 tile 数值无单位
- 页面：首页
- 严重级：P2
- 现象与证据：数值位纯数字 `fmt.Sprintf("%d", a.Connections)`，副标仅「当前会话」；DESIGN.md:96 统计 tile 数值必须带单位。
- 文件/行号：internal/ui/dashboard.go:125
- 复现：首页 → 流量统计第一行第三块「活跃连接」，数字后无「个」。
- 修复建议：数值格式化改为 `%d 个` 或在 sub 中注明单位。

#### A1-P2-05 首页嵌套两层 Scroll，存在双滚动条/高度塌陷风险
- 页面：首页
- 严重级：P2
- 现象与证据：`View` 已在外层包 `ui.Scroll`（ui.go:175），`dashboard()` 内部又包一层 `ui.Scroll(...).FillHeight()`；内层滚动容器挂在外层滚动列的子项上，高度依赖父容器剩余高度，窄窗口/内容变多时可能出现双滚动条或内层高度塌陷。
- 文件/行号：internal/ui/dashboard.go:37-43；外层 internal/ui/ui.go:175-188
- 复现：首页内容超出一屏（多订阅+长节点名），观察纵向滚动行为是否出现两层滚动条。
- 修复建议：去掉内层 `ui.Scroll`，直接用 Column 交给外层滚动。

#### A1-P2-06 页面内直写圆角 9，未走控件圆角 token（契约 8）
- 页面：首页
- 严重级：P2
- 现象与证据：接管按钮卡片 `Radius(9)`；DESIGN.md:68 控件/输入圆角 8，DESIGN.md:184 反模式「页面内硬编码圆角」。同页 quickCard/card 用 10 卡片圆角合规，仅此控件块偏差。
- 文件/行号：internal/ui/dashboard.go:293
- 复现：首页 → 网络接管卡内两个接管块圆角目测大于右侧代理模式控件。
- 修复建议：改为 8，或在 theme 中暴露控件圆角 token 后引用。

#### A1-P2-07 代理模式在 header 与卡片内重复各有一个切换器
- 页面：首页
- 严重级：P2
- 现象与证据：header segmented 在 home/proxies/map 三页常驻（ui.go:293-298），首页「代理模式」卡内又放一个同选项 segmented（dashboard.go:89-91）；两处绑同一 `a.Settings.Mode`，状态同步但视觉冗余，密集时像两个可独立操作的控件。
- 文件/行号：internal/ui/dashboard.go:87-91；internal/ui/ui.go:293-298
- 复现：首页观察顶部右侧与代理模式卡内各一组「规则/全局/直连」。
- 修复建议：二选一；建议保留卡内切换，header 只留状态 pill 与连接按钮。

#### 截图一致性核查（首页）
- docs/assets/home.png、first-run.png 侧边栏 9 个入口（含「测试」），与当前 `ui.go:213-225` 一致，不存在截图缺 tests 入口的陈旧问题；卡片结构（订阅卡/节点卡/网络接管/代理模式/流量统计/三张快捷卡）与代码分支一一对应。
- home.png 中「演示机场 · 全球专线」「102.0 GB / 500.0 GB」「2027-01-01」为截图时临时订阅数据，代码无对应回填逻辑；截图本身不构成代码缺陷，但重拍前应清理这类演示数值。

### 页面：节点（internal/ui/proxies.go）

#### 结论：基本符合 — 布局/状态/可达性到位，自动测速触发时机与窄窗排布有偏差

#### A1-P2-08 视图构建时自动触发本组测速，触碰「视图构建不起 goroutine」反模式
- 页面：节点
- 严重级：P2
- 现象与证据：进入页面且 `a.Running` 时，对未测过的组直接调 `a.TestGroup(group.Name)`；测速在 `app.TestGroup` 内起 goroutine 走本地内核 API。DESIGN.md:189 反模式：「在视图构建里做阻塞 IO 或启动 goroutine 直接改 UI」。当前有 `u.tested` 每组只触发一次的门控，且只连本地 127.0.0.1 内核，风险有限，但触发点位于视图函数内。
- 文件/行号：internal/ui/proxies.go:63-66；触发链 internal/app/app.go:531-550
- 复现：已连接状态下进入节点页，切换到新策略组，观察该组节点延迟被自动测量（无需点测速按钮）。
- 修复建议：改为进入页面后由事件/下拉完成回调触发，或在页头给「自动测速」开关；至少把触发从视图构建函数中移出。

#### A1-P2-09 页头一行塞标题列 + 搜索框 + 两个测速按钮，窄窗口无换行
- 页面：节点
- 严重级：P2
- 现象与证据：表头 Row 内依次为分组标题列、168px 搜索框、「测速全部」「测速本组」两个按钮；Row 无换行能力。窗口最小尺寸 980×640（DESIGN.md:65）下，右栏扣除 224px rail 与间距后宽度偏紧，标题/按钮存在被压缩或截断风险。
- 文件/行号：internal/ui/proxies.go:105-122；rail 宽度 :69（224，在契约 220–236 内）
- 复现：窗口拖到 980 宽，打开节点页，观察标题列、搜索框、两按钮是否挤在一起或文字截断。
- 修复建议：窄窗下按钮收进第二行，或把两个测速按钮合并为一个下拉；搜索框宽度随剩余空间伸缩。

#### A1-P2-10 节点/分组名称单行截断，但无 hover 详情查看方式
- 页面：节点
- 严重级：P2
- 现象与证据：节点名、分组名、分组副标均 `SingleLine()` 截断；DESIGN.md:104、:179 要求截断文本必须提供完整内容查看方式（hover/详情），当前卡片与行未挂 hover tooltip。
- 文件/行号：internal/ui/proxies.go:87、:90、:143
- 复现：导入名称很长的节点（如带机房/线路后缀的 30+ 字符名），节点卡名称被省略号截断，悬停不显示全名。
- 修复建议：长按/hover 弹出全名 tooltip，或卡片双击进详情。

#### A1-P2-11 分组行圆角 7、计数字号 8 等细节硬编码，未完全对齐控件 token
- 页面：节点
- 严重级：P2
- 现象与证据：分组行 `Radius(7)`（契约控件 8）；行内计数 `FontSize(8)`（Micro 慎用，DESIGN.md:58）。颜色均走 theme token，未出现 `ui.Hex`，合规。
- 文件/行号：internal/ui/proxies.go:84、:88
- 复现：节点页左侧策略组列表行圆角与右侧节点卡（Radius 8）不一致。
- 修复建议：分组行圆角对齐 8；计数字号提至 9。

#### A1-P2-12 搜索框 label 与 placeholder 文案重复
- 页面：节点
- 严重级：P2
- 现象与证据：`Label("搜索节点")` 同时 `Placeholder("搜索节点")`，占位文案与标签同义重复。
- 文件/行号：internal/ui/proxies.go:115
- 复现：节点页页头搜索框，标签与占位提示同文。
- 修复建议：placeholder 改为「输入名称过滤」之类示例文案。

#### 状态与空态核查（节点）
- 无策略组分支：图标 40 + 标题 16 粗体 + 解释/错误 + 主入口「去添加订阅」（:21-33），符合四件套；主入口跳 `PageProfiles` 而非直接开添加弹窗，契约未强制，可接受。
- 搜索无匹配：显示「没有匹配的节点」（:124-128），有反馈但无清空搜索入口，建议补一个清除按钮（P2，未单列编号）。
- 未连接：`Delays` 全 0，延迟点 muted、文字 `—`，颜色同时配数字/符号，符合 DESIGN.md:40、:178。
- 节点卡协议/UDP pill、当前选中卡 `Accent` 浅底+描边、点击接 `SelectNode`，均与 DESIGN.md:126 节点卡范式一致。

#### 截图一致性核查（节点）
- docs/assets/proxies.png：左侧 5 个策略组、右侧两列节点卡、「当前」pill、SOCKS5/UDP 标识、延迟位占位，与当前代码 GridView 两列自适应（minWidth 236，proxies.go:130）结构一致；截图未出现与代码矛盾的控件。分组名「人工智能/流媒体/自动选择」为截图时订阅内容，非代码假数据。

### 页面：地图（internal/ui/worldmap.go）

#### 结论：有偏差 — 离线数据与双击切换交互合规，空态字号、图例单位、初始选中态不达标

#### A1-P2-13 空状态标题/解释字号低于契约档位
- 页面：地图
- 严重级：P2
- 现象与证据：无定位节点时标题 `FontSize(11)`、解释 `FontSize(9)`；DESIGN.md:108 空态标题 15–16 粗体、解释 10–11 muted。图标 28px 合规（:140）。
- 文件/行号：internal/ui/worldmap.go:139-146
- 复现：无订阅/节点名无可识别城市，打开地图 → 右侧列表空态标题与解释字号明显小于首页/节点空态。
- 修复建议：标题提至 15 粗体，解释提至 10–11。

#### A1-P2-14 图例延迟数值与单位之间无空格
- 页面：地图
- 严重级：P2
- 现象与证据：图例 `<150ms`、`<350ms`、`>350ms`；DESIGN.md:171 规定数字与单位留空格（`41 ms`）。同页 `delayText` 输出 `41 ms` 带空格，图例未对齐。
- 文件/行号：internal/ui/worldmap.go:236-239
- 复现：地图卡底部图例三组延迟区间标签。
- 修复建议：改为 `<150 ms` 等。

#### A1-P2-15 进入页面即自动选中首个地区，无「未预览」初始态
- 页面：地图
- 严重级：P2
- 现象与证据：`clusters` 非空时直接把 `u.mapRegion` 置为排序后第一个 cluster 的 Key，右侧列表首行与地图 marker 立即呈现高亮选中态；此时用户并未点击。DESIGN.md:131 交互定义为「第一次点地区只预览」，初始应处于未预览态。
- 文件/行号：internal/ui/worldmap.go:86-88
- 复现：有多个可定位节点时打开地图，未做任何点击，列表第一项已高亮、地图上对应 marker 带选中外圈。
- 修复建议：初始 `mapRegion` 留空，仅在用户点击后赋值；选中外圈/列表高亮同步取消。

#### A1-P2-16 主地图卡无空态，无节点时仍渲染空网格与图例
- 页面：地图
- 严重级：P2
- 现象与证据：`len(clusters)==0` 时空态只渲染在右侧面板（:138-148）；左侧深色地图卡仍绘制网格、陆地 bitmask、空图例与「0 个地区 / 0 个节点」pill，地图区本身没有「暂无节点可定位」的占位表达。
- 文件/行号：internal/ui/worldmap.go:99-117、:138-148
- 复现：无订阅打开地图，左侧深色卡只有底图网格和图例，无空态文案。
- 修复建议：clusters 为空时地图卡中央叠空态图标+文案，图例与计数 pill 可隐藏。

#### 交互与数据核查（地图）
- 双击切换：点未选地区仅预览（`mapRegion` 赋值），再点同一地区调 `SelectNodeAnywhere(bestNode())`（:178-184），与 DESIGN.md:131 一致；目标节点不在可切换选择器时 `app.SelectNodeAnywhere` 弹 toast 说明（app.go:1091-1113）。
- 离线：位置来自 `geo.Locate` 本地词表，`worldLand` 为本地 bitmask，无 GeoIP/网络请求，符合 L04/L13 约定；合成名（DIRECT/REJECT/GLOBAL 等）经 `IsSynthetic` 过滤（:41-43）。
- 标记：当前节点白圈、选中地区多层外圈+城市标签、多节点聚合数字，均按 DESIGN.md:130 绘制；延迟颜色与 `delayColor` 阈值（150/350）一致，图例同时给区间文字，不只靠颜色。
- 当前出口卡：节点名/策略组/延迟取自 `a.Node / a.PrimaryGroup / a.NodeDelay`，未选时 `—`/「未选择节点」兜底（:203-207）。
- 未发现硬编码 marker、假聚合数、假延迟。

#### 截图一致性核查（地图）
- docs/assets/map.png：左深色地图卡 + 底部三 tile、右侧地区列表 + 当前出口卡，与代码布局（worldmap.go:97-211）一致；图例四项、聚合数字、当前 pill 均对应代码。截图「15 个地区 / 16 个节点」为当时订阅内容，非代码常量。

### 导航与共用件核查（internal/ui/ui.go，影响三页）

#### 导航核查：9 页全部可达并高亮，文档计数已对齐（无缺陷）
- 页面：首页 / 节点 / 地图（导航共用）
- 严重级：无发现
- 核查证据：代码侧 9 个页面常量 `home/proxies/map/connections/profiles/rules/logs/tests/settings`（ui.go:13-23），侧边栏 9 个 `navItem` 全部渲染且按 `u.Page` 高亮（ui.go:213-225、:259-282），`View` 分支 9 页均可到达（ui.go:158-188），`StartPage` 白名单覆盖 9 页（ui.go:87-93）。DESIGN.md:66 写「9 个入口」；`.agents/parallel/lanes.md:19` 工作区当前为「9 页导航测试」（相对 HEAD 的 8 → 9 属用户未提交改动，非本次审计引入），计数一致。
- 文件/行号：internal/ui/ui.go:13-23、:213-225；DESIGN.md:66；.agents/parallel/lanes.md:19
- 复现：逐条点击侧边栏 9 个入口，页面均切换并高亮，无不可达页、无漏高亮。

#### A1-P2-17 header 主标题字号 22，超出契约 page title 15 档位
- 页面：首页 / 节点 / 地图（header 共用）
- 严重级：P2
- 现象与证据：`ui.Text(title).FontSize(22).Bold()`；DESIGN.md:52 Hero 17、:53 Page title 15。三页 header 标题均走此共用件，节点/地图页标题被放大到 22。
- 文件/行号：internal/ui/ui.go:289
- 复现：任一页面顶部主标题字号明显大于卡片标题层级。
- 修复建议：页面标题回 15–17，22 仅保留给首页主数字场景。


> 组 A2：连接 / 订阅 / 规则 / 日志


- 审计方式：只读静态审计，未改仓库文件、未启动应用、未发起网络探测。
- 审计范围：`internal/ui/connections.go`、`profiles.go`、`rules.go`、`logs.go`；数据来源 `internal/app/app.go`、`internal/profile/profile.go`、`internal/core/api.go`；契约 `DESIGN.md`、`.agents/parallel/lanes.md` L05–L08。
- 导航一致性：侧栏 9 项齐全（首页/节点/地图/连接/订阅/规则/日志/测试/设置），测试页已在列（`internal/ui/ui.go:213-225`），无缺页。
- 总体结论：**无 P0**。四个页面数据均来自 mihomo 实时接口或本地存储，未发现写死示例行、假流量、假到期、假日志；长列表经 mygo `List`/`Table` 视口虚拟化渲染（模块源码 `ui/list.go:12-22`、`docs-zh/ui/table.md:5`）；日志缓冲上限 800 条（`app/app.go:803-805`）；订阅删除有二次确认（`ui/ui.go:386-399`）；“关闭全部”在无连接时禁用（`connections.go:37`）。

### 页面：连接（internal/ui/connections.go）

#### 结论：有偏差 —— 列与数据链符合契约，但轮询报错被静默吞掉，空态与个别交互细节不达标。

#### A2-P1-03 连接轮询接口失败被静默跳过，列表与速率停留在陈旧值且无提示

- 页面：连接
- 严重级：P1
- 现象与证据：`app.go:871-875` 每秒拉取 `/connections`，`if err != nil { continue }` 直接跳过，既不 Toast 也不置错误态；视图（`connections.go:33-35` 顶部速率、`connections.go:18` 列表）继续渲染上一轮的陈旧连接与速率。对比规则页失败会 `Notify("读取规则失败…")`（`app.go:759-762`），两处口径不一致。
- 文件/行号：`internal/app/app.go:873-875`；视图侧 `internal/ui/connections.go:17-26,33-35`
- 复现：内核运行中断开 controller（或停掉 mihomo 进程），连接页仍显示旧连接、旧速率，无任何错误提示。
- 修复建议：轮询失败累计 N 次后 `a.Notify("连接列表读取失败：…")`，或在连接页空态区分“未运行 / 读取失败”；不要仅 `continue`。

#### A2-P2-01 “已关闭”分段是占位死页，无历史连接

- 页面：连接
- 严重级：P2
- 现象与证据：`connections.go:43-49` 切到“已关闭”只显示两行说明文案“已关闭的连接暂不保留 / 关闭后的连接会从活跃列表消失”，不提供历史列表。DESIGN §连接契约为“活跃/已关闭”分段；当前该分段无实际功能。
- 文件/行号：`internal/ui/connections.go:30,43-49`
- 复现：进入连接页，点击“已关闭”。
- 修复建议：要么在 app 层保留最近关闭连接的短期快照（如内存缓存最近 50 条）填充该分段；要么按产品决策先隐藏该分段，避免出现无功能的 Tab。

#### A2-P2-02 未运行 / 无匹配空态只有一行灰字，缺 DESIGN 规定的空态四件套

- 页面：连接
- 严重级：P2
- 现象与证据：`connections.go:50-55`（未运行）与 `connections.go:56-61`（无匹配）均只有单个 11px muted 文本；DESIGN §5 空状态要求“图标（28–40）+ 标题（15–16 粗体）+ 一句解释 + 一个主入口”，§6 连接页要求“无连接时给解释”。对比订阅页空态已实现四件套（`profiles.go:44-56`）。
- 文件/行号：`internal/ui/connections.go:50-61`
- 复现：内核未启动进入连接页；或过滤出不存在的关键词。
- 修复建议：补图标 + 粗体标题；未运行态主入口指向启动/节点页。

#### A2-P2-03 网络字段为空时默认标注 TCP，可能误标

- 页面：连接
- 严重级：P2
- 现象与证据：`connections.go:79-82`，`conn.Metadata.Network` 为空时子标题硬写 `"TCP"`。mihomo 一般会返回 tcp/udp，但空值即猜 TCP 属于无依据推断；DESIGN §9 要求状态不只靠猜测展示。
- 文件/行号：`internal/ui/connections.go:79-83`
- 复现：构造一条 metadata.network 为空的连接（如内核版本差异）。
- 修复建议：空值显示 `—`，不要补默认协议。

#### A2-P2-04 行内“×”关闭按钮未保证 28×28 点击区域

- 页面：连接
- 严重级：P2
- 现象与证据：`connections.go:104` `ui.Button(c, "×").Width(28)` 只设宽度，未设高度；DESIGN §9 要求可点击区域不小于 28×28。
- 文件/行号：`internal/ui/connections.go:104`
- 复现：窄行高下用指针悬停实测热区。
- 修复建议：显式 `.Height(28)`，或换成图标按钮并固定尺寸。

#### A2-P2-14 过滤条件未覆盖目标 IP 与规则负载

- 页面：连接
- 严重级：P2
- 现象与证据：`connections.go:19-23` 仅检索 `Metadata.Host`、`Metadata.Process`、`Rule`、`Chains`；`Metadata.DestIP`（`api.go:86`）与 `RulePay/rulePayload`（`api.go:75,84`）不可搜。按 IP 直连访问时，主机列走 IP 回退（`connections.go:120-122`）尚可命中，但规则负载检索不到。
- 文件/行号：`internal/ui/connections.go:16-26`
- 复现：用 DestinationIP 关键词过滤一条直连 IP 连接。
- 修复建议：把 `Metadata.DestIP`、`RulePay` 加入小写匹配列表。

#### 已核验无问题（连接页）

- 表格列与 DESIGN §6 一致：主机/流量/链路/规则/进程/时长/关闭（`connections.go:64-71`）。
- 行速率来自 `ConnRates` 差分计算（`app.go:882-901`），累计流量来自 `conn.Download`（`connections.go:89`），非写死。
- 单条关闭 `DELETE /connections/{id}`（`app.go:1151-1162`）、关闭全部 `DELETE /connections`（`app.go:1165-1181`）均真实调用内核 API；失败有 Toast（`app.go:1157-1159,1171-1174`）。
- 连接行高 34（`connections.go:63`），链路/规则/进程均 `trim` + `SingleLine` 截断（`connections.go:96-100`）。
- 连接列表 `Key` 按连接 ID 绑定（`connections.go:62`），刷新时状态不漂移。

### 页面：订阅（internal/ui/profiles.go）

#### 结论：有偏差 —— 卡片字段与操作链完整、无假数据；到期/用量的状态化呈现与个别分支不达标。

#### A2-P1-02 到期时间不区分临近到期 / 已过期，无状态色与剩余天数

- 页面：订阅
- 严重级：P1
- 现象与证据：`profiles.go:106-108` 只要 `p.Expire > 0` 就以 `TextMuted` 显示绝对日期，不计算剩余天数，也不按 DESIGN §2/§5 上 Warning（临近到期）/ Danger（过期）着色；`Expire` 来自 `Subscription-Userinfo: expire`（`profile.go:271-273`）。过期订阅在卡片上与有效订阅视觉无差别。
- 文件/行号：`internal/ui/profiles.go:103-109`；数据字段 `internal/profile/profile.go:35,182,272`
- 复现：构造 `Expire` 为过去时间（或 3 天内）的订阅记录，卡片不出现 Danger/Warning 提示。
- 修复建议：按剩余天数分档：已过期 → Danger 文案“已过期”；≤7 天 → Warning；其余 TextMuted；日期旁补“剩 N 天”。

#### A2-P2-05 `Traffic` 字符串字段在解析层从不写入，UI 分支不可达

- 页面：订阅
- 严重级：P2
- 现象与证据：`profiles.go:97-98` 在 `Total == 0` 且 `p.Traffic != ""` 时展示该字符串；但 `profile.go` 的 `fetch/parseUserinfo` 只解析 Upload/Download/Total/Expire（`profile.go:229-277`），从未给 `Traffic` 赋值，该分支是死代码，实际只会落到 `profiles.go:100`“机场未上报流量”。
- 文件/行号：`internal/ui/profiles.go:97-98`；`internal/profile/profile.go:31`
- 复现：静态检索 `Traffic =` / `Traffic:` 赋值点，解析层无写入。
- 修复建议：要么在 `parseUserinfo` 保留原始流量文本写入 `Traffic`，要么删除该分支与字段。

#### A2-P2-06 “全部更新”在没有任何远程订阅时仍提示更新成功

- 页面：订阅
- 严重级：P2
- 现象与证据：`app.go:645-669` 遍历跳过 local 订阅；若全部为本地配置，`failed == 0`，最终 `Notify("全部订阅已更新")`（`app.go:665`），`profiles.go:21` 按钮也无禁用态。用户看到成功提示但实际未执行任何更新。
- 文件/行号：`internal/ui/profiles.go:21-23`；`internal/app/app.go:645-668`
- 复现：仅导入本地 YAML，点击“全部更新”。
- 修复建议：计数 remote 数量，为 0 时禁用按钮或 Toast“没有可更新的远程订阅”。

#### A2-P2-07 用量超过总量时进度条截断但百分比可显示 >100%

- 页面：订阅
- 严重级：P2
- 现象与证据：`profiles.go:94` 直接 `%.1f%%` 输出 `used/Total*100`；`progressBar` 内部把 fraction 钳到 1（`widgets.go:188-193`），但文字百分比不钳制，供应商口径不一致时可能出现 105.3%。
- 文件/行号：`internal/ui/profiles.go:89-96`
- 复现：构造 `Upload+Download > Total` 的记录。
- 修复建议：百分比同样钳到 100%，或超限时显式标注“已超量”。

#### 已核验无问题（订阅页）

- 卡片数据来自本地存储 `a.Profiles`（`app.go:714-717`），用量 `Used = Upload+Download`（`profile.go:39`），均来自订阅响应头；无写死演示机场/演示流量。
- 空态四件套齐全：图标 36 + 15 粗体标题 + 说明 + 主按钮（`profiles.go:44-56`）。
- 删除订阅走 `AlertDialogWith` 二次确认，删除按钮非主按钮（`ui/ui.go:386-399`；`profiles.go:134-137`）。
- 操作链：更新 `UpdateProfile`、使用 `UseProfile`、复制写剪贴板 + Toast、本地“打开”Shell 路径，均真实落地（`profiles.go:113-133`；`app.go:626-703`）。
- 未使用的远程订阅才显示“复制”；本地订阅不显示更新/复制（`profiles.go:117-133`）。
- 自动更新 pill 读全局设置 `Settings.AutoUpdate/UpdateHours`（`profiles.go:17-19`；`settings.go:23-24`）。

### 页面：规则（internal/ui/rules.go）

#### 结论：基本符合 —— 列表来自 `/rules` 实时接口，过滤/计数/刷新链路可用；失败态与 Key 稳定性有小问题。

#### A2-P2-08 列表 `Key` 包含行索引，过滤后身份不稳定

- 页面：规则
- 严重级：P2
- 现象与证据：`rules.go:58` `Key` 为 `fmt.Sprintf("%d|%s|%s|%s", i, ...)`，索引 `i` 参与身份；按 mygo `ListState.Key` 语义（模块 `ui/list.go:43-48`），Key 应是条目的稳定身份，过滤/增删后应跟随条目而不是位置。当前写法在过滤前后同一规则的 Key 会变，焦点/选中位置无法跟随。
- 文件/行号：`internal/ui/rules.go:57-58`
- 复现：输入过滤词使规则序号重排，观察选中行跳动。
- 修复建议：Key 只用 `Type|Payload|Proxy`（三者在单条规则内可视为唯一），去掉索引 `i`。

#### A2-P2-09 规则加载失败 / 首次未返回 与“规则列表为空”呈现同形

- 页面：规则
- 严重级：P2
- 现象与证据：`rules.go:51-55` 只要 `len(rows) == 0` 就显示“没有匹配的规则”；`app.go:759-762` 拉取失败仅 Toast，`a.Rules` 保持 nil；`RulesLoaded` 标志（`app.go:74`）未被视图使用。首拉未返回期间或接口报错后，用户看到的是空列表而非错误态。
- 文件/行号：`internal/ui/rules.go:15-22,45-55`；`internal/app/app.go:752-766`
- 复现：内核运行后断开 controller 刷新规则；或规则接口返回错误。
- 修复建议：视图读取 `RulesLoaded` 区分“加载中 / 读取失败 / 确实为空”，失败态给重试入口。

#### 已核验无问题（规则页）

- 列与 DESIGN §6 一致：序号、payload、类型、策略（`rules.go:62-65`）。
- 规则来自 `GET /rules`（`api.go:232-240`；`app.go:757`），无写死示例规则。
- 过滤覆盖 Type/Payload/Proxy（`rules.go:27-33`）；计数 `过滤后 / 总数`（`rules.go:38`）；刷新按钮真实调用 `RefreshRules`（`rules.go:39-41`）。
- 规则行高 36（`rules.go:57`），payload 与类型均 `SingleLine`（`rules.go:63-64`）。
- 未运行态提示“连接后加载规则”，并在停止时重置 `rulesAsked`（`rules.go:15-22,45-49`）。
- 长列表走 `ui.List` 视口虚拟化，不一次性渲染上千行（模块 `ui/list.go:12-22`）。

### 页面：日志（internal/ui/logs.go）

#### 结论：有偏差 —— 日志流真实、有上限；消息换行截断、级别选项与清空确认不达标。

#### A2-P1-01 长日志消息未单行截断，固定行高下换行被裁切

- 页面：日志
- 严重级：P1
- 现象与证据：`logs.go:64` 消息文本只有 `.Grow(1)`，未加 `SingleLine()`；mygo `Text` 默认在可用宽度内换行（模块 `docs-zh/ui/text.md:3`），而日志行高固定 28（`logs.go:51`）。长消息（含长 URL、代理链）会折到第二行并被固定行高裁切；DESIGN §5 表格/列表要求“长文本单行截断，不要自动换行把表格撑高”，反模式清单亦禁“表格行内容换行导致行高跳动”。
- 文件/行号：`internal/ui/logs.go:51,61-65`
- 复现：内核输出一条超长日志（如带完整 query 的订阅/ provider 日志），观察第二行是否被裁。
- 修复建议：消息文本加 `.SingleLine()`；需要看全文时走 hover 详情或点击展开（参照 DESIGN §9 截断文本须提供完整内容查看方式）。

#### A2-P2-10 级别下拉缺少 CORE 选项，无法单独过滤内核 stdout 日志

- 页面：日志
- 严重级：P2
- 现象与证据：`logs.go:32` 下拉为 `ALL/INFO/WARNING/ERROR/DEBUG`；但 `levelLabel` 会把 `core` 标为 `CORE`（`logs.go:79-80`），`app.go:147-148,797-799` 把内核 stdout 以 level `core` 送入缓冲。选任何非 ALL 级别都会把这些 CORE 行过滤掉，且下拉中无法选中 CORE。
- 文件/行号：`internal/ui/logs.go:32,71-84`；`internal/app/app.go:147-148,796-801`
- 复现：内核启动期 stdout 日志进入缓冲后，切到 INFO/WARNING 等任一选项，CORE 行消失。
- 修复建议：下拉补 `CORE`，或把 stdout 行并入 INFO/对应级别。

#### A2-P2-11 行数统计显示缓冲总数，而非当前过滤后行数

- 页面：日志
- 严重级：P2
- 现象与证据：`logs.go:34` 计数取 `len(a.Logs)`，不随级别/关键词过滤变化；过滤后界面上的行数与右上角数字不一致。
- 文件/行号：`internal/ui/logs.go:18-28,34`
- 复现：输入过滤关键词或切到 ERROR，右上角“N 行”不变。
- 修复建议：显示 `len(lines)`（过滤后），或改为 `过滤后 / 总数` 格式。

#### A2-P2-12 “清空”日志无二次确认

- 页面：日志
- 严重级：P2
- 现象与证据：`logs.go:35-37` 点击“清空”直接 `a.ClearLogs()`（`app.go:794`），无确认弹窗。DESIGN §5 Danger 规则“删除必须二次确认”；本次审计维度 5 也要求核查清空日志的二次确认。日志虽为内存临时数据，但与订阅删除（已有确认，`ui/ui.go:393`）口径不一致。
- 文件/行号：`internal/ui/logs.go:35-37`；`internal/app/app.go:793-794`
- 复现：日志流积累多条后点击“清空”，记录立即消失且不可撤销。
- 修复建议：按产品口径补确认弹窗，或在 Toast 中提供撤销；至少与订阅删除保持同一确认标准。

#### 已核验无问题（日志页）

- 日志来自 mihomo `/logs` WebSocket 流 + 内核 stdout（`api.go:268-300`；`app.go:986-988,147-148`），无假日志。
- 缓冲上限 800 条，超出裁剪（`app.go:803-805`），无无限增长导致内存/卡顿的问题。
- `FollowEnd = true`（`logs.go:50`）；mygo 内部在用户滚离末尾时暂停跟随、滚回末尾再跟随（模块 `ui/list.go:55-62`、`docs-zh/ui/list.md:46`），符合 DESIGN §6“用户上滚时暂停跟随”。
- ERROR/WARNING 行有底色区分，级别文字与颜色同时给出（`logs.go:56-63,86-98`），不只靠颜色。
- 级别/关键词过滤生效（`logs.go:19-28`）；时间格式 `01-02 15:04:05`（`logs.go:62`）。

### 截图一致性核对（docs/assets/）

- `connections.png`：空态文案、0 B/s 速率、过滤框、禁用态“关闭全部”与当前代码一致（`connections.go:30-39,56-61`）；侧栏 9 项与代码一致。
- `rules.png`：表头与单行结构（序号/payload/类型/策略 pill）与代码一致；示例规则（openai.com/claude.ai 等）为演示数据，代码本身不写死。
- `logs.png`：时间/级别/消息三列结构与代码一致；12 条 INFO 为演示快照。
- `profiles.png`：**陈旧/矛盾**（见下）。

#### A2-P2-13 `profiles.png` 把本地订阅与远程用量/到期画在同一张卡上，与代码分支矛盾

- 页面：订阅
- 严重级：P2
- 现象与证据：截图卡片 pill 为“本地”，来源“本地配置 · test01.yaml”，同时显示 `102.0 GB / 500.0 GB` 进度条与“到期 2027-01-01”。代码路径：本地配置由 `AddLocal` 导入，不发请求、不解析 `Subscription-Userinfo`（`profile.go:128-152`），`Total/Expire` 恒为 0；按 `profiles.go:89-108` 分支，本地卡不会出现流量条与到期日期。截图混合了两种来源，易误导 UI 评审。
- 文件/行号：`docs/assets/profiles.png`；对照 `internal/ui/profiles.go:89-108`、`internal/profile/profile.go:128-152`
- 复现：静态比对截图文案与代码分支条件。
- 修复建议：重新截取真实本地卡（无流量条/到期）与远程卡（有进度条/到期）两张图，或在图注标明为设计稿演示数据。

### 附：本次未发现的问题类型

- 无写死示例连接/订阅/规则/日志行，无假流量、假到期时间。
- 无死按钮：关闭全部、单条关闭、更新、使用、复制、删除、刷新、清空、过滤均落到对应 app 方法或内核 API。
- 无静态可见的崩溃点；map 读取均有零值保护（`connectionHost`、`firstNonEmpty`、`trim`）。
- 四个页面未出现页面内硬编码 `ui.Hex("#...")`（Hex 仅集中在 `theme.go`）。

> 组 A3：测试 / 设置


只读审计，未改仓库任何文件、未启动应用、未对真实站点发探测。审计基准：用户诉求"漏了一个测试 tab，用来测试 google / chatgpt / claude / gemini 等是否能连接以及延迟"。

### 用户诉求核对

- **(a) 这个 tab 在代码里到底有没有？** 有。`PageTests = "tests"` 定义于 `internal/ui/ui.go:22`；视图路由分支 `internal/ui/ui.go:182-183`；页面实现 `internal/ui/testing.go:26`。非占位：探测走真实 HTTP 请求 `internal/app/probe.go:57`。
- **(b) 是否可达（侧边栏入口、图标、高亮、启动页可选项）？** 可达。侧边栏第 8 项 `internal/ui/ui.go:224`（`navItem(c, PageTests, iconTest, "测试", "")`），图标 `internal/ui/widgets.go:20`（iconTest 烧瓶 SVG），选中态由 `navItem` 统一处理 `internal/ui/ui.go:261-267`；无任何条件隐藏。启动页下拉含"测试" `internal/ui/settings.go:130`，双向映射 `internal/ui/ui.go:109-110` / `132-133`，StartPage 白名单 `internal/ui/ui.go:89`，settings normalize `internal/settings/settings.go:99`。视图测试 `main_test.go:37-44` 点击"测试"并断言 Google/ChatGPT/Claude/Gemini 渲染。**无键盘快捷键、托盘菜单无测试入口**（P2）。
- **(c) 功能是否真实可用（不是占位 UI）？** 基本可用：12 个固定目标 `internal/app/probe.go:40-53`；请求经 mihomo 混合端口 `127.0.0.1:<mixedPort>` 发出 `internal/app/probe.go:63-65`（显式 `http.ProxyURL`，不读系统环境代理，不是直连冒充代理）；并发 goroutine `internal/app/probe.go:113-122`；卡片显示延迟、HTTP 状态码、上次测试时间、单项重测 `internal/ui/testing.go:100-117`。
- **(d) 判定语义是否正确（尤其 403）？** 按 v0.3.0 设计口径正确：`Reachable = 有 HTTP 响应且 status < 500`（`internal/app/probe.go:35-37`），403/401/404/429 计入"可达"。Cloudflare 拦截、登录墙、站点风控常返回 403/429，此时 TCP+TLS 已到对端，链路确实通；这是一致的设计取舍。唯一问题是**文案层面**："可访问"易被误解为"内容可用"，见 A3-P2-01。

> 代码层 vs 对外呈现层：代码、侧边栏、启动页、视图测试、官网截图（`docs/index.html:489-492` 引用 `assets/tests.png`）、官网 FAQ（`docs/index.html:623-624`）、`DESIGN.md:66,149-152` 均已包含测试页；spec、README、官网 FAQ 与代码口径一致。唯一陈旧处：`.agents/parallel/lanes.md:19` L12 验收仍写"8 页导航测试"（文档计数过期，不影响运行）。

### 页面：测试（internal/ui/testing.go）

#### 结论

导航与框架完整，代理链路正确，并发与线程模型基本合理；状态码"可达"判定为既定设计，无 P0。主要遗留：探测端点偏重、网络错误分类过粗，以及 403/429 场景下文案易误解。

#### A3-P1-01 探测端点多用首页重 HTML，延迟包含大页面 TTFB

- 页面：测试
- 严重级：P1
- 现象与证据：12 个目标中仅 Google、YouTube 用 `generate_204`（`probe.go:41,45`）；ChatGPT/Claude/Gemini/GitHub/X/Telegram/Netflix/Spotify/Wikipedia/Discord 共 10 个打站点根首页（`probe.go:42-52`），首字节要吃完整 HTML 响应，延迟口径与节点测速（204 端点）不可比，且放大请求体积。
- 文件/行号：`internal/app/probe.go:42-52`
- 修复建议：优先 204 / 轻量生成端点（如 `/generate_204`、静态资源 HEAD）；必须打首页时改用 HEAD 或记录 TTFB 而非整页等待。

#### A3-P1-02 网络错误不分类，客户端超时可能被错标"连接失败"

- 页面：测试
- 严重级：P1
- 现象与证据：
  - `probe.go:85-91`：`err != nil` 时仅区分 `ctx.Err()==DeadlineExceeded` → "超时"，其余一律 "连接失败"。DNS 解析失败、TCP 拒绝、TLS 握手失败、代理端口未监听全部混成同一文案，UI 无法区分（`serviceCode` 直接吐 `Err`，`testing.go:229-230`）。
  - `probe.go:71` 客户端 `Timeout: 12s`；外层 ctx 15s（`testing.go:166`）。客户端自身 12s 超时触发时，是 client 内部 context 截止，外层 `ctx.Err()` 未必是 DeadlineExceeded，该次会被归到"连接失败"而非"超时"。
- 文件/行号：`internal/app/probe.go:71,85-91`
- 修复建议：按错误类型拆文案（DNS 失败 / 连接被拒 / TLS 失败 / 代理无响应 / 超时）；统一用外层 ctx 超时判定，client.Timeout 与 ctx 对齐。

#### A3-P2-01 403/401/404/429 文案"可访问"易被误解为"内容可用"

- 页面：测试
- 严重级：P2
- 现象与证据：判定函数 `internal/app/probe.go:35-37` 把 `<500` 全部计入 Reachable，UI 统一渲染绿色"可访问"pill（`testing.go:207-208`、绿边框 `79-80`、绿延迟 `216-221`）。截图 `docs/assets/tests.png` 中 Claude `HTTP 403`、Gemini `HTTP 429` 即此态。链路可达不等于站点内容可用：403/429 可能是 Cloudflare 风控、登录墙或地区限制，用户看到绿色"可访问"容易误判节点能正常使用这些服务。
- 文件/行号：`internal/app/probe.go:33-37`；`internal/ui/testing.go:79,207,216`
- 复现：已连接节点，测试页对 Claude/Gemini 发起探测；被拦截/限流的站点卡片显示绿色"可访问"+ `HTTP 403/429`。
- 修复建议：维持"有响应即可达"的判定不变；文案把"可访问"改为"有响应/可达"，并对 401/403/404/429/451 补充提示（如副标题或次级 pill："403/429 可能是风控或登录墙，不代表站点可用"），与 2xx 的正常可达在视觉上做弱区分（不必新增失败态）。

#### A3-P2-02 探测 context 未与断开连接联动，在飞请求继续写回 UI

- 页面：测试
- 严重级：P2
- 现象与证据：`testing.go:165-181` 启动 goroutine 用 `context.WithTimeout(Background(), 15s)`，未持有 App 生命周期句柄；用户中途断开（`App.Stop`）后，在飞探测完成仍 `Post` 回写卡片。启动守卫只在 `runServiceTests` 入口检查 `a.Running`（`testing.go:136-138`），中途断开不取消。
- 文件/行号：`internal/ui/testing.go:165-181`
- 修复建议：复用可取消的根 ctx，断开时 `cancel()`；回写前再检查 `a.Running`。

#### A3-P2-03 失败项仍显示失败前经过的耗时，无独立失败耗时语义

- 页面：测试
- 严重级：P2
- 现象与证据：`testing.go:100` 无论成败都渲染 `Latency.Milliseconds()`；失败时该值是出错前经过的时间（拒绝≈0ms、超时≈12s），红字展示，旁边只靠 `serviceCode` 给错误文案。失败场景建议显示"—"或"超时/失败"，不把残余耗时当延迟。
- 文件/行号：`internal/ui/testing.go:99-104,214-223`

#### A3-P2-04 探测并发无上限（当前 12 个可接受）

- 页面：测试
- 严重级：P2
- 现象与证据：`probe.go:113-122` 每个目标一个 goroutine，无信号量限流；目标少（12）时无碍，清单扩大后可能瞬间打满本地连接。
- 文件/行号：`internal/app/probe.go:110-126`

#### A3-P2-05 无快捷键 / 托盘入口到达测试页

- 页面：测试
- 严重级：P2
- 现象与证据：全仓未注册页面快捷键；托盘菜单 `main.go:98-111` 只有显示窗口、系统代理、退出。侧边栏可达但缺快捷路径。
- 文件/行号：`main.go:92-111`

### 状态码语义映射表

判定源码：`internal/app/probe.go:35-37,85-99`；UI 呈现：`internal/ui/testing.go:79-91,200-233`。口径：维持"有 HTTP 响应即可达"的设计语义，仅在文案上区分响应类型。

| 状态 / 错误 | 当前判定 | 当前 UI 文案 / 颜色 | 期望判定（审计口径） | 证据行号 |
| --- | --- | --- | --- | --- |
| 2xx（200/204 等） | Reachable=true | "可访问" 绿 pill + 绿边框 + 绿延迟，显示 `HTTP 2xx` | 维持可达语义，文案标"有响应/可达"，正常通过 | probe.go:36,94；testing.go:207-208 |
| 3xx | Go client 默认跟随最多 10 跳，按最终状态码判定；中间 3xx 不单独落库 | 跟随最终码呈现 | 维持可达语义，按最终码归类 | probe.go:64-71（默认 CheckRedirect 未覆盖） |
| 401 | Reachable=true（`<500`） | "可访问" 绿，`HTTP 401` | 维持可达语义，文案标注"需鉴权/登录墙"，不计内容可用 | probe.go:36；testing.go:207 |
| 403 | Reachable=true（`<500`） | "可访问" 绿，`HTTP 403`；截图 Claude 即此态 | 维持可达语义，文案标注"被拦截/风控"，提示不代表站点可用 | probe.go:33-37；testing.go:79,207；docs/assets/tests.png |
| 404 | Reachable=true | "可访问" 绿，`HTTP 404` | 维持可达语义，文案标注"站点异常/路径不存在" | probe.go:36；testing.go:207 |
| 429 | Reachable=true | "可访问" 绿，`HTTP 429`；截图 Gemini 即此态 | 维持可达语义，文案标注"限流"，提示不代表站点可用 | probe.go:36；testing.go:207；tests.png |
| 5xx（500/502/503/504） | Reachable=false，`Err="HTTP 5xx"` | "失败" 红 pill，码进 Err 文案 | 失败（红），维持现状 | probe.go:96-98；testing.go:209-210,229-230 |
| DNS 解析失败 | err，外层 ctx 未截止 | "失败" 红，文案"连接失败" | 失败（红），文案应细分"DNS 失败" | probe.go:85-91 |
| TCP 连接拒绝 | err，外层 ctx 未截止 | "失败" 红，文案"连接失败" | 失败（红），文案"连接被拒/代理无响应" | probe.go:85-91 |
| TLS 握手失败 | err，外层 ctx 未截止 | "失败" 红，文案"连接失败" | 失败（红），文案"TLS 失败" | probe.go:85-91 |
| 超时（外层 ctx 15s / client 12s） | 外层 deadline → "超时"；client 12s 截止可能误归"连接失败" | "失败" 红 | 失败（红），文案统一"超时" | probe.go:71,86-87；testing.go:166 |

### 页面：设置（internal/ui/settings.go）

#### 结论

两栏卡片布局完整；启动页下拉与双向映射覆盖"测试"；各开关均落盘；内核信息可读。问题多为打磨项。

#### 导航 / 启动页一致性（必查 2）

- 启动页下拉 9 项含"测试"：`settings.go:130`（`[]string{"首页","节点","地图","连接","订阅","规则","日志","测试","设置"}`）。
- 正向 label→value：`ui.go:132-133`（"测试"→PageTests）；反向 value→label：`ui.go:109-110`（PageTests→"测试"）。
- 白名单：`ui.go:89`；settings normalize：`settings.go:98-102`；默认值 `home`：`internal/settings/settings.go:43`。链路闭合，无遗漏。

#### A3-P2-06 内核版本空值回退硬编码 `v1.19.34`，可能冒充真实版本

- 页面：设置
- 严重级：P2
- 现象与证据：`settings.go:204-214`，`CoreVersion` 为空时 `shortCoreVersion` 返回硬编码 `"v1.19.34"`；截图 `docs/assets/settings.png` 内核版本行即显示该回退值。内核未取到版本时，用户看到的是写死版本号而非"未知"。
- 文件/行号：`internal/ui/settings.go:210-212`
- 修复建议：空值显示"未获取"或"—"，不要给具体版本号。

#### A3-P2-07 本地缓存值懒加载，运行中外部改设置不刷新

- 页面：设置
- 严重级：P2
- 现象与证据：`settings.go:24-29`，`u.startPage`、`u.portValue` 仅在为空/0 时从 `a.Settings` 初始化；若其他流程改了设置，卡片上的下拉/端口输入不回同步。
- 文件/行号：`internal/ui/settings.go:24-29,75`

#### 其余逐项核对

- **两栏布局**：`settings.go:31` 外层 Row，左栏 `系统/网络`（32-119），右栏 `客户端/订阅/内核/关于`（121-200）。与 `docs/assets/settings.png` 一致。
- **开关是否真写入 settings**：系统代理 `SetSystemProxy`→`saveSettings`（`app.go:439-441`）；TUN / 允许局域网 / IPv6 走 `SetNetwork`→`saveSettings`（`app.go:490-491`）；开机启动 `SetStartup`（`app.go:430-433`）；启动即连接 / 自动更新 / 更新间隔直接 `a.Save()`（`settings.go:61-63,147-149,159-161`）。均落盘。
- **重启生效提示**：网络类改动 `SetNetwork` 在运行中 toast"网络设置已保存，正在重启内核"并 `Restart()`（`app.go:492-495`）；混合端口"应用"按钮同路径（`settings.go:76-79`）。日志级别走 `SetLogLevel` 热生效（`app.go:499-505`）。
- **内核信息**：版本 / 状态 / 控制器 / 路径 + 安装更新内核、打开数据目录按钮，`settings.go:166-179`。路径写死 `core/mihomo.exe`（`settings.go:171`），跨平台展示与 `exeName()` 不一致的小问题（P2）。
- **截图比对**：`settings.png` 两栏、卡片分组、开关态、启动页下拉当前值"设置"，与代码渲染一致；未发现缺卡或错位。

### 截图比对汇总

- `tests.png`：12 张服务卡、3 列、顺序 Google/ChatGPT/Claude/Gemini/YouTube/GitHub/X/Telegram/Netflix/Spotify/Wikipedia/Discord，与 `probe.go:40-53` 清单及 `testing.go:70` `Columns(3)` 一致；卡片字段（名称、host、pill、延迟、HTTP 码、上次时间、重测按钮）与 `testing.go:83-117` 一致。截图中 Claude 403、Gemini 429 绿"可访问"即 A3-P2-01 文案问题的现场。
- `settings.png`：布局、分组、开关、内核行与代码一致；启动页下拉选中"设置"。


> 组 A4：v0.3.0 发布资产与官网


- 审计对象：`neko233-com/vpn233-client`，Release `v0.3.0`，官网 `docs/index.html` + `docs/CNAME`
- 审计方式：只读。未改仓库、未 commit/push、未上传/删除资产、未解包执行安装包；`build/` 仅列目录与 `7z l` / `tar -t` 列条目。
- 线上资产清单来源：`gh release view v0.3.0 --repo neko233-com/vpn233-client --json ...`（API 实返，非本地推断）。
- Release 元数据：name=`VPN233 v0.3.0`，tag=`v0.3.0`，createdAt `2026-12-06T14:23:12Z`，publishedAt `2026-12-06T14:25:34Z`，isDraft=false，isPrerelease=false，targetCommitish=`main`。
- 审计时间基准：2026-12-06（UTC+8）。

### Release 资产核对表

API 实返 7 个资产（5 安装包 + 1 免安装绿色版 + 1 校验文件）。本地参考目录 `build/release-v03/`，字节数与 API 逐一双向核对。

| 期望资产 | 本地大小 (B) | Release 是否存在 | Release 大小 (B) | SHA-256（API digest / 本地 Get-FileHash / checksums.txt 三方一致） | 结论 |
| --- | --- | --- | --- | --- | --- |
| `vpn233-setup-0.3.0-amd64.exe` | 6,167,249（5.88 MB） | 是 | 6,167,249 | `3ea1a1358fb1bae1805924f7c589af9744c4a225a589121f07e240e990c2e969` | ✅ 一致 |
| `VPN233.exe`（Windows 免安装绿色版，设计内形态） | 15,086,080（14.4 MB） | 是 | 15,086,080 | `7525d02f71645e004ed268fbadeb01c43e46bd95d36975e76a2fd0d89db6f4ab` | ✅ 一致 |
| `vpn233-0.3.0.dmg` | 12,869,632（12.27 MB） | 是 | 12,869,632 | `2399b87d9ebf37beb650c5b16720e7eb0bdaa25691beaae5cad0282fb9eacc5d` | ✅ 一致 |
| `vpn233_0.3.0_amd64.deb` | 7,258,338（6.92 MB） | 是 | 7,258,338 | `024ed9d0b69a152de5e6447f56cdecc794d8693816d5fef30e4fb9e0343ad7bc` | ✅ 一致 |
| `vpn233-0.3.0-1.x86_64.rpm` | 7,259,621（6.92 MB） | 是 | 7,259,621 | `1bf7184ae420ed8a37be41dfb46af3834f7ca3dbcc005ff4b94edce54b4c378e` | ✅ 一致 |
| `vpn233-0.3.0-linux-amd64.tar.gz` | 7,908,005（7.54 MB） | 是 | 7,908,005 | `bf340a44220c642e7327b72b0c8fa74b5f756644f3e8dd866d5bd3e71a21ab4e` | ✅ 一致 |
| `checksums.txt` | 540 | 是 | 540 | `b7c0173fd5211f6b4c51e9c10d191a264dd3d85a34961cef744dccf692484b05` | ✅ 存在 |

#### checksums 覆盖与哈希校验

- `build/release-v03/checksums.txt` 共 6 条，覆盖全部 5 个安装包 + 免安装版：
  1. `vpn233_0.3.0_amd64.deb`
  2. `vpn233-0.3.0-1.x86_64.rpm`
  3. `vpn233-0.3.0-linux-amd64.tar.gz`
  4. `vpn233-0.3.0.dmg`
  5. `vpn233-setup-0.3.0-amd64.exe`
  6. `VPN233.exe`
- 本地 `Get-FileHash -Algorithm SHA256` 6 个文件逐一复算，与 `checksums.txt`、API 返回 `digest` 三方完全一致，无缺项、无哈希不符。

#### CI glob 与实际上传名

- 当前 HEAD `.github/workflows/build.yml:85-91`：
  - `dist/*/windows-amd64/*.exe`
  - `dist/*/darwin-universal/*.dmg`
  - `dist/*/linux-amd64/*.deb`
  - `dist/*/linux-amd64/*.rpm`
  - `dist/*/linux-amd64/*.tar.gz`
  - 嵌套目录 glob 已修好，与 `actions/download-artifact` 实际解包布局（`dist/<artifact>/<platform>/`）匹配。
- 标签提交 `60dc2f9` 处的旧 glob 为扁平路径 `dist/windows-amd64/*.exe` 等（`git show 60dc2f9:.github/workflows/build.yml`），与嵌套布局不匹配；glob 修复提交 `9055292` 在标签之外（见问题清单 A4-P2-01）。

#### 标签与 Release notes

- 标签 `v0.3.0` 指向 commit `60dc2f92df534c9dc94e46a28ca6d1d207ba4723`（`feat: v0.3.0 service probes, map polish, OpenSpec lanes`）。
- HEAD 为 `9055292`（`ci: fix release asset globs for nested artifacts`），是标签提交的后继提交，未被标签指向。
- Release 正文与 `build/release-notes-v03.md` 逐字一致（`gh release view --json body` 比对）。

### 安装包内容核对

#### 打包配置侧

- `mygo.json`：仅 `name / identifier / version / out / ios / android`，无 `files / resources / installer` 附加段；`version=0.3.0`。
- 仓库 `resources/` 目录为空；`scripts/` 仅 `new-lane.ps1`、`parallel-check.ps1`（流程脚本，不进包）。

#### 包内条目（只读列清单）

| 条目 | 是否出现在包内 | 是否应出现 | 严重级 | 证据 |
| --- | --- | --- | --- | --- |
| `profiles.json`（示例订阅清单） | 否（安装包/压缩包条目内均无） | 否 | — | NSIS 条目清单、tar.gz 清单、deb/rpm/dmg 字符串扫描均无命中 |
| `test01.yaml` / `direct.yaml` / `runtime.yaml`（示例配置） | 否（包内无文件；二进制内 `runtime.yaml` 为运行时路径常量，见下） | 否 | — | 同上 |
| `settings.json`（演示设置） | 否 | 否 | — | 同上；源码 `internal/settings/settings.go:60` 仅在运行时读写用户目录 |
| `cache.db`（缓存库） | 否 | 否 | — | 字符串扫描无命中 |
| `core.log` / `crash.log`（日志） | 否 | 否 | — | 二进制内文件名是代码路径常量（`internal/core/manager.go:254`），非打包日志 |
| `geoip.metadb`（GeoIP 库） | 否 | 否（本版本内核首次启动联网下载，未随包内置；属正常） | — | 包内无该文件 |
| `VPN233.exe`（客户端主程序） | 是（setup exe 内 15,086,080 B；绿色版即本体） | 是 | — | `7z l vpn233-setup-0.3.0-amd64.exe` |
| `icon.png` | 是 | 是 | — | 同上；tar.gz 内亦含 |
| NSIS 插件（`nsDialogs.dll` / `System.dll` / `nsExec.dll` / `modern-wizard.bmp`） | 是 | 是（安装器自身组件） | — | 同上 |
| `vpn233.desktop` / `vpn233.png` / `.mygo-files` | 是（tar.gz） | 是（Linux 桌面集成与标记文件） | — | `tar -tzf vpn233-0.3.0-linux-amd64.tar.gz` |

#### 各包清单明细

- **Windows setup exe**（`7z l`，NSIS-3 Unicode，7 files）：
  `$PLUGINSDIR\modern-wizard.bmp`、`$PLUGINSDIR\nsDialogs.dll`、`$PLUGINSDIR\System.dll`、`$PLUGINSDIR\nsExec.dll`、`VPN233.exe`、`icon.png`、`.mygo-files`。无任何应用数据/演示文件。
- **Linux tar.gz**（`tar -tzf`）：`icon.png`、`vpn233`、`vpn233.desktop`、`vpn233.png`、`.mygo-files`。干净。
- **DEB / RPM**：7z 可识别外层 Ar/Rpm，内层 `data.tar.gz` / `cpio.gz` 未再向下解包；对安装包做 ASCII 字符串扫描，`profiles.json / test01.yaml / direct.yaml / settings.json / cache.db / core.log / crash.log / geoip.metadb` 均无命中。
- **DMG**：7z 仅列出 GPT 分区布局（`4.disk image` 为镜像负载）；字符串扫描无上述演示/日志/缓存文件名命中。

#### 首启行为（源码佐证，未运行）

- `internal/profile/profile.go:57-72`：`Open()` 仅在 `profiles.json` 已存在时读取；缺失时返回空清单，不写入任何默认/示例订阅。
- `internal/app/app.go:114-142`：`New()` 从数据目录加载设置与 profile；`ActiveID` 仅在已有 profile 时取首个，无播种逻辑。
- 结论：首启从空数据开始，不在用户目录生成示例 profiles。

### 官网核对

#### 下载链接逐项核对（线上 HTML `docs/index.html`）

线上抓取 `https://vpn.neko233.com` 返回 200，下载区 6 个平台条目 + checksums 链接均正常渲染。HTML 内链接全部走 `releases/latest/download/<资产名>` 形式；逐个 HEAD 请求实测 200，资产名与 API 实返资产一一对应：

| 平台条目 | HTML 行号 | 下载 URL 文件名 | 对应 Release 资产 | 实测状态 | 结论 |
| --- | --- | --- | --- | --- | --- |
| Windows 安装包 | 512 | `vpn233-setup-0.3.0-amd64.exe` | 同名资产存在 | 200 | ✅ |
| Windows 免安装 | 519 | `VPN233.exe` | 同名资产存在 | 200 | ✅ |
| macOS Universal | 526 | `vpn233-0.3.0.dmg` | 同名资产存在 | 200 | ✅ |
| Linux DEB | 533 | `vpn233_0.3.0_amd64.deb` | 同名资产存在 | 200 | ✅ |
| Linux RPM | 540 | `vpn233-0.3.0-1.x86_64.rpm` | 同名资产存在 | 200 | ✅ |
| Linux tar.gz | 547 | `vpn233-0.3.0-linux-amd64.tar.gz` | 同名资产存在 | 200 | ✅ |
| 校验文件 | 555 | `checksums.txt` | 同名资产存在 | 200 | ✅ |

- 无写死 `0.2.0` / `0.1.0` 的旧版链接；无错误文件名。
- 三平台齐全：Windows（安装版 + 免安装）、macOS、Linux（deb/rpm/tar.gz）。

#### 版本号一致性

| 位置 | 版本 | 证据 |
| --- | --- | --- |
| `mygo.json` | `0.3.0` | `mygo.json:4` |
| `README.md` | `v0.3.0` | `README.md:36-42`、`README.md:111-112`；版本徽章走 GitHub release 动态接口 |
| `docs/index.html` | `v0.3.0` | 行 349（导航徽章）、380（截图标签 `VPN233 0.3.0`）、555（fineprint） |
| Release notes / Release 正文 | `v0.3.0` | `build/release-notes-v03.md:1`；API body 一致 |
| Release tag | `v0.3.0` | API `tagName=v0.3.0` |

五处版本号一致，无偏差。

#### 截图与页面覆盖

- `docs/assets/` 实有 11 张 PNG：`home / proxies / map / connections / profiles / rules / logs / tests / settings / first-run / icon`。
- HTML 引用的图片全部存在，无缺图、无 404 图：
  - `home.png`（行 377、448）、`map.png`（441）、`proxies.png`（454）、`profiles.png`（460）、`connections.png`（466）、`rules.png`（472）、`logs.png`（478）、`settings.png`（484）、`tests.png`（490）、`first-run.png`（496）、`icon.png`（339、639）。
- 测试（tests）页已在界面区展示（行 488-493）。
- 9 个核心页面（home/proxies/map/connections/profiles/rules/logs/tests/settings）全部覆盖；`first-run` 为额外首启说明图。无缺页。

#### 链接、占位文案与语法

- 未发现 `TODO / FIXME / lorem / 占位 / xxx` 等占位文案。
- 未发现指向旧版或不存在资产的链接。
- 可访问性瑕疵：两处品牌图标 `alt=""`（行 339、639），灯箱占位 `<img alt="">`（行 657）。
- 页脚外链：GitHub 仓库、Releases、LICENSE、mihomo、MyGo，URL 格式正常。

#### CNAME 与线上可访问性

- `docs/CNAME` 内容：`vpn.neko233.com`（16 B）。
- `https://vpn.neko233.com` 实测可访问（200），首页与下载区渲染正常；`canonical` / `og:url` 均指向该域名，与 CNAME 一致。

#### 竞品对比（Clash Verge Rev 官网，P2 建议项）

- 本版官网已给运行要求卡片（系统/架构/磁盘/首启联网/权限，行 571-577）与全局 `checksums.txt` 链接。
- 差距：各平台下载行未附单文件 SHA-256；Verge Rev 下载区通常在每个包旁直接展示校验值，便于用户离线核对。属增强项，非阻断问题。

### 问题清单

#### A4-P2-01 标签未包含 CI glob 修复提交，从标签重跑 CI 存在产物匹配风险

- 页面/对象：Release / 仓库 Git
- 严重级：P2
- 现象与证据：标签 `v0.3.0` 指向 `60dc2f92df534c9dc94e46a28ca6d1d207ba4723`；glob 嵌套路径修复提交 `9055292`（`ci: fix release asset globs for nested artifacts`）是其后继提交，不在标签内。标签提交处的工作流仍是扁平 glob `dist/windows-amd64/*.exe`（`git show 60dc2f9:.github/workflows/build.yml`），与 `download-artifact` 的嵌套解包布局不匹配。
- 文件/行号：`.github/workflows/build.yml:85-91`（HEAD 现状）；`git log --oneline --decorate`；`git rev-parse v0.3.0`
- 复现：在标签 `60dc2f9` 检出后触发 release 工作流，旧 glob 匹配不到 `dist/<artifact>/<platform>/` 下的产物，会走 `no installers matched` 分支退出。
- 修复建议：下个版本将标签打在含 glob 修复的提交上；或把 `9055292` 合并/快进到标签基线后重新打标。当前 v0.3.0 已发布资产本身不受影响。

#### A4-P2-02 品牌图标与灯箱图片 `alt` 为空

- 页面/对象：官网
- 严重级：P2
- 现象与证据：导航品牌图标（`docs/index.html:339`）、页脚品牌图标（`docs/index.html:639`）`alt=""`；灯箱占位图（`docs/index.html:657`）`<img alt="">`。
- 复现：查看 HTML 源码对应行；无障碍读屏无法获得图标语义。
- 修复建议：补 `alt="VPN233 图标"` 等描述；装饰性图标可保留空 alt，但品牌标识建议给文本替代。

#### A4-P2-03 下载行未附单文件 SHA-256，仅提供全局 checksums 链接

- 页面/对象：官网 / 下载区
- 严重级：P2
- 现象与证据：`docs/index.html:511-555` 各平台条目只在 fineprint 给了 `checksums.txt` 全局链接（行 555），用户无法在单个包旁直接核对哈希。对比 Clash Verge Rev 官网，通常逐包展示校验值。
- 修复建议：在每个平台行副标题下补对应 SHA-256 前 8-12 位，或链接到 checksums.txt 对应行；属信任度增强。

#### A4-P2-04 Release notes 表述与免安装版并存的事实轻微不一致

- 页面/对象：Release notes / Release 正文
- 严重级：P2
- 现象与证据：`build/release-notes-v03.md:18` 写「Release 只上传 exe/dmg/deb/rpm/tar.gz，并附 checksums.txt」；同文件下载表（行 24）又并列了安装版 `vpn233-setup-0.3.0-amd64.exe` 与免安装 `VPN233.exe`。两类表述口径不一。免安装绿色版与安装版并存是设计意图，官网/README 均已给双入口，资产无问题，仅文案需对齐。
- 文件/行号：`build/release-notes-v03.md:18`、`:24`；README `README.md:36`；官网 `docs/index.html:512,519`
- 修复建议：将第 18 行改为「上传安装包与免安装绿色版，并附 checksums.txt」，去掉「只」字造成的歧义。

### 硬结论

1. **安装包是否含演示数据：不含。** 5 个安装包 + 免安装版内均未发现示例订阅（`profiles.json`）、示例 YAML（`test01.yaml` / `direct.yaml`）、演示设置（`settings.json`）、缓存（`cache.db`）、日志（`core.log` / `crash.log`）；首启源码逻辑为空数据启动，不播种示例 profile。二进制中出现的文件名均为运行时路径常量。
2. **官网下载链接是否齐全：齐全。** Windows 安装版、Windows 免安装、macOS DMG、Linux DEB/RPM/tar.gz 共 6 个条目 + `checksums.txt`，URL 文件名与 Release API 实返资产逐一匹配，HEAD 实测全部 200；三平台无缺类。
3. **Release 是否同时含安装版与免安装版：是。** `vpn233-setup-0.3.0-amd64.exe`（安装版）与 `VPN233.exe`（免安装绿色版）均在 Release 资产中；官网与 README 同时给出两类入口，版本号均为 0.3.0。

### 未决/受限项

- DEB 内层 `data.tar.gz`、RPM 内层 `cpio.gz`、DMG 分区内文件系统未做向下解包枚举（工具限制 + 只读约束）；该结论基于外层清单 + 全量字符串扫描，未发现演示/日志/缓存文件名命中。如需 100% 确认内层 payload 文件名，可在临时目录解包后复核（本次审计未执行）。



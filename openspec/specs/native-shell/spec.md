# native-shell Specification

## Purpose

把 v0.4 的 Vercel 黑白视觉、可拉伸响应式外壳、10 个页面导航和后台进程管理收敛成可验证的 native 契约。

## Requirements

### Requirement: 黑白语义主题与统一 logo

界面 SHALL 使用 `internal/ui/theme.go` 的 Vercel 风格黑白 token；绿、黄、红 MUST 只表达连接/延迟/错误状态。侧栏、托盘与应用图标 SHALL 使用同一个几何 V 标记，页面代码 MUST NOT 直接写十六进制颜色。

#### Scenario: 浅色窗口

- **WHEN** 应用以浅色主题启动
- **THEN** 侧栏和卡片为白/浅灰，主按钮为黑底白字，状态色只出现在状态 pill、图标和进度上

#### Scenario: 深色窗口

- **WHEN** 系统切到深色
- **THEN** 背景为纯黑、卡片为近黑，主按钮为白底黑字，地图同步切换为深色陆地

### Requirement: 响应式布局与最小窗口

主窗口 SHALL 允许自由拉伸，MUST 有 1000×660 的最小尺寸；页面布局 SHALL 按内容区宽度切换列数，内容区 MUST 滚动且不得横向溢出。

#### Scenario: 缩到最小尺寸

- **WHEN** 用户把窗口缩到 1000×660
- **THEN** 首页订阅/当前节点上下堆叠，设置两栏换行，测试卡变为两列，侧栏 10 个入口仍完整可见

#### Scenario: 拉宽窗口

- **WHEN** 用户把窗口拉宽到 1440 以上
- **THEN** 卡片随内容区变宽，按钮与图表不重叠，测试页恢复三列

### Requirement: 后台进程可见且可退出

“进程”页 SHALL 显示 VPN233 与 mihomo 的 PID、内存、运行时长、启动时间和运行状态；MUST 提供结束内核、重启内核、隐藏到托盘、退出 VPN233。结束内核与退出应用 MUST 二次确认。内核安装 MUST 先停止正在运行的 mihomo，避免替换运行中的二进制。

#### Scenario: 内核运行中

- **WHEN** 用户打开进程页
- **THEN** 两行进程都显示运行中、真实 PID 和内存；结束内核弹出确认框

#### Scenario: 退出 VPN233

- **WHEN** 用户确认退出
- **THEN** 应用先停止 mihomo、还原系统代理，再结束自身进程

#### Scenario: 关闭窗口

- **WHEN** 用户点击窗口关闭按钮
- **THEN** 窗口隐藏到托盘，VPN233 与 mihomo 继续运行

#### Scenario: 安装内核时正在运行

- **WHEN** 用户在内核运行时点击“安装 / 更新内核”
- **THEN** 应用先停止 mihomo 并还原系统代理，再下载替换；替换完成后不自动把旧进程留在后台

### Requirement: 已关闭连接保留为真实历史

连接页 SHALL 保留最近 300 条已关闭连接；每条 MUST 包含主机、进程、规则、链路、上下行总量、关闭时间。已关闭连接 MUST 来自内核快照的真实差异，MUST NOT 生成演示或伪造记录。用户 SHALL 能清空全部历史。

#### Scenario: 一条连接结束

- **WHEN** 某条活跃连接在两次 `/connections` 快照之间消失
- **THEN** 它从活跃列表移入已关闭列表，并显示最终流量和关闭时间

#### Scenario: 关闭全部

- **WHEN** 用户关闭全部活跃连接并确认成功
- **THEN** 当前连接立即进入已关闭列表，活跃列表清空

#### Scenario: 历史上限

- **WHEN** 已关闭连接超过 300 条
- **THEN** 只保留最近 300 条，旧记录被丢弃且内存不继续增长

### Requirement: 日志可读且高频输出不拖慢界面

日志页 SHALL 以约 120ms 的批次刷新，最多保留 800 行；单行列表 MUST 单行显示，点击任意行 SHALL 打开完整日志详情并支持复制。日志流 MUST NOT 因每行一次 UI 重建而阻塞内核读取。

#### Scenario: 长日志

- **WHEN** 内核输出超过列表宽度的长行
- **THEN** 列表显示省略后的单行，点击后弹窗显示完整内容

#### Scenario: debug 日志爆发

- **WHEN** 内核每秒输出大量 debug 行
- **THEN** UI 按批次更新，列表上限保持 800 行，滚动和页面切换仍可响应

### Requirement: 开机启动真实生效

“开机启动”开关 SHALL 写入当前平台的登录启动项，而不是只保存设置：Windows 使用当前用户 Run 注册表项，macOS 使用 LaunchAgent，Linux 使用 XDG autostart。写入失败时 MUST 回滚开关并提示错误。

#### Scenario: Windows 开启开机启动

- **WHEN** 用户打开“开机启动”
- **THEN** `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 出现指向当前 VPN233.exe 的 `VPN233` 值

#### Scenario: 关闭开机启动

- **WHEN** 用户关闭“开机启动”
- **THEN** 对应启动项被移除，应用不因自身重启再次写回

### Requirement: 内核异常可见且可恢复

轮询连续失败时，界面 SHALL 显示“内核无响应”或“内核已退出”，而不是继续展示陈旧的连接与速率；下一次成功轮询 MUST 自动清除异常。停止连接时 SHALL 清空实时曲线、活跃连接和速率。

#### Scenario: 内核崩溃

- **WHEN** mihomo 进程意外退出且轮询连续失败
- **THEN** 顶部状态和首页出现异常提示，连接页不再显示旧数据

#### Scenario: 恢复

- **WHEN** 用户重新启动内核且 `/connections` 恢复响应
- **THEN** 异常提示消失，流量与连接重新开始更新

### Requirement: 世界地图是可拖动旋转的地球仪

地图页 SHALL 以正射投影绘制只朝向前方的半球，MUST 支持鼠标左右拖动旋转，经度环绕 ±180°。地图 MUST 使用离线陆地数据，MUST NOT 请求 GeoIP 或在线地图服务。双击 SHALL 将视角复位到当前节点或选中地区；点击右侧地区 SHALL 将视角转到该地区。

#### Scenario: 拖到另一半球

- **WHEN** 用户在地图上按住并向右或向左拖动
- **THEN** 地球连续旋转，原本在背面的陆地和节点可转到正面，不出现平面地图的横向断裂

#### Scenario: 双击复位

- **WHEN** 用户双击地球
- **THEN** 视角回到当前节点；没有当前节点时回到选中地区或默认视角

#### Scenario: 选中地区在背面

- **WHEN** 用户点击右侧列表中的地区
- **THEN** 地球转到该地区经度，选中标记和城市标签可见

### Requirement: 流量曲线连续且随宽度自适应

首页流量图 SHALL 用连续折线绘制上下行采样，MUST NOT 用只支持水平/垂直段的绘制 API 拼接斜线。曲线 SHALL 包含面积渐变、网格、峰值和 `2 分钟前 / 现在` 时间标签；卡片宽度变化时 MUST 重新铺满且不横向溢出。历史最多保留 120 个 1 秒样本。

#### Scenario: 短历史

- **WHEN** 刚连接、只有几个采样点
- **THEN** 曲线铺满图表宽度，不缩在右边缘，也不出现断裂的方框线段

#### Scenario: 完整两分钟

- **WHEN** 历史达到 120 个样本
- **THEN** 图表按 1 秒/点显示最近两分钟，峰值与当前值一致

### Requirement: 侧栏按使用路径排序

侧栏 SHALL 按“首页、订阅、节点、测试、地图、连接、规则、日志、进程、设置”的顺序排列；启动页下拉 MUST 使用同一顺序。订阅 MUST 出现在节点之前，测试 MUST 出现在地图和连接之前。

#### Scenario: 首次打开应用

- **WHEN** 应用启动并显示侧栏
- **THEN** 用户看到的第二个入口是“订阅”，第三个是“节点”，第四个是“测试”

#### Scenario: 从订阅到测试

- **WHEN** 用户导入订阅并选择节点后要检查连通性
- **THEN** 侧栏按 首页 → 订阅 → 节点 → 测试 的路径排列，不需要越过连接、规则等页面

### Requirement: 设置页提供签名客户端更新入口

设置页在 updater 可用时 SHALL 显示当前版本、自动检查更新开关、自动下载安装开关和“检查更新”按钮；MUST NOT 在测试环境因未加载 updater 插件而崩溃。托盘 SHALL 提供“检查更新…”入口。

#### Scenario: 手动检查

- **WHEN** 用户点击设置页的“检查更新”
- **THEN** 打开 native 更新窗口并显示检查结果或新版本说明

#### Scenario: 自动下载

- **WHEN** 用户打开“自动下载安装”且后台发现新版本
- **THEN** 更新在后台下载，下次启动运行新版本，当前界面不被阻塞

### Requirement: TUN 开关不要求手动管理员重启

TUN 开关 SHALL 允许普通权限的 UI 保存并应用；首次实际启动 TUN 时 MAY 弹出一次 Windows UAC 注册隐藏的按需计划任务，之后 MUST 复用该任务以最高令牌启动内核，MUST NOT 要求用户关闭应用并以管理员身份重新打开。取消 UAC 时 SHALL 显示可重试的错误，不得静默失败。

#### Scenario: 首次打开 TUN

- **WHEN** 普通权限用户打开 TUN 并点击连接
- **THEN** Windows 弹出一次系统授权；同意后内核以最高令牌启动，应用 UI 保持普通权限

#### Scenario: 后续连接

- **WHEN** 计划任务已存在，用户再次连接 TUN
- **THEN** 不出现 UAC，内核直接启动

#### Scenario: 取消授权

- **WHEN** 用户在首次 UAC 中点击取消
- **THEN** 本次连接失败并提示系统授权未完成；设置保留，重试可再次请求

### Requirement: TUN 内核随应用退出

TUN 内核 helper SHALL 监控应用父进程与停止标记；应用正常退出、崩溃或切换关闭 TUN 时 MUST 结束 elevated mihomo，不留下后台内核。

#### Scenario: 关闭应用

- **WHEN** TUN 连接中用户退出 VPN233
- **THEN** helper 在数秒内结束 mihomo，进程页再次打开时没有残留内核

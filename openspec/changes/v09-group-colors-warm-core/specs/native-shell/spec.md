# Spec Delta

## MODIFIED Requirements

### Requirement: 黑白语义主题与统一 logo

界面 SHALL 使用黑白骨架 + 6 个功能组色：背景、表面、边框、文字、主按钮来自 `internal/ui/theme.go` 的黑白 token；组色 MUST 由 `groupTone()` 按 Home/Route/Flow/Policy/Diag/System 六组提供，且只用于导航图标、页头竖条、卡片头图标底、选中态、统计图标与图表线。绿、黄、红 MUST 只表达连接/延迟/错误状态，不得兼任组色。侧栏、托盘与应用图标 SHALL 使用同一个几何 V 标记，页面代码 MUST NOT 直接写十六进制颜色。

#### Scenario: 浅色窗口

- **WHEN** 应用以浅色主题启动
- **THEN** 侧栏和卡片为白/浅灰，主按钮为黑底白字，导航图标与卡片头按功能组着色，状态色只出现在状态 pill、图标和进度上

#### Scenario: 深色窗口

- **WHEN** 系统切到深色
- **THEN** 背景为纯黑、卡片为近黑，主按钮为白底黑字，组色切换为高亮变体且对比度不低于 4.5:1，地图同步切换为深色陆地

#### Scenario: 页面内硬编码颜色

- **WHEN** 页面代码出现 `ui.Hex("#...")` 或自造组色
- **THEN** 视为违规，必须改为 `groupTone()` 或 `theme.go` 的语义 token

## ADDED Requirements

### Requirement: 内核随应用常驻且接管可分离

应用 SHALL 在启动时按 `settings.coreAutostart` 暖启动 mihomo；暖启动 MUST NOT 启用系统代理或 TUN，也 MUST NOT 修改用户已保存的接管设置。暖启动失败 MUST 只记录错误供页面展示，不得每次启动弹 Toast。用户点击「断开」时 SHALL 只取消系统代理与 TUN，内核 MUST 保持运行；停内核只能通过进程页「结束内核」、删除当前订阅或退出应用触发。

#### Scenario: 打开应用未接管

- **WHEN** 用户启动应用，`coreAutostart` 为开，系统代理与 TUN 都为关
- **THEN** mihomo 在后台运行，节点、规则、日志可读，系统代理保持关闭，首页状态显示“内核就绪”

#### Scenario: 打开应用已接管

- **WHEN** 用户此前开启系统代理并重启应用
- **THEN** 应用启动内核后恢复系统代理，状态显示“代理中”

#### Scenario: 点击断开

- **WHEN** 已接管状态下点击「断开」
- **THEN** 系统代理关闭、TUN 关闭，内核继续运行，节点页仍有数据

### Requirement: 节点页只做选择

节点页 MUST NOT 提供连接/断开/启动内核等动作；点击节点 SHALL 立即切换该策略组出口并持久化。主选择组当前节点为空时，应用 SHALL 自动选中第一个真实节点（跳过 DIRECT、REJECT、REJECT-DROP、PASS、COMPATIBLE），且同一组只自动尝试一次，重连后允许重试。

#### Scenario: 首次载入订阅

- **WHEN** 内核就绪、订阅包含 `Proxy(select)` 组且当前为空
- **THEN** 应用自动选中组内第一个真实节点，节点卡显示“当前”，首页当前节点同步为该节点

#### Scenario: 节点页寻找连接按钮

- **WHEN** 用户停留在节点页查看顶栏
- **THEN** 只看到状态 pill，没有任何连接/断开按钮

#### Scenario: 自动选择失败

- **WHEN** 自动切换 API 调用失败
- **THEN** 不再重复调用，界面保持“未选择”，用户可手动点选

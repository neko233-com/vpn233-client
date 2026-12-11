# Spec Delta

## MODIFIED Requirements

### Requirement: 主题只使用统一 token

界面的背景、表面、边框、文字、强调色、状态色 SHALL 来自 internal/ui/theme.go；页面代码 MUST NOT 直接写十六进制颜色。页面不再按六个功能组着色：组色接口 SHALL 退化为强调色、图表色、中性色三类，groupTone() 保持为唯一入口。

#### Scenario: 一屏颜色数量

- WHEN 打开首页或节点页
- THEN 除黑白灰骨架外，强调色、图表色与状态色合计不超过四种色相，协议标签与动作按钮不为每种类型单独上色

#### Scenario: 文字层级

- WHEN 查看任意页面
- THEN 正文不小于 11、卡片标题不小于 14、页面标题不小于 22，说明文字与正文对比度足够

### Requirement: 状态色只表达状态

延迟、额度、连通性、VPN 状态 SHALL 使用成功/提醒/危险三色，并同时给出文字或数字；协议、策略组类型、日志级别中的普通信息 SHALL 使用中性色。

#### Scenario: 协议标签

- WHEN 节点列表同时出现 SS、VMess、VLESS、Trojan
- THEN 它们的标签颜色一致，只有文字不同

## ADDED Requirements

### Requirement: VPN 开关常驻可见

顶栏 SHALL 始终显示 VPN 状态和可点击开关，用户无需滚动即可开启或关闭；首页第一张卡片 SHALL 提供同一状态的大号开关。两处操作 SHALL 调用同一个 Takeover() 路径。

#### Scenario: 首页首屏

- WHEN 用户在 1000×660 或更大的窗口打开首页
- THEN 不滚动就能看到并点击 VPN 开关

#### Scenario: 其它页面

- WHEN 用户在节点、订阅、设置等任意页面
- THEN 顶栏的 VPN 开关始终可见且可用

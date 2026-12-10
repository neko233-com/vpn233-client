# Spec Delta

## MODIFIED Requirements

### Requirement: 主题只使用统一 token

界面的背景、表面、边框、文字、组色 MUST 来自 `internal/ui/theme.go` 的色表；页面代码 MUST NOT 直接写十六进制颜色。主题 SHALL 跟随系统明暗：浅色使用柔和中性灰背景与白色卡片、系统蓝 `Accent`，深色使用中性深灰与提亮的同组色相。语义组色为 11 组（Home/Route/Node/Test/Map/Flow/Traffic/Policy/Diag/Process/System），每组通过 `groupTone(c, group)` 获取 `Base`/`Soft`/`On`。协议标签 `protocolTone()`、策略组 `kindTone()`、额度条 `usageTone()` MUST 使用各自独立的色相。地图颜色由 `mapColors(c)` 提供并跟随明暗主题。主 CTA 使用 `Accent`。

#### Scenario: 切换深浅主题

- **WHEN** 用户切换系统深浅外观
- **THEN** 窗口背景、卡片、侧栏、文字、十个页面的组色与地图一起切换，且没有页面残留另一套主题的颜色

#### Scenario: 新增页面检查

- **WHEN** 代码审查发现页面内出现 `ui.Hex("#...")`，或绕过 `groupTone()` 自配组色
- **THEN** 视为设计系统违规，必须改为 token 调用

#### Scenario: 上传下载配色

- **WHEN** 首页曲线、统计 tile、连接页流量同时出现
- **THEN** 下载统一为 Flow 青、上传统一为 Policy 紫，图例与曲线颜色一致

#### Scenario: 十个页面各有身份色

- **WHEN** 用户依次打开十个页面
- **THEN** 每个页面的页头竖条、选中导航项、卡片头图标底使用该页自己的组色，相邻页面不重复同一色相
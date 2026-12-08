# Spec Delta

## MODIFIED Requirements

### Requirement: 主题只使用统一 token

界面的背景、表面、边框、文字、组色、危险/警告/成功色 SHALL 来自 `internal/ui/theme.go`；页面代码 MUST NOT 直接写十六进制颜色。组色 MUST 通过 `groupTone(c, group)` 获取，包含 `Base`（图标/线条/选中底）、`Soft`（16% 同色底）、`On`（Base 上的文字）三个值。图表系列色 MUST 使用 `trafficTones()`：下载 Flow、上传 Policy，图例与曲线颜色一致。

#### Scenario: 切换深浅主题

- **WHEN** 用户切换系统深浅外观
- **THEN** 侧边栏、卡片、文字、按钮、组色、地图与状态 pill 一起切换，且没有页面残留另一套主题的颜色

#### Scenario: 新增页面检查

- **WHEN** 代码审查发现页面内出现 `ui.Hex("#...")`，或出现第 7 个组色相
- **THEN** 视为设计系统违规，必须改为 `groupTone()` 或复用既有组

#### Scenario: 上传下载配色

- **WHEN** 首页曲线、统计 tile、连接页流量同时出现
- **THEN** 下载统一为 Flow 青、上传统一为 Policy 紫，不得使用 Warning 表示上传

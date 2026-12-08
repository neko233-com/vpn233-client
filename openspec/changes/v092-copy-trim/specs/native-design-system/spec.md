# Spec Delta

## ADDED Requirements

### Requirement: 界面不承载解释性文案

界面 SHALL 只显示标题、字段名、数值、状态值与单行空态；MUST NOT 出现解释用途、交互方式或内部写盘位置的副标题与说明段。卡片头 MUST 只包含图标与标题。

#### Scenario: 首页卡片

- **WHEN** 首页渲染“网络接管”“代理模式”“流量统计”卡片
- **THEN** 每张卡片头只有图标与标题，没有第二行小字

#### Scenario: 设置项

- **WHEN** 设置页渲染开关行
- **THEN** 每行只有名称与控件，说明文字不出现

#### Scenario: 卡片头状态 pill

- **WHEN** 列宽不足以同时容纳标题与状态 pill
- **THEN** 卡片头不放置状态 pill，接管状态只在顶栏显示，不出现“已…”这类截断

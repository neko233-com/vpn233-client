# Spec Delta

## ADDED Requirements

### Requirement: 更新检查间隔为十分钟

开启自动检查更新后，后台检查间隔 SHALL 为 10 分钟，而不是 MyGo 默认的 24 小时。

#### Scenario: 自动检查开启

- WHEN 应用保持运行且自动检查更新开启
- THEN 后台每 10 分钟检查一次新版本

#### Scenario: 手动检查

- WHEN 用户点击设置页「检查更新」
- THEN 立即检查，与自动间隔无关

# Spec Delta

## ADDED Requirements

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

## ADDED Requirements

### Requirement: TUN 内核随应用退出

TUN 内核 helper SHALL 监控应用父进程与停止标记；应用正常退出、崩溃或切换关闭 TUN 时 MUST 结束 elevated mihomo，不留下后台内核。

#### Scenario: 关闭应用

- **WHEN** TUN 连接中用户退出 VPN233
- **THEN** helper 在数秒内结束 mihomo，进程页再次打开时没有残留内核

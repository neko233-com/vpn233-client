# Spec Delta

## MODIFIED Requirements

### Requirement: 常驻时的轮询开销

应用 SHALL 在窗口可见时按 1 秒拉取连接、2 秒拉取代理组；窗口隐藏到托盘后 MUST 降为 5 秒与 10 秒，并在窗口重新显示后立即恢复。降频不得影响代理本身。

#### Scenario: 隐藏到托盘

- **WHEN** 用户点击关闭按钮且托盘存在
- **THEN** 窗口隐藏，轮询周期变为 5s / 10s，代理继续工作

#### Scenario: 重新显示

- **WHEN** 用户从托盘点击「显示 VPN233」
- **THEN** 轮询恢复到 1s / 2s

## ADDED Requirements

### Requirement: 接管方式失败时保证有出口

TUN 启动失败时，应用 MUST 关闭 TUN、启用系统代理并重启内核，同时提示用户；MUST NOT 停留在「已要求 TUN 但没有可用代理」的状态。

#### Scenario: 计划任务指向其它路径

- **WHEN** 从非安装目录启动且 TUN 计划任务指向别处
- **THEN** 内核以系统代理方式启动，`--cli state` 显示 systemProxy=true、tun=false，外部站点可访问

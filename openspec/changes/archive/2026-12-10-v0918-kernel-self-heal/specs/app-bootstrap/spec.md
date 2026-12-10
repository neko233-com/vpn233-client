# Spec Delta

## ADDED Requirements

### Requirement: 内核启动自愈

应用 SHALL 在每次启动内核前结束上一次运行残留的提权 helper 并清理其状态文件，避免旧父 PID 导致新内核被立刻结束。活动远程订阅没有真实节点时，应用 SHALL 先刷新订阅再写运行时配置。订阅更新完成后，若活动订阅已更新、内核未运行且 `coreAutostart` 开启，应用 SHALL 自动拉起内核。

#### Scenario: 旧父 PID 不再杀掉新内核

- **WHEN** 上一次运行留下的 `tun.parent` 指向已退出进程，应用随后启动内核
- **THEN** 启动前结束旧 helper 并清除 `tun.parent/tun.stop/tun.pid`，新内核不再被旧 helper 判定父进程死亡而结束

#### Scenario: 空订阅先刷新再启动

- **WHEN** 活动远程订阅缓存为空节点，应用启动内核
- **THEN** 应用先用内核 UA 重新拉取订阅，拿到节点后才写 `profiles/runtime.yaml` 并启动内核；刷新后仍无节点时返回明确错误

#### Scenario: 订阅更新后内核自愈

- **WHEN** 活动订阅更新完成，内核未运行，且 `coreAutostart` 为真
- **THEN** 应用自动启动内核并加载更新后的配置，用户无需手动重启应用

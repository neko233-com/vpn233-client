# Spec Delta

## ADDED Requirements

### Requirement: 键盘快捷导航

应用 SHALL 提供全局快捷键 `Ctrl+1` 至 `Ctrl+0` 切换首页、订阅、节点、测试、地图、连接、流量、规则、日志、设置十个页面，并提供 `Ctrl+P` 切换到进程页。快捷键 SHALL 在任何页面生效。

#### Scenario: 键盘切换页面

- **WHEN** 用户按下 `Ctrl+3`
- **THEN** 界面立即切换到节点页，无需鼠标点击侧栏

#### Scenario: 进程页快捷入口

- **WHEN** 用户按下 `Ctrl+P`
- **THEN** 界面切换到进程页

## MODIFIED Requirements

### Requirement: 内核启动自愈

应用 SHALL 在每次启动内核前清理上一次运行残留的提权 helper 状态，且该清理 SHALL 仅在确实存在旧状态文件时执行任务结束操作；干净启动 MUST NOT 产生额外的 schtasks 往返。活动远程订阅没有真实节点时 SHALL 先刷新再写运行时配置；订阅更新后内核未运行且开启自启时 SHALL 自动拉起。多系列图表色板 SHALL 按明暗主题缓存，避免每次绘制重复构造颜色切片。

#### Scenario: 旧父 PID 不再杀掉新内核

- **WHEN** 上一次运行留下的 `tun.parent` 指向已退出进程，应用随后启动内核
- **THEN** 启动前结束旧 helper 并清除 `tun.parent/tun.stop/tun.pid`，新内核不再被旧 helper 判定父进程死亡而结束

#### Scenario: 空订阅先刷新再启动

- **WHEN** 活动远程订阅缓存为空节点，应用启动内核
- **THEN** 应用先用内核 UA 重新拉取订阅，拿到节点后才写 `profiles/runtime.yaml` 并启动内核；刷新后仍无节点时返回明确错误

#### Scenario: 订阅更新后内核自愈

- **WHEN** 活动订阅更新完成，内核未运行，且 `coreAutostart` 为真
- **THEN** 应用自动启动内核并加载更新后的配置，用户无需手动重启应用

#### Scenario: 干净启动不结束任务

- **WHEN** 数据目录中不存在 `tun.parent`、`tun.stop`、`tun.pid`，应用启动内核
- **THEN** 不调用 `schtasks /End`，直接启动内核

#### Scenario: 排行页复用色板

- **WHEN** 连接或流量排行页连续重绘
- **THEN** 系列色板来自缓存，不为每个单元格重新构造颜色切片
# Spec Delta

## ADDED Requirements

### Requirement: 内核安装与订阅更新串行化

同一时刻 MUST 最多执行一个内核安装或一个订阅更新任务；内核安装 SHALL 先停止 mihomo、关闭系统代理并停止轮询，再替换二进制。订阅更新 SHALL 尊重每个订阅的 `autoUpdate` 与 `intervalHours`，并串行写入 `profiles.json`，不得在下载期间持有可写指针或覆盖用户的其它订阅。

#### Scenario: 内核运行时安装

- **WHEN** 用户在内核运行中触发安装/更新
- **THEN** 应用先停止内核并还原系统代理，再开始下载；不会出现旧进程占用二进制

#### Scenario: 自动更新到期

- **WHEN** 某个订阅到期且 `autoUpdate` 为 true
- **THEN** 只更新该订阅，未到期或关闭自动更新的订阅不发起请求

#### Scenario: 更新期间再次点击

- **WHEN** 同一订阅正在更新，用户再次点击更新
- **THEN** 第二次请求被忽略，不会并发写同一份配置

## MODIFIED Requirements

### Requirement: 首次启动不包含演示内容

在数据目录为空时首次启动，系统 SHALL 只创建默认设置与空订阅存储；MUST NOT 创建任何订阅、节点、流量、到期时间、活动订阅或伪造的连接记录。应用升级或重新启动 SHALL 保留已有设置与订阅，不得用默认值覆盖。

#### Scenario: 全新数据目录启动

- **WHEN** 用户在没有 `settings.json` 和 `profiles/` 的新机器上首次启动
- **THEN** 订阅列表为空，`activeProfile` 为空，首页、节点、地图、连接页显示空状态而不是示例数据

#### Scenario: 安装包内容检查

- **WHEN** 检查 Windows 安装包或免安装程序的内容
- **THEN** 其中只包含程序、图标与运行所需资源，不包含 `profiles/*.yaml`、`profiles.json`、`settings.json` 或截图用演示配置

#### Scenario: 升级后保留数据

- **WHEN** 用户已有订阅并安装 v0.5
- **THEN** 原订阅、活动订阅、端口、日志级别和启动页设置保持不变

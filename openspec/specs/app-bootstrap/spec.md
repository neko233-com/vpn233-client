# app-bootstrap Specification

## Purpose

定义 VPN233 首次安装与空数据目录下的行为边界，确保用户打开的是一个干净、可操作的客户端，而不是带演示订阅的样品。

## Requirements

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

### Requirement: 空状态可直接开始

没有订阅时，首页、订阅页、节点页和地图页 SHALL 显示说明文字与至少一个可执行入口；用户 MUST 能从空状态直接打开“添加订阅”或“导入文件”。

#### Scenario: 从空首页添加订阅

- **WHEN** 用户在空首页点击“添加订阅”
- **THEN** 打开添加订阅对话框，输入合法 Clash/Mihomo 订阅后订阅出现在列表中

#### Scenario: 空节点页引导

- **WHEN** 用户在没有订阅时打开节点页
- **THEN** 页面说明连接后会出现策略组，并提供前往订阅页的入口

### Requirement: 升级不清理用户数据

应用升级或重新启动 SHALL 保留已有 `settings.json`、`profiles.json` 与订阅 YAML；只有数据目录确实为空时才适用首次启动契约。

#### Scenario: 覆盖安装后保留订阅

- **WHEN** 用户已有订阅并安装新版本
- **THEN** 原订阅、活动订阅、端口和启动页设置保持不变

### Requirement: 默认设置可预测

新安装的默认设置 SHALL 使用混合端口 7890、控制器端口 9097、规则模式、info 日志、首页启动，并生成随机控制器密钥；非法或缺失字段 MUST 回退到这些默认值。

#### Scenario: 损坏的设置文件

- **WHEN** `settings.json` 含非法端口、未知模式或未知启动页
- **THEN** 应用以默认值启动，不崩溃，也不把非法值写回为有效配置

### Requirement: 内核下载由用户动作触发

首次启动 MUST NOT 自动下载 mihomo 内核；安装包 SHALL 内置当前平台固定版本的内核，首次启动只做本地复制。只有用户连接、安装内核或显式触发相关操作时才允许联网下载；内置内核缺失或复制失败时，连接动作 SHALL 自动下载并继续启动，不得要求用户先到设置页手动安装。

#### Scenario: 只打开首页

- **WHEN** 用户首次打开应用但不连接、不点击安装内核
- **THEN** 应用不发起 mihomo 下载请求，内置内核已释放到数据目录，首页可直接连接

#### Scenario: 安装包无内置内核

- **WHEN** 构建缺少 `resources/<platform>/mihomo` 且用户点击连接
- **THEN** 应用自动下载固定版本内核，下载完成后继续本次启动，不弹出“请到设置里安装”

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

### Requirement: 首次启动释放内置内核

应用 SHALL 在开始接受连接前，把安装目录中的内置 mihomo 复制到数据目录 `core/mihomo.exe`；目标文件大小与内置文件相同 SHALL 跳过复制。用户显式配置 `settings.CorePath` 时 MUST NOT 覆盖该自定义路径。

#### Scenario: 全新安装后直接连接

- **WHEN** 用户安装 v0.8 后首次启动并点击连接
- **THEN** 数据目录已有可执行的 mihomo，连接不再依赖网络下载或设置页操作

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

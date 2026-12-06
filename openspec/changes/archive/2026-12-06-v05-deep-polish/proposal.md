# v0.5 deep polish

## Why

v0.4 的页面已经齐全，但连接页把“已关闭”做成空壳，日志长行被截断且高频刷新会反复重建界面，开机启动只保存一个布尔值，内核异常时页面仍显示旧数据。用户要的是 Clash Verge 级可用度：所有入口都有真实数据，稳定优先，空闲时不浪费 CPU 和内存。

## What Changes

- 连接页保留真实已关闭连接：每秒对比快照，记录关闭时间与最终流量，最多 300 条；支持清空历史。
- 日志改为批量刷新（约 120ms 一批），最多 800 行；长日志单行省略，点击打开完整详情并可复制。
- 开机启动真正写入系统启动项：Windows 注册表、macOS LaunchAgent、Linux XDG autostart；失败时回滚开关并提示。
- 内核健康状态：轮询失败累计后显示“内核无响应/已退出”，恢复后自动清除；停止连接时清空实时曲线和旧连接。
- 安装内核先同步停止内核与系统代理，避免替换运行中的二进制；配置更新串行化，尊重每个订阅的自动更新开关与间隔。
- 去掉“已关闭暂不保留”“仅用于预览”等空壳文案；地图改为说明真实匹配方式，保留空态但不伪造数据。
- 不新增演示订阅、假节点或假流量。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `native-shell`: 连接历史、日志详情、开机启动、内核健康状态、空态文案与性能约束。
- `app-bootstrap`: 内核安装/更新与订阅更新的串行化和失败恢复。

## Impact

- 代码：`internal/app/app.go`、新增 `internal/app/connections.go` / `logs.go`；`internal/ui/connections.go`、`logs.go`、`ui.go`、`settings.go`、`dashboard.go`；新增 `internal/startup`；`internal/profile/profile.go`。
- 不改订阅 YAML 格式，不改 mihomo 版本，不改现有 10 页导航。
- 新增单元测试覆盖关闭连接合并、上限和日志批量上限。

# Design

## 连接历史

- `internal/app/connections.go` 定义 `ClosedConnection` 和纯函数 `mergeClosed(prev, next, now)`。
- 每秒成功拿到 `/connections` 后，用上一个 `connPrev` 与当前快照做 ID 差集；消失的 ID 写入已关闭历史。
- 历史按追加顺序保存，读取时倒序；上限 300，使用 `copy` 截断，避免无限增长。
- 停止内核、关闭全部连接、内核崩溃时也把当前活跃连接归档，不等下一次轮询。
- 历史只存在内存，不写磁盘；重启应用后从空开始，避免把过期连接伪装成持久数据。

## 日志批量

- 建立 `logCh`（容量 2048）和 120ms ticker；内核与 API 日志先入队，再批量 `Post` 到主线程。
- 队列满时丢弃新行并累加 `DroppedLogs`，不让日志读取阻塞内核。
- 主线程 `appendLogBatch` 最多保留 800 行；UI 列表单行显示，点击打开详情。
- 日志详情使用 `Modal` + `Scroll`，支持复制完整消息。

## 开机启动

- 新包 `internal/startup`，按 build tag 分平台实现。
- Windows：`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `VPN233` 字符串值，路径加引号。
- macOS：`~/Library/LaunchAgents/com.neko233.vpn233.plist`，关闭时删除。
- Linux：`$XDG_CONFIG_HOME/autostart/vpn233.desktop`，关闭时删除。
- 应用只根据开关写入/删除启动项；写入失败回滚设置并通知。

## 生命周期与性能

- `InstallCore` 自己同步停内核（不再调用异步 `Stop`），安装期间 `Busy` 阻止启动/重启。
- 轮询失败累计 `PollFailures`，达到 3 次显示 `CoreError`；成功一次清零。
- `Stop`/`Start`/`Restart` 重置曲线、活跃连接、速率和关闭历史相关计数，避免旧数据。
- `profile.Store.Update` 下载时只持有副本，下载完成后再加锁写回，消除数据竞争。
- 自动更新按订阅的 `AutoUpdate` 与 `IntervalHours` 判断，所有更新经 `updateMu` 串行。

## 取舍

- 已关闭连接不持久化，换取零磁盘 IO 和简单一致性。
- 日志丢新行而不是阻塞内核；上限与丢弃计数保证可观测。
- 开机启动只写当前用户级启动项，不请求管理员权限；TUN 仍单独需要管理员。

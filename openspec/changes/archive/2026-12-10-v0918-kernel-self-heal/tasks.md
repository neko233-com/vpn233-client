# Tasks — v0918-kernel-self-heal

- [x] `core.Manager.ClearStaleTunState()`：Windows 结束 helper 任务并删除 tun.parent / tun.stop / tun.pid，非 Windows 空实现
- [x] `bootCore` 在每次启动内核前调用 `ClearStaleTunState()`
- [x] `profile.HasNodes()` 判断订阅是否含真实节点（proxies 列表或 proxy-providers），补单元测试
- [x] `bootCore` 发现空远程订阅时先刷新，仍为空则返回明确错误，不写坏配置
- [x] 订阅更新后内核未运行且 `coreAutostart` 为真时自动 `Start()`
- [x] `gofmt -w .`、`go test ./...`、`go tool mygo vet .` 全绿
- [x] 发版 0.9.18

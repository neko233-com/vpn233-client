# Tasks — v095-coexist

- [x] 保留端口表（7890/7891/7897/9090/9097/5335/5353），bootCore 内归一为 7770/7771
- [x] `foreignTunAdapter()` 扫描系统网卡，SetTun 提醒「两者只能生效一个」
- [x] 流量统计标签按连接缓存 + 关闭回收
- [x] 单测 `TestReservedPortSkipsOtherClientsDefaults`
- [x] `go test ./...`、`go tool mygo vet .` 全绿
- [x] 发版 0.9.5 并静默安装验证

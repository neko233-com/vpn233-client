# Tasks — v0919-apple-theme-ux

- [x] 重写 `internal/ui/theme.go`：11 组语义色、苹果系统色板、跟随系统明暗、Radius 11、协议/策略组独立色、地图色板更新
- [x] 缓存 `seriesPalette()`，消除排行页每帧 11 个颜色的分配
- [x] 共享组件放大：card / cardHeader / pill / segmented / statTile / progressBar
- [x] 侧栏与顶栏：导航项加高、图标底加大、标题字号提升、异常横幅圆角化
- [x] 按页语义换色：节点=Node、测试=Test、地图=Map、进程=Process、连接链路=Node
- [x] 新增 Ctrl+1~0 与 Ctrl+P 全局快捷键
- [x] `ClearStaleTunState()` 仅在存在旧 helper 状态文件时结束任务，干净启动跳过 schtasks
- [x] 重写 `DESIGN.md` v0.5，同步官网/README/changelog 版本到 0.9.19
- [x] `gofmt -w .`、`go test ./...`、`go tool mygo vet .` 全绿
- [x] 发版 0.9.19 并升级本机
# Tasks — v099-map-takeover

- [x] `globeGeometry()` 统一球体几何，绘制与命中检测共用
- [x] `mapMarkerAt()` 正交投影命中检测，只认近半球，17pt 容差
- [x] 地球：hover 高亮 + 城市名 + 手型光标；点击选中地区并转视角；拖动后不误触发选中
- [x] 节点分布排序 `sortMapClusters()`：默认 / 延迟 / 地区 / 节点数
- [x] `internal/interop`：识别、结束 Clash Verge（core 先行），等待 TUN 网卡消失
- [x] TUN helper 在启动核之前 reclaim，结果写回 `clash-verge.replaced`
- [x] 设置项 `replaceClashVerge` + 设置页开关「接管时退出 Clash Verge」
- [x] 新装默认 `launchAtLogin: true`，启动时自愈登录项
- [x] 单测：命中检测、近半球过滤、四种排序、登录项默认、Verge 进程匹配
- [x] `go test ./...`、`go vet ./...`、`go tool mygo vet .` 全绿
- [x] 发版 0.9.9 并静默安装验证

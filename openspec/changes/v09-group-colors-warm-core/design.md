# 组色与暖内核设计

## 颜色

六个组，同一明度带、低饱和，像有色墨水而不是仪表盘彩虹。

| 组 | 页面 | 浅色 Base | 深色 Base |
| --- | --- | --- | --- |
| Home | 首页 | `#3D5678` | `#ADC7E6` |
| Route | 订阅、节点、测试、地图 | `#3E56A0` | `#9CB3E8` |
| Flow | 连接 | `#0F6F66` | `#5FD0BC` |
| Policy | 规则 | `#5F4AAE` | `#B3A2F0` |
| Diag | 日志、进程 | `#8C3F5E` | `#DE9FBA` |
| System | 设置、网络接管 | `#4B5A75` | `#B7C2D4` |

- `Base` 用于图标、页头 3px 竖条、图表线、选中 pill 底；`Soft` 为 16% 同色底；`On` 为 Base 底上的文字（浅色主题白、深色主题黑）。
- 组色不进入正文、卡片标题、表格文字；超过 6 个色相视为反模式。
- 对比度：浅色 Base 对白底 6.1–7.0:1，深色 Base 对 `#0A0A0A` 8.0–9.6:1，满足小字号图标与 pill。
- 地图保持独立灰阶调色板（`mapColors()`），数据面不参与组色叙事。

## 内核常驻

- 新设置 `coreAutostart`（默认 true）。启动时若有 active profile：
  - 用户已开系统代理或 TUN → `Start()`（沿用接管）；
  - 否则 `WarmCore()`：以 `SystemProxy=false`、`Tun=false` 的副本启动内核，只提供 API 数据。
- 暖启动失败不弹 Toast，只写 `LastError`，由节点页空态展示，避免每次开机弹窗。
- `Disconnect()`：关系统代理；若 TUN 处于开启状态则写回 `tun=false` 并 `SetNetwork()` 重启内核；内核本身不退出。
- `Stop()` 仍表示停内核，只由进程页「结束内核」、删除当前订阅、退出应用触发。

## 节点选择

- 节点页不再渲染顶栏主按钮与动作，点卡即 `SelectNode`。
- 轮询策略组时，若主选择组 `Now` 为空，取第一个非 `DIRECT/REJECT/REJECT-DROP/PASS/COMPATIBLE` 的节点切换一次；每个组只尝试一次（`autoPicked`），避免失败后每秒重试。
- 组类型不是 `Selector`（URLTest/Fallback）时不干预，由内核自动选。

## 风险

- 7890 端口被其他客户端占用时暖启动会失败：只记录 `LastError`，不阻断界面。
- 内核常驻会多占约 60 MB 内存；设置里可关闭 `coreAutostart`。
- 自动选择只在 `Now` 为空时发生，不会覆盖用户此前选中的节点（`store-selected` 持久化）。

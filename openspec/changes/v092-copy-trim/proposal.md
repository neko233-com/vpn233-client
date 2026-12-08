# v0.9.2 文案收敛与运行时配置清理

## Why

10 个页面里每个卡片、每个设置项、每个空态都挂了一行解释性小字（“哪些流量会经过 VPN233”“流量怎么选路”“写入 Windows / macOS / Linux 的系统代理”…）。这些文字重复了标题已经说明的信息，把界面做得像说明文档，也让眼球无法直接落到数据上。同时“网络接管”卡右上角的状态 pill 在窄列里被压成“已…”，属未处理干净的截断。

另有一处真问题：Clash Verge 的订阅原文带 `dns.listen: 127.0.0.1:5335`，应用原样写进 `runtime.yaml`。当本机 verge-mihomo 仍在运行时，两边抢同一个端口，日志持续出现 DNS bind 失败。

## What Changes

- 页面副标题、卡片头副标题、设置项说明、空态第二行、地图与进程页说明段全部移除；标题即全部信息。
- 统计块与快捷入口只保留名称与数值；流量图右上角量级标注改为“峰值 x”，避免孤立数字。
- 订阅页去掉“按订阅间隔自动更新 / 自动更新已关闭”状态 pill，开关本身已表达状态。
- “网络接管”卡移除被挤压的状态 pill；接管状态只在顶栏出现。
- 运行时配置生成时删除 `dns.listen`：应用不对外提供 DNS 服务，也不与其它客户端抢端口。
- 官网同步 9 张 1440×980 新界面截图与首页 alt 文案。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `native-design-system`：文案层级收紧，只允许标题、字段名、数值、空态单行。
- `core-runtime-config`：覆写规则新增“移除 dns.listen”。

## Impact

- 代码：`internal/ui/*` 文案与少量布局、`internal/core/config.go`。
- 数据：不改订阅原文，只影响 `profiles/runtime.yaml`。
- 官网：`docs/index.html` 与 `docs/assets/*.png`。

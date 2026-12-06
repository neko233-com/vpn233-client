# v0.4 native shell

## Why

v0.3 的蓝色强调色、圆角和 pastel 统计块已经偏离产品气质；窗口缩到最小时首页、设置和进程页也会挤。用户还要求能在客户端里看到 VPN233 / mihomo 两个后台进程，并能结束内核或退出应用。

## What Changes

- 主题改为 Vercel 风格的黑白中性色；绿/黄/红只表达状态。
- 新 logo：黑色圆角方块 + 白色几何 V；侧栏、托盘、应用图标统一。
- 窗口最小 1000×660；页面按内容宽度 1/2/3 列切换。
- 新增“进程”页：PID、内存、运行时长、启动时间、运行环境；支持结束内核、重启内核、隐藏到托盘、退出 VPN233。
- 测试页 3→2→1 列，订阅 2→1 列，设置两列可换行；地图按明暗主题切换。

## Impact

- Affected specs: `native-shell`, `service-probe`, `release-distribution`
- Affected code: `internal/ui/theme.go`, `widgets.go`, `ui.go`, `layout.go`, `processes.go`, `dashboard.go`, `settings.go`, `testing.go`, `profiles.go`, `worldmap.go`; `internal/core/manager.go`; `internal/proc`; `main.go`; `resources/icon.png`

# v0.8 bundled core and TUN elevation

## Why

全新安装后内核仍要从 GitHub 下载；网络受限时首页直接报“内核没有响应”。TUN 开关还要求用户关闭应用、右键以管理员身份重开，和 Clash Verge 的开箱即用体验不一致。

## What Changes

- 安装包内置固定版本 mihomo：Windows、macOS、Linux 构建各自把对应内核放进 `resources/<platform>/`，构建产物与安装包直接携带。
- 首次启动把内置内核释放到 `%APPDATA%\VPN233\core\mihomo.exe`；内置内核缺失时，首次连接自动下载，不再要求用户去设置页手动安装。
- TUN 首次启动注册一个隐藏的按需计划任务 `VPN233Core`，以当前用户的最高令牌运行独立内核 helper；应用本身保持普通权限，后续连接不再要求管理员重启或重复 UAC。
- TUN 内核 helper 只从安装目录读取受保护的内核，配置文件走数据目录；应用退出或崩溃时 helper 自动结束内核。
- 卸载时删除计划任务；发布产物增加内核体积，但不增加演示数据或订阅。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `app-bootstrap`: 首次启动内置内核释放与自动下载兜底。
- `native-shell`: TUN 开关不再要求手动管理员重开，改为一次性系统授权。
- `release-distribution`: 安装包内置 mihomo，构建/CI 统一 staged core。

## Impact

- `internal/core/manager.go`、`tun_windows.go`、`tunhelper_windows.go`：内置内核复制、TUN 任务、helper。
- `internal/app/app.go`、`internal/ui/settings.go`、`internal/ui/dashboard.go`：自动准备内核、TUN 开关文案。
- `main.go`：特权 helper 入口、资源路径。
- `scripts/fetch-core.ps1`、`Taskfile.yml`、`.github/workflows/build.yml`：构建时 staging 内核。
- `installer/windows.nsh`：卸载清理计划任务。

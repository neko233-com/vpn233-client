# v0.7 updater and navigation

## Why

Windows 安装包当前只能装到 `%LOCALAPPDATA%\Programs\VPN233`，不符合用户指定的默认目录 `C:\VPN\VPN233`。客户端也没有签名自动更新能力，发布新版本后用户只能手动下载安装包。侧栏顺序仍按实现顺序排列，订阅被放在连接之后，不符合“先导入订阅、再选节点、再测试”的使用路径。

## What Changes

- Windows NSIS 安装包在全新安装时默认 `C:\VPN\VPN233`；已有安装保留注册表记录的目录，不移动用户文件。
- 接入 MyGo native updater：启动后后台检查签名更新，设置页提供手动检查、自动检查、自动下载安装和发布页入口。
- 更新源使用 GitHub Release 的 `update-windows-amd64.json` 与签名归档；CI 保存并使用 `MYGO_UPDATER_PRIVATE_KEY`，Release 上传清单和归档。
- 侧栏顺序改为：首页、订阅、节点、测试、地图、连接、规则、日志、进程、设置。
- 不新增演示数据；自动更新不阻塞 UI、内核启动或订阅更新。

## Capabilities

### New Capabilities

- 无

### Modified Capabilities

- `native-shell`: 侧栏使用顺序与客户端更新入口。
- `release-distribution`: Windows 默认安装目录、签名更新产物与上传契约。

## Impact

- `main.go`：native updater、托盘“检查更新”。
- `internal/ui/ui.go`、`internal/ui/settings.go`：导航顺序与更新设置卡。
- `mygo.json`、`CHANGELOG.md`、`installer/windows.nsh`：更新签名、版本与 NSIS 默认目录。
- `.github/workflows/build.yml`：签名密钥注入与更新产物上传。

# Tasks

## 1. 内置内核

- [x] 1.1 `core.BundledCorePath` / `InstallBundled`
- [x] 1.2 `App.UseBundledCore` 首次启动释放
- [x] 1.3 `App.Start` 缺内核自动准备，不再要求手动安装
- [x] 1.4 `scripts/fetch-core.ps1` 与 Taskfile staging
- [x] 1.5 CI 按平台下载 mihomo 到 `resources/<platform>/`

## 2. TUN 免手动管理员

- [x] 2.1 `--install-tun-task` 生成 UTF-16 计划任务 XML，HighestAvailable
- [x] 2.2 `--tun-helper` 独立内核 helper，父进程/停止标记监控
- [x] 2.3 `Core.StartElevated` / `Stop` 任务模式
- [x] 2.4 设置页与首页移除“以管理员身份重新打开”拦截
- [x] 2.5 卸载清理 `VPN233Core` 任务

## 3. 验证与发布

- [x] 3.1 `go test ./...`、`go tool mygo vet .`
- [x] 3.2 构建含内核的 Windows 安装包
- [x] 3.3 静默安装到 `C:\VPN\VPN233`，确认安装目录带 `mihomo.exe`、首启释放到数据目录
- [ ] 3.4 发布 v0.8.0 并部署官网

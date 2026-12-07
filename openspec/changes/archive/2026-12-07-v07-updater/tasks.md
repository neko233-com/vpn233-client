# Tasks

## 1. Windows 默认目录

- [x] 1.1 新增 `installer/windows.nsh` 的 `customInit`
- [x] 1.2 `mygo.json` 配置 `windows.installerInclude`
- [x] 1.3 构建安装包，确认 NSIS include 编译通过

## 2. 自动更新

- [x] 2.1 生成 Ed25519 更新密钥，写入 `updates.publicKey` / `updates.github`
- [x] 2.2 `main.go` 启用 `plugins/updater/native`，托盘加入检查更新
- [x] 2.3 设置页加入自动检查、自动下载、手动检查与发布页入口
- [x] 2.4 CI 注入 `MYGO_UPDATER_PRIVATE_KEY`，上传更新归档和清单
- [x] 2.5 `go test ./...`、`go tool mygo vet .` 全绿
- [x] 2.6 本地构建确认生成 `update-windows-amd64.json` 与签名归档

## 3. 导航与发布

- [x] 3.1 侧栏与启动页顺序改为首页、订阅、节点、测试、地图、连接、规则、日志、进程、设置
- [x] 3.2 更新 DESIGN、README、官网与截图
- [x] 3.3 `openspec validate --all --strict --concurrency 32`
- [x] 3.4 构建、打 tag、发布 v0.7.0，部署官网

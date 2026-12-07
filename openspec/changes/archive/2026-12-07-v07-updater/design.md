# Design

## Installer default

MyGo 生成的 NSIS 脚本用 `InstallDir "$LOCALAPPDATA\Programs\<installDirName>"`，配置只能改文件夹名，不能改绝对路径。使用 `windows.installerInclude` 的 `customInit` 在安装器初始化时覆盖 `$INSTDIR`：

- 先读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233` 的 `InstallLocation`。
- 没有旧安装时写 `C:\VPN\VPN233`；有旧安装时保留原目录，避免升级移动文件。
- 目录页仍允许用户改路径；只在首次初始化给默认值。

## Updater

使用 `plugins/updater/native`，因为应用是 native UI，不引入 WebView。`updater.New`/`native.Plugin` 负责启动后 10 秒首次检查、之后按间隔检查；更新窗口显示 release notes、安装、稍后、跳过。设置页只是通过回调读取/写入 `AutomaticChecks` 与 `AutomaticDownloads`，不把 updater 包耦合进 UI 测试。

签名更新由 `mygo build` 生成：

- `updates.publicKey` 是 Ed25519 公钥，编译进应用，客户端只接受匹配私钥签名的归档。
- `updates.github` 指向 `neko233-com/vpn233-client`；清单从 latest Release 的 `update-<platform>.json` 读取。
- CI 注入 `MYGO_UPDATER_PRIVATE_KEY`；Release 上传 `update-*.json` 和对应的 `*-windows-amd64.tar.gz` 等归档，先传归档后传清单。

更新替换安装目录内文件，不触碰 `%APPDATA%\VPN233` 的订阅与设置；下载和安装走后台 goroutine，窗口不阻塞。

## Navigation

侧栏按实际使用顺序排列：首页 → 订阅 → 节点 → 测试 → 地图 → 连接 → 规则 → 日志 → 进程 → 设置。启动页下拉与 `DESIGN.md` 使用同一顺序。

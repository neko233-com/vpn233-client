# release-distribution Specification

## Purpose

定义从版本号到 GitHub Release 再到 `vpn.neko233.com` 下载页的单一发布契约，保证用户只会看到可安装、可校验、与版本一致的产物。

## Requirements

### Requirement: 版本号单一来源

发布标签、`mygo.json` 的版本与下载页展示的版本 SHALL 保持一致；版本不匹配时 CI MUST 失败，不得生成正式 Release。

#### Scenario: 标签与版本不一致

- **WHEN** 推送 `v0.3.0` 标签但 `mygo.json` 仍是 `0.2.0`
- **THEN** 构建任务在编译前失败，Release 不创建

#### Scenario: 下载页版本同步

- **WHEN** 用户打开 `https://vpn.neko233.com`
- **THEN** 页面展示的版本与最新 Release 标签一致，下载链接指向该标签的资产

### Requirement: Release 只包含用户可用产物

Release SHALL 只包含 Windows 安装包与免安装 exe、macOS dmg、Linux deb/rpm/tar.gz、签名更新归档与 `update-<platform>.json` 清单，以及校验和文件；MUST NOT 包含 `.app` 内部文件、图标、`Info.plist`、`PkgInfo`、包目录中的元数据或未签名的更新归档。

#### Scenario: macOS 构建发布

- **WHEN** macOS universal 构建完成并上传
- **THEN** Release 中出现 `vpn233-<version>.dmg` 和签名更新归档，不出现 `AppIcon.icns`、`CodeResources` 或 `Info.plist`

#### Scenario: Linux 构建发布

- **WHEN** Linux amd64 构建完成并上传
- **THEN** Release 中出现 deb、rpm、tar.gz、签名更新归档与清单，不出现 `PKGBUILD`、`.desktop` 或图标文件

### Requirement: 每个安装包都有校验和

Release SHALL 提供 `checksums.txt`，使用 SHA-256 覆盖所有当次发布的安装包、更新归档与清单；校验和文件中的每个路径 MUST 能在同一 Release 中下载。

#### Scenario: 下载后校验

- **WHEN** 用户下载 `checksums.txt` 与任一安装包或更新归档
- **THEN** 对文件计算的 SHA-256 与 `checksums.txt` 中对应条目一致

### Requirement: 发布任务不产生空 Release

如果发布任务没有匹配到任何安装包，CI MUST 失败并保留日志；不得创建或更新一个只有校验和或只有元数据的 Release。

#### Scenario: 上传过滤条件写错

- **WHEN** 构建产物文件名不匹配任何安装包模式
- **THEN** release job 报错退出，用户不会看到空资产列表

### Requirement: 下载页提供各平台入口

下载页 SHALL 至少提供 Windows 安装包、Windows 免安装、macOS dmg 与 Linux deb/rpm/tar.gz 的直达链接，并明确标注 macOS/Linux 当前为实验性构建。

#### Scenario: 从下载页取 macOS 包

- **WHEN** 用户点击 macOS 下载入口
- **THEN** 浏览器开始下载当前版本的 dmg，而不是跳转到源码或无关页面

#### Scenario: 从下载页取 Linux 包

- **WHEN** 用户点击 Linux deb、rpm 或 tar.gz 链接
- **THEN** 对应包从同一版本 Release 下载，页面同时给出校验和入口

### Requirement: Windows 默认安装目录

Windows NSIS 安装包在全新安装时 SHALL 默认安装到 `C:\VPN\VPN233`；已有安装 SHALL 使用注册表记录的 `InstallLocation`，不得因升级移动用户文件。安装目录页仍允许用户修改目标目录。

#### Scenario: 全新安装

- **WHEN** 用户在未安装过 VPN233 的 Windows 机器上启动安装包
- **THEN** 目录页默认显示 `C:\VPN\VPN233`

#### Scenario: 覆盖升级

- **WHEN** 用户已从旧版本安装，注册表存在 `InstallLocation`
- **THEN** 新安装包保持旧目录，不创建第二个安装点

### Requirement: 签名自动更新产物随 Release 发布

Release SHALL 包含每个平台的 `update-<platform>.json` 清单和对应的签名更新归档；CI MUST 使用 `MYGO_UPDATER_PRIVATE_KEY` 签名，MUST 先上传归档再上传清单，且 MUST NOT 发布没有清单或没有归档的更新。

#### Scenario: Windows 自动更新

- **WHEN** 旧版本客户端读取 latest Release 的 `update-windows-amd64.json`
- **THEN** 清单中的版本、归档 URL 与 Ed25519 签名可被内置公钥验证，下载后替换安装目录并保留用户数据

#### Scenario: 缺少签名密钥

- **WHEN** CI 未配置 `MYGO_UPDATER_PRIVATE_KEY`
- **THEN** 构建失败或明确拒绝发布更新产物，用户不会收到无法验证的更新

### Requirement: 安装包内置 mihomo

每个平台的发布安装包 SHALL 内置固定版本 mihomo：Windows 为 `mihomo.exe`，macOS/Linux 为 `mihomo`，随 MyGo resources 复制到安装根目录或 `Contents/Resources`。CI MUST 在构建前按矩阵平台 staging 对应二进制；MUST NOT 把其他平台的内核混入当前安装包。

#### Scenario: Windows 安装包检查

- **WHEN** 检查 `vpn233-setup-<version>-amd64.exe` 的安装目录
- **THEN** 安装根目录存在 `mihomo.exe`，首次启动无需下载即可连接

#### Scenario: 平台隔离

- **WHEN** 构建 macOS universal 包
- **THEN** 包内只有 darwin-arm64 与 darwin-amd64 的 mihomo，不包含 Windows 或 Linux 内核

### Requirement: TUN 任务随卸载清理

Windows 卸载程序 SHALL 删除 `VPN233Core` 计划任务；任务动作 MUST 指向 `%ProgramData%\VPN233` 中管理员保护、普通用户只读的 VPN233 与内置内核，MUST NOT 从用户可写数据目录或用户可写安装目录执行 elevated 二进制。

#### Scenario: 卸载后无残留任务

- **WHEN** 用户卸载 VPN233
- **THEN** 任务计划程序中不再有 `VPN233Core`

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

Release SHALL 只包含 Windows 安装包与免安装 exe、macOS dmg、Linux deb/rpm/tar.gz，以及校验和文件；MUST NOT 包含 `.app` 内部文件、裸二进制、图标、`Info.plist`、`PkgInfo` 或包目录中的元数据。

#### Scenario: macOS 构建发布

- **WHEN** macOS universal 构建完成并上传
- **THEN** Release 中出现 `vpn233-<version>.dmg`，不出现 `AppIcon.icns`、`CodeResources` 或 `Info.plist`

#### Scenario: Linux 构建发布

- **WHEN** Linux amd64 构建完成并上传
- **THEN** Release 中出现 deb、rpm 与 tar.gz，不出现 `PKGBUILD`、`.desktop` 或图标文件

### Requirement: 每个安装包都有校验和

Release SHALL 提供 `checksums.txt`，使用 SHA-256 覆盖所有当次发布的安装包；校验和文件中的每个路径 MUST 能在同一 Release 中下载。

#### Scenario: 下载后校验

- **WHEN** 用户下载 `checksums.txt` 与任一安装包
- **THEN** 对安装包计算的 SHA-256 与 `checksums.txt` 中对应条目一致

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

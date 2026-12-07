# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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

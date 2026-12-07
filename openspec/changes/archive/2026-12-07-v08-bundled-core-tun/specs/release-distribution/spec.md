# Spec Delta

## ADDED Requirements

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

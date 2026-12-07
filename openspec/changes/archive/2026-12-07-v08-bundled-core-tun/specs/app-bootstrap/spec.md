# Spec Delta

## MODIFIED Requirements

### Requirement: 内核下载由用户动作触发

首次启动 MUST NOT 自动下载 mihomo 内核；安装包 SHALL 内置当前平台固定版本的内核，首次启动只做本地复制。只有用户连接、安装内核或显式触发相关操作时才允许联网下载；内置内核缺失或复制失败时，连接动作 SHALL 自动下载并继续启动，不得要求用户先到设置页手动安装。

#### Scenario: 只打开首页

- **WHEN** 用户首次打开应用但不连接、不点击安装内核
- **THEN** 应用不发起 mihomo 下载请求，内置内核已释放到数据目录，首页可直接连接

#### Scenario: 安装包无内置内核

- **WHEN** 构建缺少 `resources/<platform>/mihomo` 且用户点击连接
- **THEN** 应用自动下载固定版本内核，下载完成后继续本次启动，不弹出“请到设置里安装”

## ADDED Requirements

### Requirement: 首次启动释放内置内核

应用 SHALL 在开始接受连接前，把安装目录中的内置 mihomo 复制到数据目录 `core/mihomo.exe`；目标文件大小与内置文件相同 SHALL 跳过复制。用户显式配置 `settings.CorePath` 时 MUST NOT 覆盖该自定义路径。

#### Scenario: 全新安装后直接连接

- **WHEN** 用户安装 v0.8 后首次启动并点击连接
- **THEN** 数据目录已有可执行的 mihomo，连接不再依赖网络下载或设置页操作

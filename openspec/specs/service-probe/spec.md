# service-probe Specification

## Purpose

让用户不离开客户端就能确认当前出口能否访问常用服务，并得到可比较的延迟与 HTTP 状态，而不是只看 mihomo 的节点延迟。

## Requirements

### Requirement: 测试页列出常用服务

测试页 SHALL 至少包含 Google、ChatGPT、Claude、Gemini，并可包含 YouTube、GitHub、X、Telegram、Netflix、Spotify、Wikipedia、Discord；每个服务 MUST 显示名称、当前状态和上次测试时间。

#### Scenario: 打开测试页

- **WHEN** 用户点击侧边栏“测试”
- **THEN** 页面以三列卡片展示服务，未测试的卡片显示“待测试”

#### Scenario: 必需服务存在

- **WHEN** 检查服务列表
- **THEN** 其中包含 Google、ChatGPT、Claude、Gemini 四项，且每项有固定 HTTPS URL

### Requirement: 只通过当前代理出口测试

测试请求 SHALL 使用当前混合端口作为 HTTP 代理；未连接时 MUST NOT 发起测试，并提示用户先连接节点。

#### Scenario: 未连接点击全部测试

- **WHEN** 内核未运行且用户点击“全部测试”
- **THEN** 按钮为禁用态，页面显示“先连接一个节点”

#### Scenario: 已连接测试 Google

- **WHEN** 用户已连接节点并点击 Google 卡片的重测
- **THEN** 请求经 `127.0.0.1:<mixedPort>` 发出，结果卡显示延迟与 HTTP 状态

### Requirement: 结果区分可访问与失败

只要收到 HTTP 响应且状态码小于 500，系统 SHALL 标记为“可访问”，并显示延迟与状态码；网络错误、超时或 5xx MUST 标记为“失败”。

#### Scenario: Cloudflare 返回 403

- **WHEN** ChatGPT 返回 HTTP 403 但连接成功
- **THEN** 卡片显示“可访问”、延迟与 `HTTP 403`，不误报为网络失败

#### Scenario: 请求超时

- **WHEN** 某个服务在超时时间内没有响应
- **THEN** 卡片显示“失败”和“超时/连接失败”，其他服务结果不受影响

### Requirement: 并发测试不阻塞界面

点击“全部测试”后，系统 SHALL 并发探测所有服务，单个服务超时不得超过 12 秒；界面 MUST 保持可操作，并逐个更新卡片状态。

#### Scenario: 全部测试进行中

- **WHEN** 用户点击“全部测试”
- **THEN** 各卡片显示“测试中”，用户仍可切换页面或断开连接

### Requirement: 测试不持久化敏感数据

测试结果 SHALL 只保存在当前进程内；MUST NOT 写入 `settings.json`、`profiles.json` 或日志，也不得把订阅 URL、节点密码或控制器 secret 发送给测试目标。

#### Scenario: 重启客户端

- **WHEN** 用户测试后重启 VPN233
- **THEN** 测试页恢复“待测试”，不读取上次结果，也不上传任何订阅信息

# Spec Delta

## ADDED Requirements

### Requirement: 控制器必须在本机 TCP 上可达

PatchConfig SHALL 删除 external-controller-pipe、external-controller-unix、external-controller-tls、external-controller-cors、external-ui、external-ui-name、external-ui-url，并 SHALL 保留 external-controller=127.0.0.1:<port>。

#### Scenario: 导入 Clash Verge 配置

- **WHEN** 订阅或导入配置带有 external-controller-pipe
- **THEN** 运行时配置不再包含该字段，mihomo 在 127.0.0.1 的控制器端口监听，界面能读取节点、规则与连接

### Requirement: 端口漂移后仍连真实内核

内核启动后 SHALL 记录实际绑定的 mixed/controller 端口；UI、系统代理、--cli state 与 --cli http MUST 使用真实端口而不是 settings 里的期望端口。

#### Scenario: 7770 被占用

- **WHEN** 默认 7770 被其它进程占用，内核改绑 7772
- **THEN** 界面轮询与 --cli state 仍然成功，并报告 7772

### Requirement: Windows 本机 MSI 验收

发布前 SHALL 在 Windows x86/x64 本机生成系统级 per-machine MSI，安装到 C:\VPN\VPN233 并验证 VPN 开关、节点切换、连通测试、托盘与退出；CI 只负责构建，不替代本机安装验收。Windows SHALL NOT 再发布便携包或 NSIS 安装器。

#### Scenario: 发布 tag

- **WHEN** 维护者准备 push vX.Y.Z
- **THEN** 先安装本机 MSI 并完成验收，再 push tag 触发 CI release
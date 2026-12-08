# Spec Delta

## MODIFIED Requirements

### Requirement: 运行配置由应用覆写

应用 SHALL 在 `profiles/runtime.yaml` 覆写端口、allow-lan、ipv6、mode、log-level、external-controller、secret、bind-address、profile.store-selected，缺 DNS 时补 fake-ip 默认段；并 MUST 删除订阅自带的 `dns.listen`，避免与其它客户端抢占同一 DNS 端口。用户订阅原文 MUST 不被修改。

#### Scenario: Clash Verge 订阅带 dns.listen

- **WHEN** 订阅 YAML 含 `dns.listen: 127.0.0.1:5335` 且本机 verge-mihomo 正在监听 5335
- **THEN** 生成的 `runtime.yaml` 不含 `dns.listen`，内核启动日志无 DNS bind 失败，代理链路正常

#### Scenario: 订阅原文保持

- **WHEN** 导入任意订阅并启动内核
- **THEN** `profiles/<id>.yaml` 与导入时一致，改动只发生在 `runtime.yaml`

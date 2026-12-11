# Spec Delta

## ADDED Requirements

### Requirement: 节点测速可靠且默认按延迟排序

节点测速 SHALL 逐节点探测并限制并发（默认 8 路），单节点超时 MUST NOT 使整组测速失败或丢弃已成功的结果。单节点超时 SHALL 不少于 6 秒，健康检查地址 SHALL 使用 HTTPS；首选地址全部超时时 SHALL 用备用 HTTPS 地址重试一次。测速完成后 SHALL 报告成功与超时数量；全部失败时 SHALL 提示换节点或检查网络。节点列表 SHALL 默认按延迟从低到高排序，未测速节点排在最后。

#### Scenario: 部分节点超时

- **WHEN** 44 个节点中有 10 个超时，其余 34 个有响应
- **THEN** 34 个延迟写入节点列表并提示「34 成功 / 10 超时」，不显示 504 整组失败

#### Scenario: 首选地址不可达

- **WHEN** 所有节点对 `cp.cloudflare.com` 都超时
- **THEN** 应用改用 `www.gstatic.com/generate_204` 重试一次，而不是直接判定全部失败

#### Scenario: 默认排序

- **WHEN** 用户首次打开节点页
- **THEN** 节点按延迟从低到高排列，未测速节点在最后
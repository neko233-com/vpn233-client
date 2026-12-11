# 0.9.23 — 节点测速可靠性与默认延迟排序

## Why

节点测速经常整组返回 504 `all proxies timeout`：mihomo 的 group delay 会同时探测组内全部节点，44 个节点一起握手会挤满上行；单节点超时只有 4 秒，AnyTLS / Hysteria2 的握手加 TLS 常常不够；测速地址还是明文 HTTP，易被中间设备劫持。用户几乎每次测速都失败，节点列表也默认按订阅顺序而不是按延迟。

## What Changes

- 测速改为逐节点探测、最多 8 路并发；单节点失败只计入超时数，不丢弃其他节点结果。
- 单节点超时 4s → 6s，测速地址 HTTP → HTTPS `cp.cloudflare.com/generate_204`。
- 首选地址全部超时后用 `www.gstatic.com/generate_204` 重试一次。
- 结果提示改为「N 成功 / M 超时」；全部失败时给出换节点/检查网络的下一步。
- 节点列表默认排序改为延迟升序（untested 排最后）。
# 设计：控制器只走本机 TCP

## 根因

从 Clash Verge 导入的配置可能带 external-controller-pipe（\\\\.\\pipe\\verge-mihomo-sidecar-...）和 external-controller-cors。mihomo 会优先使用管道，TCP 的 external-controller 不监听；VPN233 的 REST 客户端因此一直 127.0.0.1:7771 connection refused，而 TUN 本身仍在转发流量，表现就是“VPN 开着但界面连不上内核”。

## 处理

- PatchConfig 统一删除 pipe / unix / tls / cors / external-ui，只保留 external-controller=127.0.0.1:<port> 与 secret。
- bootCore 用 pickPort 选端口后，把真实 mixed/controller 写进 App 的运行时字段和 runtime-ports.json；client()、系统代理、CLI 都读真实值。
- 端口被占用时仍不写回 settings，避免一次繁忙永久漂移；只把本次真实端口告诉界面与 CLI。
- 启动等待：普通内核进程退出后 500ms 内失败；TUN 等待 25s，并在错误里附带 LastError。

# 0.9.20 — 内核连接可靠性与本机 MSI 验收

## 改

- 配置改写删除 external-controller-pipe / external-controller-unix / external-controller-tls / external-controller-cors / external-ui*。导入 Clash Verge 配置时这些字段会让 mihomo 只开命名管道而不开 TCP 控制器，界面看起来就是“连不上内核”。
- 内核启动后把实际绑定的 mixed/controller 端口写进 runtime-ports.json。UI 轮询、节点测速、系统代理、--cli state 与 --cli http 全部使用真实端口，不再在端口漂移后访问旧端口。
- 普通内核启动增加进程退出快失败；TUN 首次启动等待放宽到 25 秒，并在超时信息里带上 core 的最后错误。
- 端口选择跳过 Clash Verge / mihomo 的保留端口。
- 新增 scripts/build-msi.ps1 与 CI windows-msi job，发布资产增加 MSI；Windows 本机发布前必须安装 MSI 验收。

## 不做

- 不改变用户的订阅原文、节点、规则和 DNS 设置。
- 不把 mihomo 的控制器暴露到局域网，仍只监听 127.0.0.1。

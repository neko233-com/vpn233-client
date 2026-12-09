# v0.9.3 常驻性能与端口隔离

## Why

托盘常驻时窗口隐藏，界面却仍按 1 秒一次的节奏拉全量连接、2 秒一次拉全量代理组；用户看不见任何东西，CPU 和内核 API 却在持续消耗。另有两条与「同时装着 Clash Verge」直接冲突的隐患：订阅自带的 `listeners` 段会额外开端口；TUN 依赖一条绑定 exe 路径的计划任务，任务缺失时应用会变成「设置是 TUN 但完全没网」。

## What Changes

- 窗口隐藏到托盘后，连接轮询 1s → 5s、代理组 2s → 10s；窗口显示立即恢复原频率。
- 运行时配置删除 `listeners`，应用只用混合端口 + 控制器。
- TUN 启动失败时自动关闭 TUN、打开系统代理、重启内核并提示，保证始终有一条可用出口。

## Capabilities

### Modified Capabilities

- `app-bootstrap`：轮询频率随窗口可见性变化；TUN 失败有确定的回退路径。
- `core-runtime-config`：覆写规则新增删除 `listeners`。

## Impact

- 代码：`internal/app/app.go`（SetBackground / pollInterval / bootCore 回退）、`internal/core/config.go`、`main.go`（托盘显示与隐藏回调）。
- 实测：后台 20 秒 CPU 0.12s → 0.05s；preview 目录运行触发 TUN 失败后自动切系统代理，google 200。

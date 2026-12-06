# 32-lane 并行开发图

一条 lane 一个分支/worktree，只写自己拥有的文件。`L00` 是集成 lane，只合并，不实现页面。共享文件由对应 owner 修改，其他 lane 通过消息提 patch 请求。

| ID | 目标 | 可写路径 | 验收 |
| --- | --- | --- | --- |
| L00 | 集成、冲突解决、最终门禁 | 任意（只合并） | `task check` + `openspec validate --all --strict` |
| L01 | 首页卡片、空状态、快捷入口 | `internal/ui/dashboard.go` | 视图测试 / 空订阅截图 |
| L02 | 策略组 rail 与 2 列节点卡 | `internal/ui/proxies.go` | 节点页截图 + 空状态入口 |
| L03 | 地球仪视图、拖动旋转、地区列表、出口卡 | `internal/ui/worldmap.go`、`internal/ui/worldglobe.go` | 地图页截图 + 拖动回归 |
| L04 | 离线海岸线数据 | `internal/ui/worldmap_data.go` | `go test ./internal/ui` |
| L05 | 连接表格、过滤、关闭全部、已关闭历史 | `internal/ui/connections.go` | 活跃连接 + 已关闭历史截图 |
| L06 | 订阅卡、流量进度、到期 | `internal/ui/profiles.go` | 订阅页截图 |
| L07 | 规则过滤与单行列表 | `internal/ui/rules.go` | 规则页截图 |
| L08 | 日志级别、搜索、清空、单行详情 | `internal/ui/logs.go` | 日志列表 + 详情弹窗截图 |
| L09 | 设置两栏、启动页、内核信息 | `internal/ui/settings.go` | 设置页截图 |
| L10 | 图标、卡片头、统计 tile、进度条 | `internal/ui/widgets.go` | `go test ./...` |
| L11 | 主题 token、深浅色、圆角 | `internal/ui/theme.go` | 深浅色截图 |
| L12 | 侧边栏、页面路由、header | `internal/ui/ui.go` | 10 页导航测试 + 日志详情弹窗 |
| L13 | 离线城市/国家定位 | `internal/geo/` | `go test ./internal/geo` |
| L14 | 业务状态、节点选择、连接速率、连接历史、日志队列、内核健康 | `internal/app/app.go`、`internal/app/connections.go`、`internal/app/connections_test.go`、`internal/app/logs.go`、`internal/app/logs_test.go`、`internal/app/health.go` | `go test ./...` |
| L15 | mihomo REST/WS 连接 API | `internal/core/api.go` | 连接/关闭集成测试 |
| L16 | 运行配置覆写与 DNS | `internal/core/config.go` | `go test ./internal/core` |
| L17 | 订阅解析、usage、到期 | `internal/profile/` | `go test ./internal/profile` |
| L18 | 设置默认值、normalize、存储 | `internal/settings/` | 空目录默认值测试 |
| L19 | 三平台系统代理 | `internal/sysproxy/` | 平台构建 |
| L20 | 窗口、托盘、单实例、启动页、开机启动 | `main.go`、`main_test.go`、`internal/startup/` | 导航测试 + 注册表写入/删除冒烟 |
| L21 | 构建、版本、Taskfile | `Taskfile.yml`、`mygo.json` | `task check` |
| L22 | GitHub Actions、发布过滤、Cloudflare 配置 | workflow、`package*.json`、`cloudflare.config.ts` | dry-run 资产列表 |
| L23 | OpenSpec 规范与归档 | `openspec/` | `openspec validate --all --strict` |
| L24 | DESIGN.md、OpenDesign 评估 | `DESIGN.md`、`docs/design/` | 设计审查 |
| L25 | 下载站、截图资产、CNAME | `docs/index.html`、`docs/assets/`、`docs/CNAME` | Edge headless 截图 + 线上检查 |
| L26 | README、下载/发布命令 | `README.md` | 命令逐条执行 |
| L27 | 空状态审计 | `docs/audit/ui-empty.md` | 只写报告 |
| L28 | 地图审计 | `docs/audit/ui-map.md` | 只写报告 |
| L29 | 布局/滚动/窗口尺寸审计 | `docs/audit/ui-layout.md` | 只写报告 |
| L30 | 可访问性与性能审计 | `docs/audit/ui-a11y-perf.md` | 只写报告 |
| L31 | Release/下载链接验收 | `docs/audit/release.md` | 只写报告 |

## 合并顺序

1. 数据/模型 lane：L13、L14、L15、L16、L17、L18、L19。
2. 设计基础 lane：L11、L10、L12。
3. 页面 lane：L01-L09。
4. 文档/发布 lane：L21-L26。
5. 审计 lane：L27-L31，只读代码，报告进 `docs/audit/`。
6. L00 最后跑 `task check`、`openspec validate --all --strict` 和安装包冒烟。

## 冲突规则

- 同一文件被两个 lane 修改时，后到的 lane 不直接 rebase 覆盖，先把 patch 发给 owner lane。
- `ui.go`、`theme.go`、`widgets.go`、`main.go`、`mygo.json`、workflow 是高频共享文件，只允许 owner lane 写。
- 每条 lane 合并前必须至少跑一次本 lane 的验收命令；L00 合并后再跑全量。
- 超过 3 个文件冲突时停止并行，拆小 lane 或改串行。

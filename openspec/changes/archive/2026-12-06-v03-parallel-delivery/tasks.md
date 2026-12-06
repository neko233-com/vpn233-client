# Tasks

## 1. OpenSpec 基线

- [x] 1.1 初始化 `openspec/`，写入 `v03-parallel-delivery` 的 proposal、specs 与 design，并用 `openspec validate v03-parallel-delivery --strict` 验证通过
- [x] 1.2 在 `openspec/config.yaml` 与项目脚本中固定 `OPENSPEC_CONCURRENCY=32`，用 `openspec validate --all --concurrency 32` 验证
- [x] 1.3 在 `AGENTS.md` 与 `README.md` 记录 OpenSpec 入口、32-lane 规则和验收命令，验证文档中的命令可直接执行

## 2. 干净首次启动

- [x] 2.1 为 `internal/settings` 增加空目录默认值测试，验证 `ActiveProfile` 为空、端口/模式/启动页为预期默认值
- [x] 2.2 给节点页与地图页空状态补“去添加订阅”入口，验证无订阅时可一键到订阅页
- [x] 2.3 备份本机 `%APPDATA%\VPN233` 后用临时 `APPDATA` 启动构建，断言无订阅、无演示流量并截取空首页/空订阅页
- [x] 2.4 清理本机 `test01` 演示订阅与伪造 usage，恢复默认空数据目录，同时保留 `core/` 内核缓存
- [x] 2.5 检查 Windows 安装包内容，确认不含 `profiles/`、`profiles.json`、`settings.json` 或演示 YAML

## 3. 原生设计规范

- [x] 3.1 写 `DESIGN.md`，覆盖九段式设计契约并映射到 `internal/ui/theme.go` 与 MyGo 控件
- [x] 3.2 写 `docs/design/open-design-evaluation.md`，说明只采用 OpenDesign 的 DESIGN.md 方法、不引入 Electron/HTML 运行时
- [x] 3.3 按 `DESIGN.md` 检查 9 个页面，修正空状态、圆角和 token 硬编码；用 `grep` 验证页面无 `ui.Hex("#...")`

## 4. 发布与下载站

- [x] 4.1 修改 `.github/workflows/build.yml`，按平台后缀筛选安装包并生成 `checksums.txt`，零匹配时失败
- [x] 4.2 清理 v0.2.0 Release 中误传的 `.app` 内部文件与裸二进制，保留 exe/dmg/deb/rpm/tar.gz
- [x] 4.3 更新 `docs/index.html`：v0.3.0 版本、Windows/macOS/Linux 直达链接、校验和入口、首次启动为空 FAQ
- [x] 4.4 更新 `README.md` 与 `mygo.json` 到 v0.3.0，验证 `go test ./...`、`go tool mygo vet .`、`openspec validate --all --strict`
- [x] 4.5 构建 v0.3.0 Windows 安装包，打 tag 并让 CI 产出三平台资产；验证 Release 资产列表与校验和
- [x] 4.6 用 `cf deploy docs` 发布 `vpn.neko233.com`，验证线上版本、下载链接和地图截图

## 5. 32 并发开发

- [x] 5.1 写 `.agents/parallel/lanes.md`，列出最多 32 条 lane 的目标、文件所有权、验收命令和合并顺序
- [x] 5.2 写 `.agents/parallel/README.md` 与 `scripts/parallel-check.ps1`，支持创建 worktree、逐 lane 验收和集成门禁
- [x] 5.3 在 `Taskfile.yml` 增加 `spec:validate` 与 `check` 门禁，验证 `task check` 一次跑完 test、vet、OpenSpec
- [x] 5.4 用至少一个 OrganizerAgent 按 lane 规则并行审计 9 个页面与发布资产，产出 `docs/audit/ui-audit-v0.3.md`，不直接改代码

## 6. 测试页与连通性探测

- [x] 6.1 新增 `internal/app/probe.go`：固定服务列表、代理 HTTP 客户端、12 秒超时、并发探测与失败分类
- [x] 6.2 新增 `internal/ui/testing.go`：三列服务卡、全部测试/单卡重测、未连接禁用、逐卡状态与延迟
- [x] 6.3 接入第 9 个“测试”导航与 `StartPage=tests`，更新导航测试与 `DESIGN.md`
- [x] 6.4 用本地代理测试与真实节点截图验证 Google/ChatGPT/Claude/Gemini 四项结果，确认 403 不被判为断网

## Workflow follow-up

- 完成实现与验收后运行 `openspec archive v03-parallel-delivery`，再跑 `openspec validate --all --strict`。
- 归档后更新 `openspec/specs/` 主规范，并检查 `openspec list --specs`。



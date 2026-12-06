# OpenDesign 评估

日期：2026-12-06
项目：VPN233（Go + MyGo native UI）

## 结论

**采用 OpenDesign 的 DESIGN.md 方法，不安装/不接入 OpenDesign 运行时。**

`DESIGN.md` 已按 OpenDesign 的九段式结构落地：品牌、颜色、字体、间距/布局、组件、页面、动效、文案、可访问性与反模式。它是本项目的设计源，但所有实现仍是 MyGo 控件与 `internal/ui/theme.go` token。

## 兼容性

| 维度 | OpenDesign | VPN233 | 判断 |
| --- | --- | --- | --- |
| 运行形态 | Electron + 本地 daemon | Go + MyGo GPU 自绘 | 冲突 |
| 产物 | HTML/CSS、PPT、视频 | 原生窗口/控件 | 冲突 |
| 设计规范 | DESIGN.md 九段式、150+ 设计系统 | 需要 native token/组件契约 | 可用 |
| 技术栈 | Node/Web | 无 WebView、无 Bun | 冲突 |
| 交付 | 设计工作台 | 桌面客户端安装包 | 不接入 |

## 采用了什么

- 九段式设计契约结构。
- “先定 token，再写组件，最后拼页面”的顺序。
- 反模式清单与组件状态清单。
- 设计评审以文档 diff 为单位，而不是截图口头描述。

## 没有采用什么

- Electron 工作台、daemon、HTML/CSS 预览。
- 由 OpenDesign 生成最终 UI 或导出前端代码。
- 把 `docs/` 下载站变成 OpenDesign 项目。

## 后续

- 若未来做 Web 官网/品牌物料，可单独用 OpenDesign 出稿；客户端仍以 `DESIGN.md` 为准。
- 新增页面必须在 `DESIGN.md` 中找到对应骨架；找不到时先补文档，再写代码。

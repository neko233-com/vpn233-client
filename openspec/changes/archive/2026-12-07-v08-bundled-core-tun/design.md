# Design

## Bundled core

`resources` 的平台目录由 MyGo 按 `-platform` 选择并复制到安装根目录（macOS 为 `Contents/Resources`）。构建前由 `scripts/fetch-core.ps1` 或 CI 把固定版本 mihomo 放进 `resources/<os>-<arch>/`，二进制不进 git。

启动顺序：

1. `mygo.App.Path(mygo.PathResources)` 取资源目录。
2. `core.BundledCorePath` 依次检查安装根目录、`<os>-<arch>/`、`<os>/`。
3. `App.UseBundledCore` 仅在用户没有自定义 `settings.CorePath` 时，把内置内核复制到数据目录 `core/mihomo.exe`；文件大小相同则跳过。
4. 复制失败或没有内置内核时，`App.Start` 自动调用 `Core.Install` 下载，下载完成再继续启动，不再弹“请到设置里安装”。

数据目录保留可写内核，应用更新替换安装目录后，下次启动按大小差异刷新数据目录内核。

## TUN without restarting the UI elevated

Windows 创建 TUN 网卡需要管理员令牌，但不需要整个 UI 以管理员运行。方案是首次 TUN 启动时注册一个按需计划任务：

- 任务名 `VPN233Core`，`RunLevel=HighestAvailable`，`LogonType=InteractiveToken`，无触发器，`AllowStartOnDemand=true`。
- 任务动作固定为 `%ProgramData%\VPN233\VPN233.exe --tun-helper --data "<appdata>"`。首次注册由应用 `ShellExecute("runas", ... --install-tun-task ...)` 触发一次 UAC；UAC 同意后 elevated helper 把自身与内置 mihomo 复制到 `%ProgramData%\VPN233`，显式收紧 ACL 为管理员/SYSTEM 全权、普通用户只读，再生成 UTF-16 任务 XML 并调用 `schtasks /Create /XML`。以后 `schtasks /Run` 不再需要管理员。
- `--tun-helper` 只从 `%ProgramData%\VPN233`（受保护）运行 `mihomo.exe`，配置文件读 `profiles/runtime.yaml`，日志写 `logs/core.log`，PID 写 `tun.pid`。helper 监控父进程 PID 和 `tun.stop`；应用退出或崩溃时自动结束内核。
- 应用 `Core.StartElevated` 写 `tun.parent`、清理 `tun.stop`/`tun.pid`，运行任务并等待 API。`Core.Stop` 写停止标记，超时才 `schtasks /End`。
- 非 TUN 模式仍直接启动数据目录内核，完全不涉及任务或 UAC。

安全边界：任务动作与内核路径都来自安装目录，不由数据目录决定；helper 要求 elevated；任务 XML 由 elevated helper 生成，不接受调用方传入 XML。任务在卸载时删除。

跨平台：非 Windows 的 `StartElevated` 返回明确错误；Windows 是用户要求的默认安装平台。

## Failure handling

- 内置内核存在但复制失败：回退自动下载。
- 计划任务注册被取消：启动失败提示一次系统授权，不改设置；用户再次连接会重试。
- helper 在 30 秒内没有写 PID：`watchElevated` 结束运行态并记录错误，避免永久“正在连接”。
- 任务被删除或损坏：再次连接时重新注册。

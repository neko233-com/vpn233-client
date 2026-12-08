# Spec Delta

## MODIFIED Requirements

### Requirement: 默认设置可预测

新安装的默认设置 SHALL 使用混合端口 7770、控制器端口 7771、规则模式、info 日志、首页启动，并生成随机控制器密钥；非法或缺失字段 MUST 回退到这些默认值。默认端口 MUST 与同时运行的 Clash Verge（7897/7898/7899）和 Clash for Windows（7890/9097）错开，且读取到恰好等于旧默认值 7890/9097 的端口时 SHALL 迁移为新默认值，用户自定义端口 MUST 保持不变。

#### Scenario: 损坏的设置文件

- **WHEN** `settings.json` 含非法端口、未知模式或未知启动页
- **THEN** 应用以默认值启动，不崩溃，也不把非法值写回为有效配置

#### Scenario: 旧默认端口升级

- **WHEN** 用户升级前的 `settings.json` 仍是 7890/9097 这一对旧默认端口
- **THEN** 加载后按 7770/7771 运行，内核监听 127.0.0.1:7770 与 127.0.0.1:7771

#### Scenario: 自定义端口不被改写

- **WHEN** 用户自行把混合端口设为 1080
- **THEN** 加载与保存都保留 1080，不因迁移逻辑被改成 7770

## ADDED Requirements

### Requirement: 规则库随安装包内置

安装包 SHALL 内置 `Country.mmdb`、`geosite.dat`、`geoip.metadb`；应用启动时若数据目录 `core/` 缺少这些文件，MUST 从资源目录复制过去，已存在的文件 MUST 保留。规则库缺失时内核会尝试联网下载并阻塞在启动阶段，因此内置不可省略。

#### Scenario: 全新机器第一次启动

- **WHEN** 用户在新机器上安装后首次启动，`core/` 只有内核没有规则库
- **THEN** 应用把三份规则库复制进 `core/`，内核直接进入 rule 模式，不发起下载

#### Scenario: 用户自行更新过规则库

- **WHEN** `core/Country.mmdb` 已存在（例如用户手动替换）
- **THEN** 启动时保留该文件，不用内置版本覆盖

### Requirement: 端口占用自动避让

内核启动前 SHALL 预留控制器端口，再为混合端口挑选空闲端口；目标端口被占用时 MUST 在同一段内顺延（最多 20 次），不得因端口冲突放弃启动。实际使用的端口 SHALL 写回设置，界面与 CLI 报告的都是真实端口。

#### Scenario: Clash Verge 占着 7770

- **WHEN** 另一个程序监听 127.0.0.1:7770
- **THEN** 内核改在下一个空闲端口（如 7772）启动，控制器仍为 7771，设置页显示实际端口

### Requirement: 内核崩溃自愈

内核进程非主动退出时，应用 SHALL 自动重启并重建轮询；连续 3 次失败后 MUST 停止重试并显示原因。用户主动「结束内核」或退出应用 MUST NOT 触发自愈。

#### Scenario: 内核被外部结束

- **WHEN** mihomo 进程被任务管理器结束
- **THEN** 应用在数秒内自动重新拉起内核，节点与流量恢复，状态不回落到「未启动」

### Requirement: 无界面自检

应用 SHALL 提供 `--cli state` 与 `--cli http <url>`：前者输出内核是否在运行、版本与实际端口，后者经混合端口访问目标地址并输出状态码与耗时；二者 MUST 在窗口已打开时也能运行，并支持 `--out` 写文件。

#### Scenario: 脚本核对代理是否可用

- **WHEN** 脚本执行 `vpn233.exe --cli http https://www.youtube.com/`
- **THEN** 输出状态码 200 与耗时，退出码 0；内核未运行时 `--cli state` 退出码非 0
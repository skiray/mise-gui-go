# 项目状态与验收

更新时间：2026-12-13 · 版本 v0.1.0

## 状态

MVP + v0.2 范围已实现并通过自动化验收。`mise-gui-go.exe` 和便携版可直接使用；唯一未完成的发布项是未签名安装包的端到端复测。

## 产物

| 产物 | 路径 | 说明 |
|---|---|---|
| 便携版压缩包 | `build/mise-gui-go-0.1.0-portable.zip` | 6.7 MB，解压即用（exe + 图标 + README） |
| 可执行文件 | `build/windows-amd64/mise-gui-go.exe` | 15.9 MB |
| 安装包（未验证） | `build/windows-amd64/mise-gui-go-setup-0.1.0-amd64.exe` | 5.1 MB，NSIS，未签名 → 本机跑不起来 |
| 源码 | 本目录 | Go 模块 `mise-gui-go`，MyGo v1.0.0-beta.12 |

## 开发与验收命令

```powershell
go tool mygo dev        # 热重载开发
go test ./...           # 单元 + 视图 + 真机集成（不含会升级本机工具的测试）
go tool mygo vet        # go vet + 原生 UI 检查（必须 0）
go tool mygo build      # 打包到 build/windows-amd64/
pwsh -File scripts/package-portable.ps1   # 生成便携版 zip

# 只有明确要跑会下载并替换本机版本的升级验收时才设置：
$env:MISE_GUI_ACCEPTANCE = "1"
go test ./internal/store -run TestAcceptanceUpgradeInstallsNewer -v
```

## 代码地图

```text
main.go                 窗口、单实例、--version
internal/mise/          mise 进程封装 + JSON 解析（全项目唯一允许 os/exec 的包）
internal/project/       文件系统扫描（不启动进程）
internal/diff/          逐行 LCS 对比
internal/i18n/          zh/en 文案字典
internal/single/        单实例（Windows 命名互斥体 + 聚焦事件）
internal/store/         状态与全部动作（Load/Prepare/RunPrepared/Cancel/扫描/配置/历史/设置/诊断/新工具）
internal/view/          theme / shell / pages
testdata/               真机抓的 mise JSON 夹具（见其 README）
docs/                   项目状态、对比、图标与核心截图
```

## 关键约定

1. `internal/mise` 之外不许 `os/exec`；OS 集成用 `mygo.Shell` / `mygo.Dialog`。
2. 所有写操作先 `Prepare`：命令 + 真实 `--dry-run`，确认后才 `RunPrepared`；不要在按钮里直接执行。
3. 视图 body 只跑一次：任何要跟随的信号，必须放进 `ui.Show` / `Dynamic` / `For` 或作为函数属性传入，否则 `go tool mygo vet` 会报。
4. 升级要带 `--inactive`，否则对“没被配置请求”的工具是空转。
5. 所有语言相关文案走 `app.T("key")`，中英字典由测试强制键集一致。
6. 历史、设置、mise.toml 使用临时文件 + 替换写盘。

## 自动化验收

| 条目 | 覆盖测试 | 结果 |
|---|---|---|
| 未安装 mise 时进入引导页 | `TestSetupReplacesPagesWhenMiseMissing`、`TestSetupPageShowsCommand` | ✅ |
| 引导页复制写剪贴板 | `TestSetupCopyPutsCommandOnClipboard` | ✅ |
| 工具数 / 版本数 / active 与 `mise ls` 一致 | `TestAcceptanceLSMatchesMise` | ✅ |
| 安装已存在版本幂等 | `TestAcceptanceInstallIsIdempotent` | ✅ |
| 安装不存在版本显示错误 | `TestAcceptanceInstallUnknownVersionFails` | ✅ |
| 切换项目版本只改该项目 | `TestAcceptanceUseInProjectTouchesOnlyThatProject` | ✅ |
| 扫描大量文件不卡 UI | scanner 单元测试与压力测试 | ✅ |
| 深色/浅色切换无残留 | `TestDarkModePaints` | ✅ |
| 历史详情（命令/状态/输出） | `TestHistoryDetailDialogShowsCommandStatusAndOutput`、`TestHistoryDetailDialogShowsCanceledAndEmptyOutput`、`TestDashboardShowsRecentActivities`、`TestSettingsHistoryClear` | ✅ |
| 安装全新工具 | `TestNewToolLookupAndInstallSequence`、`TestNewToolDialogShowsInputs`、`TestNewToolDialogSelectsVersionAndCollapses` | ✅ |
| 诊断命令 | `TestRunDiagnosticCommands`、`TestRunDiagnosticWhichRequiresTool` | ✅ |
| 结构化配置 | `TestStructuredSettingsStageAndSave`、`TestStructuredSettingsRejectsBadProxy`、`TestApplyStructuredConfigPreservesUnknownKeys` | ✅ |
| 扫描根启用/暂停/去重 | `TestScanDirsDedupPauseAndPersistence` | ✅ |
| 自动刷新 | `TestConfigAutoRefreshReloadsFile` | ✅ |
| 锁文件清理 | `TestLockfileSnapshotAndCleanup`、`TestLockfileTouchedByCommandIsCleaned` | ✅ |
| `mygo vet` 0 报告 | `go tool mygo vet` | ✅ |

## 未自动化 / 人工结论

| 条目 | 原因 | 结论 |
|---|---|---|
| 断网时 `ls-remote` 超时提示 | 无法稳定模拟本机断网 | 代码路径有 60 s 超时 + `MiseError` 展示；需真实断网复测 |
| 双击两次只起一个实例 | 自动化无法在 CI 起 GUI | 已用进程计数实测，第二次启动退出并聚焦已有窗口 |
| 安装包安装/卸载/开始菜单 | 未签名安装包在本机被系统拦下，四种启动方式均无落盘 | 需要代码签名证书，或在允许未签名安装包的环境复测 |

## 已知问题 / 阻塞

| 问题 | 影响 | 下一步 |
|---|---|---|
| 安装包未签名 | 无法验证安装、卸载、开始菜单 | 补代码签名，或换机器复测 |
| MyGo v1.0.0-beta.12 的 `RequestSingleInstanceLock` 在 Windows 上不工作 | 上游 bug；已用命名互斥体规避，第二次启动通过命名事件聚焦 | 反馈给 MyGo；升级后可移回官方实现 |
| `mise --dry-run` 不校验版本是否存在 | 预览不能承诺版本可达 | 已知限制，真正错误在实跑时显示 |
| 应用自身更新默认未启用 | 需要 `mygo.json` 的 `updates` 与签名发布配置 | 发布前配置 GitHub release 与 publicKey |
| Redis 等源码构建后端需要 C 编译器/make | 本机无 `cc`/`make` 时 `mise install redis` 会编译失败 | 用 WSL/Docker、安装 MSYS2/LLVM 工具链，或使用预编译分发 |

## 后续

1. 补安装包签名并复测安装/卸载/开始菜单。
2. 配置 MyGo `updates`，启用应用自身更新。
3. 断网超时复测。
4. 补充真实 java/python 多 backend 夹具。
5. 可选：在 CI 中增加真实旧版本升级回归。
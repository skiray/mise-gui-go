# 项目状态与验收

更新时间：2026-12-15 · 版本 v0.3.0

## 状态

MVP + v0.2 范围已实现并通过自动化验收。`mise-gui-go.exe` 和便携版可直接使用。
0.2.0 增加了发布链路（Gitee 更新源、签名/更新密钥脚本、Gitee 发行版上传）和一批稳健性修复；
0.3.0 适配 macOS：mise 定位、系统信息卡、取消杀进程树、安装引导与提示均已按平台处理，
并在本机 macOS arm64 上通过测试、构建与 `.app` 启动冒烟。

正式发布还有两项外部条件：生产代码签名证书、把 0.3.0 发布到 Gitee 后再做一次旧版本自更新验收。
macOS 的 Developer ID 签名、公证与发布链路（DMG、Gitee darwin 更新清单）仍待补齐。
流程见 [RELEASE.md](RELEASE.md)。

## 产物

| 产物 | 路径 | 说明 |
|---|---|---|
| 便携版压缩包 | `build/mise-gui-go-0.3.0-portable.zip` | 6.8 MB，解压即用（exe + 图标 + README） |
| 可执行文件 | `build/windows-amd64/mise-gui-go.exe` | 16.0 MB |
| 安装包（待证书签名） | `build/windows-amd64/mise-gui-go-setup-0.3.0-amd64.exe` | 5.4 MB，NSIS；本机构建未签名，`release.ps1` 配置证书后签名 |
| 更新文件 | `build/windows-amd64/update-windows-amd64.json` 等 | 设置 `MYGO_UPDATER_PRIVATE_KEY` 后由 `mygo build` 生成 |
| 校验和 | `build/SHA256SUMS` | 安装脚本、更新归档与安装包的 SHA-256 |
| macOS 应用 | `build/darwin-arm64/mise-gui-go.app` | 14.7 MB；本机 ad-hoc 签名，`go tool mygo build -skip-dmg` 产出；正式分发待 Developer ID 签名与公证 |
| 源码 | 本目录 | Go 模块 `mise-gui-go`，MyGo v1.0.0-beta.12 |

macOS 的运行时四处平台假设已修复（实现见 `internal/mise/platform_unix.go`、`internal/sysinfo/sysinfo_darwin.go`、`internal/mise/proc_unix.go` 与平台化引导文案）：本机验证了 `go test ./...`、
`go vet ./...`（darwin 与 `GOOS=windows`）、`go tool mygo vet`、`go tool mygo build -skip-dmg`
以及 `.app` 启动冒烟；DMG 打包在当前沙箱里被 `hdiutil` 拒绝，正式分发还需签名与公证。

## 开发与验收命令

```powershell
go tool mygo dev        # 热重载开发
go test ./...           # 单元 + 视图 + 真机集成（不含会升级本机工具的测试）
go tool mygo vet        # go vet + 原生 UI 检查（必须 0）
go tool mygo build      # 打包到 build/windows-amd64/
pwsh -File scripts/package-portable.ps1   # 生成便携版 zip
pwsh -File scripts/release.ps1            # 测试 + 构建 + 签名 + 发布到 Gitee 发行版
pwsh -File scripts/check-single-instance.ps1  # 升级 MyGo 后人工验收单实例

# macOS（sh/zsh）
go test ./...
go tool mygo vet
go tool mygo build -skip-dmg
open build/darwin-arm64/mise-gui-go.app

# 会真正执行 mise install / use / upgrade 的验收测试需要显式开启，否则跳过：
$env:MISE_GUI_ACCEPTANCE = "1"
go test ./internal/store -run TestAcceptanceUpgradeInstallsNewer -v
# macOS/Linux 用 export MISE_GUI_ACCEPTANCE=1；它会改动本机 mise 的安装目录
```

## 代码地图

```text
main.go                 窗口、单实例、--version
internal/mise/          mise 进程封装 + JSON 解析（全项目唯一允许 os/exec 的包）
internal/project/       文件系统扫描（不启动进程）
internal/diff/          逐行 LCS 对比
internal/i18n/          zh/en 文案字典
internal/single/        单实例（Windows 命名互斥体 + 聚焦事件；其他平台走 MyGo lock）
internal/store/         状态与全部动作；`state_*.go` 按领域分组信号
internal/view/          theme / shell / pages
scripts/                便携打包、发布、单实例验收
testdata/               真机抓的 mise JSON 夹具（见其 README）
docs/                   项目状态、发布流程、对比、图标与核心截图
```

## 关键约定

1. `internal/mise` 之外不许 `os/exec`；OS 集成用 `mygo.Shell` / `mygo.Dialog`。
2. 所有写操作先 `Prepare`：命令 + 真实 `--dry-run`，确认后才 `RunPrepared`；不要在按钮里直接执行。
3. 视图 body 只跑一次：任何要跟随的信号，必须放进 `ui.Show` / `Dynamic` / `For` 或作为函数属性传入，否则 `go tool mygo vet` 会报。
4. 升级要带 `--inactive`，否则对“没被配置请求”的工具是空转。
5. 所有语言相关文案走 `app.T("key")`，中英字典由测试强制键集一致。
6. 历史、设置、mise.toml 使用临时文件 + 替换写盘。
7. `history.json` 每条记录每个输出流最多保存 32 KiB（首尾保留，标注省略字节数）；实时日志面板不裁剪。
8. 项目扫描触到 5000 项上限返回 `ErrLimitReached`，项目页显示“结果可能不完整”，不能静默截断。
9. 更新私钥、代码签名证书与 Gitee 令牌不进入仓库；细节见 [RELEASE.md](RELEASE.md)。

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
| 扫描上限提示（含单目录） | `TestScanReportsLimitInFlatDirectory`、`TestScanCapsAConfigFreeTree`、`TestScanStopsAtMaxFiles` | ✅ |
| 历史输出裁剪与 UTF-8 | `TestClipOutputBoundsOversizedText`、`TestClipOutputKeepsUTF8Valid`、`TestHistoryRecordClipsHugeOutput` | ✅ |
| 校验文案语言 | `TestValidateStructuredUsesLanguage` | ✅ |
| 版本号一致 | `TestVersionMatchesMygoConfig` | ✅ |
| 深色/浅色切换无残留 | `TestDarkModePaints` | ✅ |
| 历史详情（命令/状态/输出） | `TestHistoryDetailDialogShowsCommandStatusAndOutput`、`TestHistoryDetailDialogShowsCanceledAndEmptyOutput`、`TestDashboardShowsRecentActivities`、`TestSettingsHistoryClear` | ✅ |
| 安装全新工具 | `TestNewToolLookupAndInstallSequence`、`TestNewToolDialogShowsInputs`、`TestNewToolDialogSelectsVersionAndCollapses` | ✅ |
| 诊断命令 | `TestRunDiagnosticCommands`、`TestRunDiagnosticWhichRequiresTool` | ✅ |
| 结构化配置 | `TestStructuredSettingsStageAndSave`、`TestStructuredSettingsRejectsBadProxy`、`TestApplyStructuredConfigPreservesUnknownKeys` | ✅ |
| 扫描根启用/暂停/去重 | `TestScanDirsDedupPauseAndPersistence` | ✅ |
| 自动刷新 | `TestConfigAutoRefreshReloadsFile` | ✅ |
| 锁文件清理 | `TestLockfileSnapshotAndCleanup`、`TestLockfileTouchedByCommandIsCleaned` | ✅ |
| `mygo vet` 0 报告 | `go tool mygo vet` | ✅ |
| 发布脚本本地构建 | `scripts/release.ps1 -NoPublish -AllowUnsigned -SkipTests` | ✅（未签名冒烟） |
| macOS 运行时与跨平台测试 | `TestLocateFindsInstallerDefault`、`TestLoadReadsMacFacts`、`TestCancelKillsProcessTree`、`TestSetupCommandIsPlatformSpecific`；`go test ./...` / `go vet ./...` / `go tool mygo vet` / `go tool mygo build -skip-dmg` | ✅（2026-12-15 macOS arm64 本机） |

## 未自动化 / 人工结论

| 条目 | 原因 | 结论 |
|---|---|---|
| 断网时 `ls-remote` 超时提示 | 无法稳定模拟本机断网 | 代码路径有 60 s 超时 + `MiseError` 展示；需真实断网复测 |
| 双击两次只起一个实例 | 自动化无法在 CI 起 GUI | `scripts/check-single-instance.ps1` 需桌面会话人工执行；此前已用进程计数实测 |
| 安装包安装/卸载/开始菜单 | 本机没有生产代码签名证书 | `release.ps1` 已支持临时注入 `windows.certificate`，提供证书后需在干净环境复测 |
| Gitee 发行版上传 | 本会话没有 Gitee 令牌 | 脚本与 CI 已就绪；需要 `GITEE_TOKEN` 后首次发布并核对 `latest` 下载地址 |
| 应用自更新端到端 | 0.3.0 尚未发布到 Gitee | 发布后从上一版本检查更新、验签、下载、重启验证 |
| macOS 运行 | 自动化覆盖测试、构建与启动冒烟；2026-12-15 用户已在本机打开 `.app` 使用，未发现问题 | ✅ 已人工验收（本轮修复了 mise 定位、系统信息、取消杀进程树与平台引导文案） |

## 已知问题 / 阻塞

| 问题 | 影响 | 下一步 |
|---|---|---|
| 本机缺少生产代码签名证书 | 本机构建的安装包未签名，可能被 SmartScreen/系统策略拦下 | 获取证书，在发布流程中提供 `WINDOWS_CERTIFICATE_FILE` 与密码 |
| MyGo v1.0.0-beta.12 的 `RequestSingleInstanceLock` 在 Windows 上不工作 | 上游 bug；已用命名互斥体规避，第二次启动通过命名事件聚焦 | 反馈给 MyGo；升级后按 [RELEASE.md](RELEASE.md) 的回归清单验证 |
| `mise --dry-run` 不校验版本是否存在 | 预览不能承诺版本可达 | 已知限制，真正错误在实跑时显示 |
| 应用更新依赖 Gitee 最新发行版 | 不发布更新文件，或发行版变成预发布时，应用不会更新 | 按 [RELEASE.md](RELEASE.md) 发布并核对 `update-windows-amd64.json` |
| macOS 正式分发缺少 Developer ID 签名与公证 | 本机构建是 ad-hoc 签名，分发给其他 Mac 时会被 Gatekeeper 拦 | 配置 `macos.signingIdentity` 与 notarization；DMG 与 Gitee `update-darwin-*.json` 待验收 |
| Redis 等源码构建后端需要 C 编译器/make | 本机无 `cc`/`make` 时 `mise install redis` 会编译失败 | 用 WSL/Docker、安装 MSYS2/LLVM 工具链，或使用预编译分发 |

## 后续

1. 获取代码签名证书，配置到发布流程并复测安装/卸载/开始菜单。
2. 首次发布 v0.3.0 到 Gitee（`scripts/release.ps1`），再做旧版本→新版本自更新验收。
3. macOS：补 Developer ID 签名/公证、DMG 验证与 macOS 发布脚本（含 Gitee darwin 更新清单）。
4. 断网超时复测。
5. 补充真实 java/python 多 backend 夹具。
6. 可选：在 CI 中增加真实旧版本升级回归。

## 文档位置

- 本仓库：`README.md`、`CHANGELOG.md`、`docs/PROJECT-STATUS.md`、`docs/RELEASE.md`、`docs/feature-gap-vs-mise_gui.md`。
- 早期规格书与审批报告不随本仓库分发；如果工作区里保留了它们，位置是仓库父目录的
  `../mygo-mise-gui-spec.md` 和 `../mygo-mise-gui-spec-review.md`。

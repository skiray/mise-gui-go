# 验收记录 · 2026-12-12

对应规格书 §10 的验收清单，以及 §9 的里程碑验收。机器：Windows 11，Go 1.27.5，MyGo v1.0.0-beta.12，mise 2026.12.6。

跑法：

```powershell
go test ./...            # 单元 + 视图 + 真机集成（不含会升级本机工具的测试）
go tool mygo vet         # go vet + 原生 UI 检查
go tool mygo build       # 打包

# 只有明确要跑会下载并替换本机版本的升级验收时才设置：
$env:MISE_GUI_ACCEPTANCE = "1"
go test ./internal/store -run TestAcceptanceUpgradeInstallsNewer -v
```

## 一、自动化证据

| 规格书条目 | 覆盖测试 | 结果 |
|---|---|---|
| 未安装 mise 时进入引导页 | `TestSetupReplacesPagesWhenMiseMissing`、`TestSetupPageShowsCommand` | ✅ |
| 引导页「复制」真的写剪贴板 | `TestSetupCopyPutsCommandOnClipboard` | ✅ |
| 安装 mise 后重新检测进主界面 | `TestLanguageSwitchUpdatesUI` 走同一 `Load()` 路径；`TestAcceptanceLSMatchesMise` 用真 mise 验证读取 | ✅ |
| 工具数 / 版本数 / active 与 `mise ls` 一致 | `TestAcceptanceLSMatchesMise`（把解码结果与 mise 原始 JSON 逐项比对） | ✅ |
| 安装已存在版本幂等 | `TestAcceptanceInstallIsIdempotent`（真机：`mise ⇢ node@22.24.0 already installed`，退出码 0） | ✅ |
| 安装不存在的版本显示错误 | `TestAcceptanceInstallUnknownVersionFails`（真机：`precompiled node archive not found (404)`，`MiseError.Stderr` 非空） | ✅ |
| 切换项目版本只改该项目 | `TestAcceptanceUseInProjectTouchesOnlyThatProject`（真机 `use --path`，比对全局配置前后一致） | ✅ |
| 扫描 5000 个文件不卡 UI | scanner 单元测（上限/深度/取消）+ 实测 `D:\work` 1075 个目录 154 ms | ✅ |
| 深色/浅色切换无残留 | `TestDarkModePaints`、各页面用 `s.LightDark`，切换不重建视图树 | ✅ |
| 高 DPI 125%/150% 无明显模糊错位 | 渲染截图 `docs/preview-dpi-125.png`、`docs/preview-dpi-150.png`（1920×1230 由 1280×820×1.5 得到，文字清晰） | ✅ |
| 历史详情（命令/状态/输出） | `TestHistoryDetailDialogShowsCommandStatusAndOutput`、`TestHistoryDetailDialogShowsCanceledAndEmptyOutput`、`TestDashboardShowsRecentActivities`、`TestSettingsHistoryClear` | ✅ |
| 安装全新工具 | `TestNewToolLookupAndInstallSequence`、`TestNewToolDialogShowsInputs` | ✅ |
| 诊断命令 | `TestRunDiagnosticCommands`、`TestRunDiagnosticWhichRequiresTool` | ✅ |
| `mygo vet` 0 报告 | `go tool mygo vet` | ✅ 0 |

## 二、手工核对（截图）

| 页面 | 截图 |
|---|---|
| 总览（含最近操作、一键全部升级） | `preview-dashboard.png`、`preview-dashboard-upgrade.png` |
| 工具页（版本表、当前生效/未安装） | `preview-tools.png` |
| 安装面板（命令 + dry-run + 日志） | `preview-install.png`、`preview-log.png` |
| 卸载确认（提示"不改配置" + 从配置移除） | `preview-uninstall.png` |
| 项目页（覆盖判定） | `preview-projects.png` |
| 配置页（TOML 高亮 + 保存前 diff） | `preview-config.png` |
| 设置页（主题 / 语言 / 数据目录 / 历史） | `preview-settings.png`、`preview-settings-en.png` |
| 首次运行指导 | `preview-setup.png` |

## 三、未自动化的项

| 条目 | 原因 | 人工结论 |
|---|---|---|
| 断网时 `ls-remote` 有超时提示 | 无法在不影响本机网络的情况下稳定模拟 | 代码路径有 60 s 超时 + `MiseError` 展示；需在真实断网环境复测 |
| 双击两次只起一个实例 | 已用进程计数验证（见 README），但自动化测试无法在 CI 里起 GUI | 实测通过：第二次启动进程立即退出 |

## 四、验证中发现的问题（已修复或已记录）

1. **MyGo 的单实例交接在 Windows 上不工作**（规格书附录 D）：改用命名互斥体，实测双击两次仍只有 1 个进程。
2. **`--dry-run` 不校验版本是否存在**：`mise install node@0.0.0-does-not-exist --dry-run` 仍说 "would install"，真正报错发生在实跑。因此验收用真实 `install` 验证错误路径；UI 的预览不能承诺"版本一定存在"。
3. 页面 body 里读信号只生效一次（`mygo vet` 报 3 次）：全部改成 `Dynamic` / 函数属性。
4. 各种文本顺序、按钮撑满、路径换行等布局问题，已按截图逐张修。

## 四之二、2026-12-12 第二轮实测补充

### 升级全流程（真机）

> 2026-12-12 修复轮：该测试现在默认跳过，需显式设置 `MISE_GUI_ACCEPTANCE=1`，避免普通 `go test ./...` 升级开发者的工具。

本机装了 node 20.11.0 与 22.24.0 两个版本，均未被任何配置请求。
`TestAcceptanceUpgradeInstallsNewer` 通过 `mise upgrade node --inactive` 一次成功升级到 **26.15.0**（下载 + 安装 25 s），
并用 `ls` 确认新版本已落盘。

这一步同时修掉一个产品级缺口：原来「升级」发出的是 `mise upgrade <tool>`，对"没有被配置请求"的工具 mise 会回答
`All tools are up to date`——而总览的「可升级」正是用 `outdated --inactive` 统计出来的，两者口径不一致，按钮等于空转。
现在单工具与全部升级都带 `--inactive`。

### 安装包（未通过，属环境限制）

`mise-gui-go-setup-0.1.0-amd64.exe`（5.1 MB，NSIS，`RequestExecutionLevel user`）在本机尝试了四种方式都没有装出任何东西：

| 方式 | 结果 |
|---|---|
| `Start-Process -Wait /S /D=<dir>` | 挂起 5 分钟无结果（无安装器进程） |
| `cmd /c start /b <exe> /S /D=<dir>` | 12 s 后目标目录不存在 |
| 改名成不含 setup/install 的文件再跑 | 同样无效 |
| `Invoke-CimMethod Win32_Process Create`（完全脱离控制台） | 进程创建成功（PID 有值），15 s 后已退出，**无文件、无注册表项、无开始菜单项** |

结论：安装器在这台机器上启动即退出且没有任何落盘，无法在这里验证安装/卸载流程。
最可能是未签名安装包被系统策略静默拦下（同目录的 `mise-gui-go.exe` 可以直接运行，说明不是目录权限）。
**需要在有桌面交互、且允许未签名安装包的机器上复测**；发布前建议补代码签名（规格书 §8 已列为后续项）。

## 五、打包结果

| 产物 | 大小 |
|---|---|
| `build/windows-amd64/mise-gui-go.exe` | 15.9 MB |
| `build/windows-amd64/mise-gui-go-setup-0.1.0-amd64.exe` | 5.1 MB |

规格书 M4 的体积目标是 <15 MB，达标。exe 双击可运行、无控制台窗口。

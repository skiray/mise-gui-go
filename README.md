# mise gui go

Windows 上 mise 的图形化前端：看清本机装了哪些工具链、哪些项目覆盖了全局版本，并完成安装、切换、卸载。

规格书：[../mygo-mise-gui-spec.md](../mygo-mise-gui-spec.md) · 审批报告：[../mygo-mise-gui-spec-review.md](../mygo-mise-gui-spec-review.md)

界面参考：[likaia/mise_gui](https://github.com/likaia/mise_gui)（Flutter 版 mise GUI）。布局、配色与交互照它对齐：
浮动侧栏卡片、系统信息卡、带图标与箭头的指标卡、最近活动流。图标取自 Lucide（与该参考项目同一套）。

![深色主题](docs/preview-shell-dark.png)

![浅色主题](docs/preview-shell-light.png)

改动记录：[CHANGELOG.md](CHANGELOG.md) · 验收记录：[docs/acceptance-2026-12-12.md](docs/acceptance-2026-12-12.md)

**拿到成品**：`build/windows-amd64/mise-gui-go.exe`（便携版，15.9 MB，双击即用）。
安装包未签名、可能被系统拦下，详见 [发布说明](docs/release-notes-v0.1.0.md)。

## 从零到能用（三分钟）

```powershell
# 1. 装 mise（装过就跳过；winget 不通时用 zip 手动装，见下）
winget install --id jdx.mise --exact

# 2. 打包并取走便携版（开发者）；使用者直接解压 mise-gui-go-0.1.0-portable.zip
go tool mygo build
pwsh -File scripts/package-portable.ps1

# 3. 双击 mise-gui-go.exe
```

第一次打开时：

1. 若提示「未检测到 mise」→ 按引导装上，点「我已安装，重新检测」；
2. 总览页看到 mise 版本与已装工具 → 说明读到了；
3. 到「工具」页点「安装新工具」，输入 Tool/Version（例如 `redis` / `8.12.2`）装第一个工具（会先显示命令与 `--dry-run` 结果）；
4. 到「项目」页添加一个代码目录 → 「开始扫描」→ 卡片会标出哪些项目覆盖了全局版本。

**winget 装不上时**（中国大陆常见）：从 <https://github.com/jdx/mise/releases> 下 Windows x64 zip，
把 `mise.exe` 和 `mise-shim.exe` 一起放进 `%USERPROFILE%\.local\bin`，再回到应用点「重新检测」。

![总览](docs/preview-dashboard.png)

![深色主题](docs/preview-dark.png)

![浅色主题](docs/preview-light.png)

![工具页](docs/preview-tools.png)

![安装面板](docs/preview-install.png)

![卸载确认](docs/preview-uninstall.png)

![设置页](docs/preview-settings.png)

![项目页](docs/preview-projects.png)

![配置页](docs/preview-config.png)

![执行日志](docs/preview-log.png)

![English UI](docs/preview-settings-en.png)

![首次运行指导](docs/preview-setup.png)

![一键全部升级](docs/preview-dashboard-upgrade.png)

![150% 缩放](docs/preview-dpi-150.png)

![安装列表标记已安装版本](docs/preview-install-installed.png)

![失败原因直接显示](docs/preview-dashboard-failure.png)

![同版本来自两个 backend](docs/preview-backends.png)

![mise 路径手动指定](docs/preview-settings-path.png)

![项目卡片里直接换版本](docs/preview-project-picker.png)

![总览里的项目覆盖摘要](docs/preview-dashboard-projects.png)

![占用空间指标](docs/preview-dashboard-disk.png)

![安装列表：仅看未安装](docs/preview-filter-installed.png)

![项目页搜索](docs/preview-filter-projects.png)

## 环境

| 依赖 | 版本 | 本机位置 |
|---|---|---|
| Go | ≥ 1.27.3 | `C:\Program Files\Go\bin`（机器级 PATH 已包含，**旧终端要重开**） |
| MyGo | v1.0.0-beta.12（`go.mod` 里用 `tool` 指令锁定） | 由 `go tool mygo` 提供 |
| mise | 2026.12.6 | `C:\Users\user\.local\bin\mise.exe` |

## 常用命令

```powershell
go tool mygo dev      # 开发模式（热重载）
go tool mygo build    # 打包到 build/windows-amd64/
go test ./...         # 单元测试 + 视图测试（不建窗口）
go tool mygo vet      # go vet + 原生 UI 检查（必须 0 报告）
```

## 目录

```
main.go                 窗口、路由入口
internal/mise/          mise 进程封装与 JSON 解析（全项目唯一允许 os/exec 的包）
internal/store/         应用状态（signal）+ 读取逻辑
internal/view/theme/    设计 token（颜色都是 s.LightDark 成对定义）
internal/view/shell/    侧栏 + 页面区
internal/view/pages/    各页面
testdata/               真机抓的 mise JSON 夹具，见 testdata/README.md
```

## 中国大陆网络：本机实测（2026-12-12）

搭环境时踩到的坑，换机器/重装时照这个来：

| 环节 | 结果 | 做法 |
|---|---|---|
| Go 模块代理 | `GOPROXY=https://goproxy.cn,direct` 可用 | 保持默认，别改成 `proxy.golang.org` |
| GitHub 网页/API | `api.github.com` 可用，`raw.githubusercontent.com` 与 release 资产（`objects.githubusercontent.com`）**阻断** | 源码用 API 拉，二进制走镜像 |
| GitHub release 下载 | 直连 HEAD 超时 | 走 `https://ghfast.top/https://github.com/...` 或 `gh-proxy.com`（92 MB / 32 s） |
| `winget install jdx.mise` | 源超时（`0x80072ee2`），加 `--source winget` 也不行 | 直接下 zip 解压，把 `mise.exe` + `mise-shim.exe` 放进 `%USERPROFILE%\.local\bin` |
| mise 自身版本清单 | `mise ls-remote java --json` 7 s 成功 | 正常 |
| mise 装工具 | `mise install node@22` 25 s 成功（nodejs.org 通） | 正常 |

> `mise-shim.exe` 必须和 `mise.exe` 放同一目录，否则 mise 会退回 file shim 模式并告警。

## 当前进度

- **M0 骨架**：主题 token、侧栏 5 项、页面区、深/浅色（`s.LightDark`，切主题不重建视图树）✅
- **M1 只读**：mise 定位、`ls` / `ls-remote` / `outdated` 解析、总览 4 个指标 ✅
- **M1 工具页**：`ui.Split` 左列表 + 版本表（当前生效 / 未安装 / 请求版本 / 来源）✅
- **M2 安装**：选版本（可搜索）→ 命令 + `--dry-run` 预览 → 流式执行 → 完成后自动刷新 ✅
- **M2 切换/卸载**：设为全局、设为项目…（系统目录选择器）、卸载（确认面板写明"卸载不改配置"+ 一键从配置移除）✅
- **M2 取消**：运行中显示「停止」，取消走 context，超时另有 `taskkill /T /F` 兜底 ✅
- **设置页**：主题（跟随系统/深色/浅色，`mygo.Theme.SetSource`）、mise 路径与版本、重新检测、诊断命令（`current` / `which` / `env -J` / `settings ls`）✅
- **mise 路径手动指定**：自动检测之外可「浏览…」选 exe、直接输入、或「恢复自动检测」；非法路径会被拒绝并提示，设置写入 `settings.json` ✅
- **M3 项目页**：添加扫描目录（记进 `%APPDATA%\mise-gui\settings.json`）→ 递归找配置（跳过 node_modules/.git/target 等，深度 6、上限 5000 项）→ 每个候选目录 `mise ls --project --json`（并发 4）→ 与全局比对，覆盖项用 accent 色 → 卡片网格 + 资源管理器打开 ✅
- **项目卡片直接换版本**：卡片上「调整版本」展开已安装版本列表，点一个即走 `mise use --path` 的命令预览与确认（只列已安装版本，未安装的不出现）✅
- **M4 打包**：图标（`resources/icon.png`，脚本 `scripts/make_icon.py`）、版本号、单实例、`go tool mygo build` → `mise-gui-go.exe` 15.9 MB + 安装包 5.1 MB ✅
- **操作历史**：每次写操作（成功/失败）记进 `%APPDATA%\mise-gui\history.json`，总览页显示最近 5 条，设置页可清空 ✅
- **配置页（v0.2）**：左列全局/各项目的 `mise.toml` → `ui/editor` 编辑（TOML 高亮）→ 保存前逐行 diff（`internal/diff`，LCS；`+` 绿 / `-` 红）→ 确认才写盘 → 写操作记进历史 ✅
- **打磨**：执行日志改成可滚动 + `FollowEnd()` 自动跟随末尾（最多显示 200 行，标题显示总行数）；项目卡片失败可「重试」（只重读该项目）；设置页显示数据目录并可打开；刷新按钮在读取时显示「刷新中…」并禁用 ✅
- **多语言（中文 / English）**：`internal/i18n` 字典（约 130 条键，两侧键集由测试强制一致）、设置页一键切换、持久化到 settings.json；切换后**整个界面即时更新**（每个页面与外壳都用 `ui.Dynamic` 包了一层，否则在 body 里读到的语言只会生效一次）✅
- **升级**：工具页「升级」= `mise upgrade <tool>`，总览「全部升级」= `mise upgrade`；都先跑 `--dry-run` 预览、输出流式、记历史 ✅
- **清理未使用**：工具页「清理未使用」→ `mise ls --prunable` 先列出来 → 确认后 `mise prune --tools` ✅
- **首次运行指导**：找不到 mise 时整个界面换成引导页——安装命令 + 一键复制（真剪贴板，测试断言过）+「重新检测」+「打开安装文档/下载页」，并提示中国大陆可用 zip 手动安装 ✅
- **细节**：安装列表标记「已安装」避免重复安装；失败的操作在总览最近记录里直接显示 mise 的原因 ✅

## 单实例：一处与规格书不同的实现

规格书原本让 MyGo 的 `RequestSingleInstanceLock` 负责，但实测 **v1.0.0-beta.12 在 Windows 上不工作**：
它没建立交接用的 socket，第二次启动会卡在锁的等待循环里（出现两个进程、但没有第二个窗口）。

现在 Windows 用命名互斥体 `Local\mise-gui-single-instance` 把关（`internal/single`），第二次启动立即退出；
非 Windows 分支仍走 MyGo 的 lock + `OnSecondInstance`。实测：双击两次 → 进程数保持 1。

## 扫描是怎么走的

`internal/project` 只读文件系统（不启动进程），返回「哪些目录带 mise 配置」；
`internal/store` 再对每个目录跑一次 `mise ls --project --json`，并和 `mise ls --global --json` 比对：
请求版本不同就是「覆盖」。打包时也有单元测（临时目录树）与真机集成测（真 mise，0.16 s）。

实测：`D:\work` 共 1075 个目录，纯文件系统扫描 **154 ms**；带项目的临时树一次扫描 + 覆盖判定 **0.16 s**。

压测（`internal/project/stress_test.go`）：**200 个项目 / 4200 个文件，文件系统扫描 45 ms**；
覆盖判定 40 个项目 × 60 ms 延迟实测 **618 ms**（4 并发；串行需 2.4 s），说明并发上界生效。

## 写操作的规矩

任何会改变本机的命令（install / use / uninstall）都先走 `Prepare`：

1. 显示完整命令；
2. 跑一次同命令 `--dry-run`，把 mise 的真实输出贴在下面；
3. 用户点「确认执行」才真正运行，输出流式进日志；
4. 完成或失败都会刷新列表 / 显示 mise 的 stderr。
- 视图测试用 `ui.NewTester`，不建窗口（见 `main_test.go`）

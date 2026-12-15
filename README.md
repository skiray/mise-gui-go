# mise gui go

Windows 与 macOS 上 mise 的图形化前端：看清本机装了哪些工具链、哪些项目覆盖了全局版本，并完成安装、切换、卸载。

改动记录：[CHANGELOG.md](CHANGELOG.md) · 项目状态/验收：[docs/PROJECT-STATUS.md](docs/PROJECT-STATUS.md) · 发布流程：[docs/RELEASE.md](docs/RELEASE.md) · 参考项目对比：[docs/feature-gap-vs-mise_gui.md](docs/feature-gap-vs-mise_gui.md)

> 早期规格书与审批报告不在本仓库内；如果它们随工作区提供，位于仓库父目录的
> `../mygo-mise-gui-spec.md` 与 `../mygo-mise-gui-spec-review.md`。
> 仓库内的当前约定以 CHANGELOG、项目状态与参考项目对比为准。

**拿到成品**：`build/windows-amd64/mise-gui-go.exe`（16.0 MB，双击即用），或
`build/mise-gui-go-0.3.0-portable.zip`（6.8 MB，解压即用）。

**macOS 成品**：`build/darwin-arm64/mise-gui-go.app`（14.7 MB，ad-hoc 签名，可直接打开；正式分发需要 Developer ID 签名与公证，见 [docs/RELEASE.md](docs/RELEASE.md) 的 macOS 发布小节）。

## 参考项目：likaia/mise_gui

本项目的界面照着 [likaia/mise_gui](https://github.com/likaia/mise_gui) 做——一个用 Flutter 写的 mise 图形前端（Dart，MIT 协议）。布局、配色与交互对齐它：浮动侧栏卡片、系统信息卡、带图标与箭头的指标卡、最近活动流；图标同用 [Lucide](https://lucide.dev)。

只参考了界面布局与交互设计，没有使用其源码，本项目全部代码独立实现。功能层面与它的逐项对比（哪些有、哪些部分有、哪些多出来）见 [docs/feature-gap-vs-mise_gui.md](docs/feature-gap-vs-mise_gui.md)。

## 发布说明

- 当前提供 **便携版**，解压即可运行，不需要 Go/Node 等运行时。
- 默认本机构建出的安装包 `mise-gui-go-setup-0.3.0-amd64.exe` **未签名**，可能被系统拦下；
  正式发布通过 `scripts/release.ps1` 提供代码签名证书后签名（见 [docs/RELEASE.md](docs/RELEASE.md)）。
- **应用自身更新（0.2.0 起）**：读取 Gitee 最新发行版的
  `update-windows-amd64.json`；需要先按发布流程上传更新清单与更新包。
- 需要 Windows 10/11 x64 或 macOS 13+、mise；安装/升级工具时需要网络。
- 数据保存在 `%APPDATA%\mise-gui\`（macOS 为 `~/Library/Application Support/mise-gui/`）：`settings.json`（主题、语言、mise 路径、扫描目录）、`history.json`（操作历史，最多 200 条，每个输出流最多保存 32 KiB）。
- 出问题时运行 `mise-gui-go.exe --version`，会打印应用版本、MyGo 版本和平台。

## 从零到能用（三分钟）

```powershell
# 1. 装 mise（装过就跳过；winget 不通时用 zip 手动装，见下）
winget install --id jdx.mise --exact

# 2. 打包并取走便携版（开发者）；使用者直接解压 mise-gui-go-0.3.0-portable.zip
go tool mygo build
pwsh -File scripts/package-portable.ps1

# 3. 双击 mise-gui-go.exe
```

macOS：

```sh
curl https://mise.run | sh          # 或 brew install mise
go tool mygo build -skip-dmg        # 产出 build/darwin-arm64/mise-gui-go.app；去掉 -skip-dmg 会顺带生成 .dmg
open build/darwin-arm64/mise-gui-go.app
```

第一次打开时：

1. 若提示「未检测到 mise」→ 按引导装上，点「我已安装，重新检测」；
2. 总览页看到 mise 版本与已装工具 → 说明读到了；
3. 到「工具」页点「安装新工具」，输入 Tool/Version（例如 `redis` / `8.12.2`）装第一个工具（会先显示命令与 `--dry-run` 结果）；
4. 到「项目」页添加一个代码目录 → 「开始扫描」→ 卡片会标出哪些项目覆盖了全局版本。

**winget 装不上时**（中国大陆常见）：从 <https://github.com/jdx/mise/releases> 下 Windows x64 zip，
把 `mise.exe` 和 `mise-shim.exe` 一起放进 `%USERPROFILE%\.local\bin`，再回到应用点「重新检测」。

## 界面截图

![总览](docs/preview-dashboard.png)

![工具页](docs/preview-tools.png)

![项目页](docs/preview-projects.png)

![配置页](docs/preview-config.png)

![设置页](docs/preview-settings.png)

![首次运行指导](docs/preview-setup.png)


## 环境

| 依赖 | 版本 | 本机位置 |
|---|---|---|
| Go | ≥ 1.27.3 | `C:\Program Files\Go\bin`（机器级 PATH 已包含，**旧终端要重开**） |
| MyGo | v1.0.0-beta.12（`go.mod` 里用 `tool` 指令锁定） | 由 `go tool mygo` 提供 |
| mise | 2026.12.6 | `C:\Users\user\.local\bin\mise.exe` |

macOS 已在 macOS 27.2.1 / arm64、Go 1.27.5、mise 2026.12.6 上验证（定位、系统信息、取消、测试与构建）。

## 常用命令

```powershell
go tool mygo dev      # 开发模式（热重载）
go tool mygo build    # 打包到 build/<平台>/（Windows: windows-amd64；macOS: darwin-arm64）
go test ./...         # 单元测试 + 视图测试（不建窗口）
go tool mygo vet      # go vet + 原生 UI 检查（必须 0 报告）
pwsh -File scripts/package-portable.ps1   # 生成便携版 zip
pwsh -File scripts/release.ps1            # 测试 + 构建 + 签名 + 发布到 Gitee 发行版
pwsh -File scripts/check-single-instance.ps1  # 升级 MyGo 后人工验收单实例
```

会真正执行 `mise install` / `use` / `upgrade` 的验收测试默认跳过，需要显式设置 `MISE_GUI_ACCEPTANCE=1`（PowerShell：`$env:MISE_GUI_ACCEPTANCE = "1"`）。它们会改动本机 mise 的安装目录。

## 目录

```
main.go                 窗口、路由入口
internal/mise/          mise 进程封装与 JSON 解析（全项目唯一允许 os/exec 的包）
internal/store/         应用状态（signal 按视图/更新/安装/配置/项目/诊断/历史分组）+ 读取与动作
internal/view/theme/    设计 token（颜色都是 s.LightDark 成对定义）
internal/view/shell/    侧栏 + 页面区
internal/view/pages/    各页面
scripts/                打包、发布、单实例验收脚本
docs/                   状态、发布流程、对比、截图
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
- **M4 打包**：图标（`resources/icon.png`，连笔 Mgg 标记，脚本 `scripts/make_icon.py`）、版本号、单实例、`go tool mygo build` → `mise-gui-go.exe` 16.0 MB + 安装包 5.4 MB；`scripts/release.ps1` 负责签名、便携包与 Gitee 发行版，更新/签名密钥流程见 [docs/RELEASE.md](docs/RELEASE.md) ✅
- **操作历史**：每次写操作（成功/失败）记进 `%APPDATA%\mise-gui\history.json`（每个输出流最多保存 32 KiB，保留首尾并标注省略），总览页显示最近 5 条，设置页可清空 ✅
- **配置页（v0.2）**：左列全局/各项目的 `mise.toml` → `ui/editor` 编辑（TOML 高亮）→ 保存前逐行 diff（`internal/diff`，LCS；`+` 绿 / `-` 红）→ 确认才写盘 → 写操作记进历史 ✅
- **打磨**：执行日志改成可滚动 + `FollowEnd()` 自动跟随末尾（最多显示 200 行，标题显示总行数）；项目卡片失败可「重试」（只重读该项目）；设置页显示数据目录并可打开；刷新按钮在读取时显示「刷新中…」并禁用 ✅
- **多语言（中文 / English）**：`internal/i18n` 字典（约 130 条键，两侧键集由测试强制一致）、设置页一键切换、持久化到 settings.json；切换后**整个界面即时更新**（每个页面与外壳都用 `ui.Dynamic` 包了一层，否则在 body 里读到的语言只会生效一次）✅
- **升级**：工具页「升级」= `mise upgrade <tool>`，总览「全部升级」= `mise upgrade`；都先跑 `--dry-run` 预览、输出流式、记历史 ✅
- **清理未使用**：工具页「清理未使用」→ `mise ls --prunable` 先列出来 → 确认后 `mise prune --tools` ✅
- **首次运行指导**：找不到 mise 时整个界面换成引导页——安装命令 + 一键复制（真剪贴板，测试断言过）+「重新检测」+「打开安装文档/下载页」，并提示中国大陆可用 zip 手动安装 ✅
- **细节**：安装列表标记「已安装」避免重复安装；失败的操作在总览最近记录里直接显示 mise 的原因 ✅
- **0.2.0 稳健性**：项目扫描单目录达到 5000 项上限时返回 `ErrLimitReached`，不再静默截断；结构化设置校验与占位页接入中英文；`store.App` 信号按领域拆为内嵌子状态；历史输出按字节限额保存 ✅
- **0.3.0 macOS 适配**：mise 定位（PATH → `~/.local/bin` → `/opt/homebrew/bin` → `/usr/local/bin`，不再拼 `.exe`）、系统信息卡（`sysctl`/`statfs` 读版本、CPU、内存与数据卷磁盘）、取消时杀整个进程组、平台化安装命令与引导文案；跨平台测试与真机验收门禁同步修正。本机 macOS arm64 上 `go test ./...`、`go vet ./...`、`go tool mygo vet`、`go tool mygo build -skip-dmg` 与 `.app` 启动冒烟通过 ✅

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

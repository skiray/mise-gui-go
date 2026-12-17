# Changelog

版本号与 `mygo.json` 保持一致（当前 `0.3.0`）。日期为本地时间（Asia/Shanghai）。

## 0.3.0 · 2026-12-15

### 短窗保存回归修复（2026-12-17）

#### 修复

- **短窗下配置页无法确认保存**：配置编辑器固定了 420 DIP 最小高度，编辑后打开 diff 确认栏会把「确认写入」「取消」挤出 960×640、960×700、1280×640 的窗口底边。编辑器改为填满剩余空间，不再设固定地板；在最小窗口和长 diff 下，确认栏与按钮都留在窗内。

#### 工程

- **布局回归测试补到保存确认状态**：`TestLayoutPanesKeepChromeInSight` 覆盖 960×640、960×700、1280×640 与默认 1280×820，模拟编辑后点击「保存」并检查确认栏各元素在窗口四边内；回退修复可复现 3 个短窗尺寸的越界。工具页改用唯一锚点，避免 `tools.title` 命中侧栏同名导航。

### macOS 适配（2026-12-15）

#### 修复

- **找不到 mise**：定位候选按平台拆分（`platform_windows.go` / `platform_unix.go`）。macOS 依次尝试 PATH、`~/.local/bin/mise`、`/opt/homebrew/bin/mise`、`/usr/local/bin/mise`，不再拼 Windows 的 `.exe` 路径；Windows 原有候选不变。
- **系统信息卡为空**：新增 `sysinfo_darwin.go`，用 `sysctl` 读 macOS 版本、Build、CPU、内存，用 `statfs` 读数据卷磁盘；可用内存为 free/speculative/purgeable/inactive 页的估算。非 Windows、非 macOS 仍走原兜底。
- **取消不杀进程树**：Unix 上 mise 命令以独立进程组启动（`Setpgid`），取消或超时后 `kill(-pid, SIGKILL)` 结束整棵进程树；新增 `TestCancelKillsProcessTree`。
- **安装引导写死 Windows**：引导页命令按平台给出（macOS/Unix 为 `curl https://mise.run | sh`，Windows 仍为 winget）；手动安装说明拆分为 `setup.manualWindows/Mac/Unix`；设置页路径占位符与“未检测到 mise”提示也按平台生成。
- **`mygo vet` 报 3 处视图读取**：工具页安装面板和外壳页切换改由 `ui.Show` / `ui.Dynamic` 直接跟随信号（narrow-window 改动引入），恢复 0 报告。

#### 工程

- **跨平台测试**：`version_test` 改按 `runtime.GOOS`；settings 往返测试用本机绝对路径；盘符/UNC/卷根断言按 GOOS 分支；真机 `install`/`use` 验收测试统一要求 `MISE_GUI_ACCEPTANCE=1`，`waitFor` 增加显式超时（真机读取 60s）；新增 macOS 定位、sysinfo 与进程树测试。
- **本机验收（macOS 27.2.1 / arm64）**：`go test ./...`、`go vet ./...`（darwin 与 `GOOS=windows`）、`go tool mygo vet`、`go tool mygo build -skip-dmg` 通过；`build/darwin-arm64/mise-gui-go.app`（14.7 MB，ad-hoc 签名，最低 macOS 13.0）`--version` 与启动冒烟通过，二次启动立即退出、首实例保持运行。完整 `mygo build` 的 DMG 步骤在本会话沙箱中被 `hdiutil` 拒绝（“操作不被允许”）。
- **CI**：`test.yml` 增加 `macos-latest` job（test / vet / mygo vet / mygo build -skip-dmg）。

### 界面与弹性布局（2026-12-15）

#### 修复

- **窄窗口下的横向溢出**：工具页详情头的一行五个按钮（合计约 554 DIP）在详情栏只有约 290 DIP 时整体溢出到窗口外，"卸载整个工具"右缘到了 1280 DIP；仪表盘四张指标卡各 `MinWidth(180)`，需 768 DIP 而内容区只有 612 DIP，"mise 版本"同样越过右缘。操作行改为可换行布局，指标卡改用 `s.Columns(s.RepeatAutoFit(s.Fr(1).Min(220)))` 网格（窄窗 2×2、宽窗四连排），项目卡片改用 `RepeatAutoFit(Fr(1).Min(320))` 网格。
- **中文标签被压成竖排**：版本行的「当前生效」「请求 1」徽标在窄栏里被压成 28×68 与 12×48 的竖条——中文没有空格可断，一个字一行。徽章与计数加 `NoShrink`/`NoWrap`，短标签不再被挤压。
- **确认条在折叠线以下**：总览页点「全部升级」后，确认/取消栏排在指标卡之后，y=812 而窗口只有 800 高，用户以为没反应。项目页同理。确认栏移到页面顶部。
- **配置页面板塌陷**：配置页在滚动容器里 `Height(Fill)` 会塌陷，文件列表与编辑器面板不占视口高度，页面下方一大片空白。配置页与工具页一样移出滚动容器，各自内部滚动；编辑器改用 `Grow(1)`。
- **窄窗口下的页头**：外观切换器把页面标题挤成竖排；页头改为可换行，标题加 `NoShrink`/`NoWrap`。
- **工具页高度**：版本列表把分栏撑到 3685 DIP 高（远高于窗口），两栏各自滚动，工具页占满视口高度，分栏拖动限制在 180–460 DIP。

#### 工程

- **布局回归测试**：新增 `internal/view/shell/layout_test.go`，五个测试覆盖 960/1100/1280/1600 四种宽度下的五个页面与四个对话框——无元素越过窗口右缘、无标签被压成竖排、确认条在指标卡之上且不在折叠线下。每个测试都回滚修复验证过能复现对应缺陷。

### macOS 可移植性调查（2026-12-15）

- **调查，未改动代码**：macOS 的交叉编译与打包已验证可行——`darwin/arm64`、`darwin/amd64` 均编译通过，`go vet` 在 darwin 下零报告，`mygo build -platform darwin/universal` 从 Windows 上成功产出 `mise-gui-go.app`（30.4 MB）。但运行时仍有四处平台假设：找不到 mise（`locate.go` 用 `LOCALAPPDATA`/`USERPROFILE` 拼 `.exe` 路径）、仪表盘系统卡只有架构（`sysinfo_other.go` 只返回 `Arch`）、取消操作只杀父进程不杀进程树、引导页文案写死 winget。分发还需 Developer ID 签名与公证。这四处假设随后在 2026-12-15 的「macOS 适配」小节中修复。

### 隐私清理（2026-12-15）

- **文档与脚本脱敏**：去掉文档里的真实用户目录与本地绝对路径；Logo 生成脚本改用仓库相对路径和系统临时目录。
- **截图与夹具已脱敏**：`docs/preview-*.png` 均为合成数据（`/Users/you/work`、`C:\Users\user` 等占位），testdata 夹具同样不含真实路径。这批脱敏由本日的历史改写一次完成（改写覆盖了已有提交），因此不出现在当日任何常规提交的 diff 里；设置页「关于」行也改为读取当前版本号，不再写死 v0.1.0。
- **历史重写**：提交历史中的相同路径字符串与作者/提交者个人邮箱一并替换为脱敏值（GitHub noreply）。
- **复查（2026-12-17）**：发现 2026-12-16 的两笔新提交再次带入个人邮箱，已重写为 GitHub noreply，并连同本次修复提交重新同步 Gitee 与 GitHub。

## 0.2.0 · 2026-12-14

### 稳健性与发布准备（2026-12-14）

- **扫描上限不再静默截断**：单个目录一次达到 5000 项时 Walk 直接返回，此前不会设置截断标记，项目页因此拿不到“结果可能不完整”的提示。现在条目循环触顶即返回 `ErrLimitReached`，并补了单目录超限的回归测试。
- **历史记录体积有界**：`history.json` 每个输出流最多保存 32 KiB，保留开头与结尾并标注省略字节数；实时日志面板不受影响。新增裁剪、UTF-8 边界与记录路径测试。
- **校验与占位文案双语**：结构化设置的 7 条校验错误和未知页面的占位文案接入 `internal/i18n`，英文界面下不再出现中文。
- **状态拆分**：`store.App` 的百余个信号按视图/更新/安装/配置/项目/诊断/历史拆成内嵌子状态（`state_*.go`），`app.Field` 选择器和页面代码不变，`app.go` 从约 675 行降到约 400 行。
- **发布链路**：`mygo.json` 配置 Gitee `releases/download/latest` 更新源与更新公钥；新增 `scripts/release.ps1`（测试 → 构建 → 可选签名 → 便携包 → 生成并上传更新文件到 Gitee 发行版）、`.github/workflows/release.yml` 和 `docs/RELEASE.md`。更新私钥不进仓库：生成在本机默认路径 `%APPDATA%\mygo\update-keys\mygo-update.key`，CI 通过 `MYGO_UPDATER_PRIVATE_KEY` 注入。
- **文档**：README、项目状态与版本号对齐 0.2.0；补充发布流程、更新源与轮询/扫描边界的说明。

### 品牌化（2026-12-14）

#### 功能

- **MGG 标识**：新增手写连笔「Mgg」原创标记——应用图标重绘（`resources/icon.png` + `scripts/make_icon.py`），侧栏品牌区字母「m」换成标记（`internal/view/icons/svg/mgg-mark.svg`，随主题变色）；矢量源、透明 PNG 与生成脚本入 `resources/logo/`，README 同步。

### 缺陷修复轮（2026-12-13）

#### 修复

- **失败原因被警告顶掉**：`MiseError` 不再只取 stderr 第一行。mise 先打印 WARN（缓存目录写不进、purgatory 清理失败），真正原因在其后的 `mise ERROR` 行——安装 golang 失败时横幅只显示 "tool purgatory cleanup failed: 拒绝访问"，看不到真实失败。现在优先取 `mise ERROR` 行（丢掉 `Version:` / `Run with --verbose` 尾巴，最多三行），没有 ERROR 行时退到最后一条有效输出，只剩警告时才显示警告；完整 stderr 仍进历史详情。
- **测试隔离**：跑 `go test` 不再覆盖真实的 `%APPDATA%\mise-gui\settings.json` / `history.json`——此前 7 个执行写操作的测试没有设置临时路径，`projects_test.go` 还在 `SetSettingsPath` 之前调用了 `AddScanDir`；store 与 pages 包加 `TestMain` 兜底（重定向 `APPDATA`/`XDG_CONFIG_HOME`），真机集成测试加 `MISE_STATE_DIR`，不再往 `~/.local/state/mise/tracked-configs` 留悬挂记录。
- **总览页确认栏**：「全部升级」「升级 mise」暂存动作后，确认/取消栏直接出现在总览页，不再要用户自己切到工具页才能确认；同时修复「全部升级%!(EXTRA string=)」标题（无占位符的文案不再传参）。
- **CRLF 配置**：编辑器取文本改走 `Buffer.WriteTo`——CRLF 文件不再打开即显示整文件差异、不再把整个文件重写成 LF；补回归测试。
- **结构化设置**：TOML 改写改为按行原位更新——值没变的键一行不动（行尾注释保留）、未管理的键与顺序保持原位；解析剔除行尾注释（`"30s" # half a minute` 不再被折进值）；`http_timeout`/`fetch_remote_versions_timeout` 增加时长格式校验；文件是 CRLF 时改写保持 CRLF。
- **扫描停止**：覆盖读取阶段点「停止」保留上一次的项目卡片，不再把所有卡片标成 "context canceled"。
- **后台协程信号**：7 处在 `go func()` 里读 MyGo 信号（`a.T()`、`Peek` 等）全部改为进入协程前取值——信号不是线程安全的，dry-run 每次暂存都会踩到。
- **Java 推荐版本**：按版本串里第一段数字分组（`temurin-21.0.5` 与 `zulu-21.0.6` 同属 21 线），发行版前缀不再参与比较；预发布版本从推荐中排除。用真实 `ls-remote java` 夹具回归。
- **操作报错不再被轮询冲掉**：写操作失败进独立的 `ActionError` 横幅，总览 5 秒后台轮询只更新读取结果；后台轮询同时改为静默（不再每 5 秒闪一次「刷新中…」）。
- **诊断面板**：四个诊断命令带请求 ID，先点的慢命令不再覆盖后点命令的输出。
- **超长输出行**：读取器超过 4 MB 的单行丢弃并提示，随后继续读取——此前 reader 停止消费导致管道塞满、子进程挂死直到超时且一行都拿不到。
- **暂停的子目录**：向扫描根添加父目录不再悄悄恢复已暂停的子树（扫描器支持跳过目录）；扫描触达 5000 项上限时提示"结果可能不完整"而不是静默截断。
- **配置页**：第一次保存创建文件后，列表的「未创建」徽标即时消失；diff 预览超过 500 行显示"还有 N 行未显示"而不是悄悄截断。
- **清空历史**：先弹确认对话框再清空，一键点击不再直接抹掉全部操作记录。
- **杂项**：`self-update` 操作历史有本地化文案；结构化设置的两条错误接入双语；删除无调用方的 `RunInstall`；`filteredRemote` 合并两个相同分支；`conf.d` 目录必须真的含 `.toml` 才算项目。
- **配置页编辑器**：未暂存改动时编辑器不再塌成一条细线（滚动容器里补最小高度）。
- **设置页**：补上缺失的 `settings.aboutLine` 文案键，关于卡片不再显示键名。

#### 工程

- 回归测试 +26：stderr 错误行提取（警告在前、进度条重绘、无 ERROR 行回退）、横幅取 mise 原因而非警告、CRLF 保存、TOML 原位改写/行尾注释/时长校验、扫描停止、暂停子目录、Java 夹具、操作报错存活、静默轮询、总览确认栏、未创建徽标、清空确认、截断输出、扫描上限等。
- 测试隔离兜底：store/pages 包 `TestMain` 重定向配置目录，集成测试重定向 `MISE_STATE_DIR`。

### 修复轮（2026-12-12）

#### 修复

- **语言设置在重启后丢失**：`LoadSettings` 先加载语言再应用主题，避免 `ApplyTheme` 保存设置时把默认 `zh` 写回；补第三次启动的回归测试。
- **卸载并从配置移除**：`unuse` 改为按请求版本、指定 `--path` 或 `--global`，并带 `--no-prune`，不再依赖启动目录、不再移除该工具的所有请求。
- **真实升级验收测试**：只有设置 `MISE_GUI_ACCEPTANCE=1` 时才下载并升级，默认 `go test ./...` 不再修改本机工具。
- **Windows 第二次启动**：命名互斥体之外增加命名事件，第二实例通知第一实例恢复/显示/聚焦窗口。
- **取消按钮**：命令与项目扫描使用各自的取消函数，停止扫描不会清掉正在执行命令的取消函数。
- **异步结果串台**：dry-run 预览、远端版本列表、可清理列表都带请求 ID，旧请求的迟到结果会被丢弃。
- **配置覆盖率**：扫描支持 `mise/config.toml`、`.mise/config.toml` 及 `.local` 变体，配置页也接受这些路径和 `.mise.local.toml`。
- **创建全局配置**：配置页打开不存在的文件时使用空缓冲区，保存时创建文件和父目录。
- **安装面板**：“取消”同时清掉已选版本，点“执行”不会再绕过确认直接安装。
- **读取目录**：mise 默认在用户主目录运行，避免从项目目录启动时把项目版本混进全局总览。
- **mise trust**：项目读取报 untrusted 时，卡片提供“信任此配置”，执行后自动重扫该项目。
- **历史记录**：upgrade / prune / trust 也有本地化文案。
- **历史详情**：总览最近活动与设置页历史列表都可点开详情，显示命令、成功/失败/取消、时间、错误和完整 stdout/stderr；`history.json` 同时保存这些字段。
- **写盘**：设置、历史和 mise.toml 改为临时文件 + 替换，降低崩溃时截断文件的概率。
- **mise 本体更新**：仪表盘新增 GitHub 更新检查 + `mise self-update --yes` 一键升级。
- **自动刷新**：仪表盘 5 秒轮询；项目/配置页检测到文件变化后重读。
- **结构化配置**：配置页新增运行时设置、代理、Java 别名对话框，带输入校验，结果进入原有 diff/确认流程。
- **卸载整个工具**：工具页可一次移除工具的全部安装版本并移除全局配置。
- **远端版本建议**：安装面板按大版本线推荐最新版本（≤5 条），并显示 rolling 徽章。
- **确认面板**：补齐复制命令、后续命令、影响文件。
- **项目扫描根**：支持启用/暂停、父子目录去重、危险目录确认。
- **锁文件清理**：命令失败后清理 mise 新增或报错点名的 lockfile。
- **历史元数据**：补充 exitCode、durationMs、level、stdout/stderr 摘要。
- **安装新工具**：工具页新增“安装新工具”对话框（Tool/Version、远端候选、安装并设全局）；版本列表限制高度并可滚动，选中版本后自动收起；dry-run 结束前禁止确认，失败时提示缺少 C 编译器/make。
- **诊断命令**：设置页新增 `mise current` / `which` / `env -J` / `settings ls --json-extended` 面板。
- **应用更新**：接入 MyGo Updater；发布版配置 `mygo.json` 的 `updates` 后可用。

#### 工程

- 增加 Windows CI：`go test ./...`、`go vet ./...`、`go tool mygo vet`、`go tool mygo build`。
- 清理未使用的 client 字段、取消包装、远端列表死代码、重复注释和旧命名文档。

## v0.1.0 · 2026-12-12

第一个可用版本：Windows 上 mise 的图形化前端，GUI 只包装 mise CLI，不实现版本管理引擎。

### 功能

- **界面**：按参考项目 [likaia/mise_gui](https://github.com/likaia/mise_gui) 重做——浮动侧栏卡片（品牌、技术栈胶囊、图标+两行导航、版本号）、右上角主题分段控件、渐变网格背景、总览的「当前系统」卡（系统版本/处理器/内存/磁盘/mise 占用）、带图标与箭头的指标卡、最近活动流（状态点 + 时间 + 命令 + 查看全部）；图标统一用 Lucide
- **首次运行指导**：没装 mise 时整屏换成引导页——安装命令一键复制、重新检测、打开文档/下载页，并给出中国大陆可用的 zip 手动安装方式
- **总览**：mise 版本、已装工具、可升级数量（含未被配置请求的版本）、占用空间（mise 安装目录大小，进页面时异步测量）；最近 5 条操作记录；可升级时一键全部升级；扫描过项目后显示覆盖摘要
- **工具页**：左列表 + 版本表（当前生效 / 未安装 / 请求版本 / 来源），版本搜索，安装新版本、升级、清理未使用、设为全局、设为项目、卸载
- **写操作**：一律先显示完整命令 + 真实 `--dry-run` 输出，确认后才执行；输出流式进日志（可滚动、自动跟随末尾），支持中途停止（context + `taskkill /T /F` 兜底）
- **项目页**：添加扫描目录 → 递归找 mise 配置（跳过 node_modules/.git/target 等，深度 6、上限 5000 项）→ 每个目录 `mise ls --project --json`（并发 4）→ 与全局比对标记覆盖；卡片可打开所在文件夹，失败可单独重试；卡片上「调整版本」可直接选已安装版本写入该项目的 `mise.toml`（走命令预览与确认）
- **配置页**：编辑全局/项目的 `mise.toml`（TOML 高亮），保存前逐行 diff（`+` 绿 / `-` 红，长文件可滚动），确认才写盘
- **总览的项目覆盖摘要**：扫描过项目后，总览显示"扫描到 N 个项目，其中 M 个覆盖了全局"与前 3 个覆盖项目，并能一键打开项目页
- **设置页**：主题（跟随系统/深色/浅色）、语言（中文/English）、mise 路径与版本、数据目录、操作历史清空
- **mise 路径可手动指定**：自动检测失败或机器上有多份 mise 时，可在设置页浏览选择或用「恢复自动检测」回到默认；路径写入 `settings.json`
- **多语言**：约 130 条文案，切换即时生效并持久化
- **持久化**：`%APPDATA%\mise-gui\settings.json`（主题、语言、扫描目录）、`history.json`（操作历史，最多 200 条）
- **细节**：安装列表标记「已安装」避免重复安装；失败的最近操作直接显示 mise 的错误首行；同一版本来自两个 backend 时，版本行用安装目录名（如 `temurin-21.0.5`）区分
- **过滤器**：安装面板可「仅看未安装」；项目页可按项目名或路径搜索

### 工程

- `internal/mise` 是唯一允许 `os/exec` 的包：进程封装、双流读取、取消与进程树终止、JSON 解析
- 解析器全部用真机抓的夹具测试（`testdata/`，含缺失字段、空数组、请求但未安装等形态）
- 视图测试用 `ui.NewTester`，不建窗口；`go tool mygo vet` 保持 0 报告
- 打包：`mise-gui-go.exe` 15.9 MB + 安装包 5.1 MB
- 便携版分发包：`scripts/package-portable.ps1` 生成 `build/mise-gui-0.1.0-portable.zip`（exe + 图标 + 一页说明，6.7 MB），解压即可运行
- `mise-gui-go.exe --version` 打印应用版本 / MyGo 版本 / 平台，便于反馈

### 已知问题

- **MyGo v1.0.0-beta.12 的 `RequestSingleInstanceLock` 在 Windows 上不工作**（没有建立交接 socket，第二次启动会卡在锁的等待循环里）。本应用改用命名互斥体 `Local\mise-gui-single-instance`；`OnSecondInstance` 只在非 Windows 分支保留。已记录在规格书附录 D，需要作为反馈提给 MyGo。
- `mise ... --dry-run` 不校验版本是否存在，预览显示的"将安装"不代表版本可达。
- 升级/清理未在真实"过时"场景下跑完整流程（本机 node 22.x 已是最新）；代码路径与 dry-run 已验证。
  **（2026-12-12 补测：已用 node 20.11.0 → 26.15.0 跑通真实升级）**
- **安装包未能在本机验证**：`mise-gui-go-setup-0.1.0-amd64.exe` 启动后立即退出，无文件、无注册表项、无快捷方式（四种启动方式均如此）。同目录的 `mise-gui-go.exe` 可正常运行，怀疑未签名安装包被系统策略拦截。发布前需要代码签名，或在允许未签名安装包的环境复测。详见 `docs/PROJECT-STATUS.md`。

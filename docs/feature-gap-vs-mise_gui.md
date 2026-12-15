# 功能差距：mise gui go vs likaia/mise_gui

- 基准版本：`likaia/mise_gui` **master**，commit `db111d7`（2026-05-18 最后推送，Dart/Flutter 1.0.8+9，190 stars，MIT）。
- 方法：读完参考项目 `lib/` 下全部 service、models 与四个功能页（dashboard/tools/projects/config）及 shell，逐条对照本仓库 `internal/`。
- 核实：2026-12-12 重新 clone `db111d7`，并用 GitHub API 核对 stars/license/default branch；下表标注了参考代码与本项目的实际差异。
- 图例：**✅ 有**（可能实现方式不同）、**◐ 部分**、**❌ 没有**。

> 注：参考项目没有独立的「设置」页——主题等外观配置放在外壳，mise 的运行时设置放进配置页；
> 本项目多一个设置页（主题、语言、mise 路径、历史），所以下表的「设置」一节按能力对齐，不按页面位置对齐。

---

## 1. 仪表盘（总览）

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 指标卡：当前系统 / 已装工具 / 项目覆盖 / mise 版本 | ✅ | ✅ | 本项目系统卡更细（OS 名、Build、架构、CPU、内存、磁盘、mise 占用） |
| 卡片点击跳转 | ✅ | ✅ | |
| **mise 本体检查更新 + 一键升级** | ✅ | ◐ | 已做 GitHub `releases/latest` 检查 + `mise self-update --yes`；尚未探测 Homebrew / Scoop / winget 渠道 |
| 最近活动「查看全部」 | ✅ 独立弹对话框 | ✅ 设置页历史列表，可逐条点开详情 | 本项目放在设置页，参考是弹窗；两边都有详情 |
| 最近活动条数 | 3 | 5 | |
| 自动刷新 | ✅ 5 秒轮询（页面可见且 App resumed） | ✅ 仪表盘 5 秒轮询；配置文件变更时自动重读 | 项目/配置页用 5 秒轮询，不是文件系统 watcher |

## 2. 工具页

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 列表形态 | 手风琴单栏 | ✅ 左列表 + 右详情分栏 | 本项目更好用 |
| 搜索 / 隐藏已装 | ❌ 没有 | ✅ | 本项目多出 |
| 版本徽章：当前 / 已装 / 待装 / 来源 | ✅ | ✅ | 另有 backend 同名版本区分 |
| 安装已管理工具的新版本 | ✅ | ✅ | 入口在已选工具详情里 |
| **安装全新工具**（输入 Tool/Version，拉取远端候选） | ✅ 独立“安装新工具”对话框，可输入 redis 等未管理工具 | ✅ 工具页“安装新工具”对话框：Tool/Version 输入、远端候选、安装 + 设全局 | |
| **远端版本按大版本线给「最新发行版」建议（≤5 条）** | ✅ | ✅ 已加推荐版本 + rolling 过滤/徽章 | 搜索时隐藏推荐区 |
| 设全局 / 设项目 | ✅（全局用 `use --global`，项目用当前目录的 `use`） | ✅（`use --global` / `use --path` + 目录选择器） | 参考没有项目目录选择器 |
| 卸载单版本 | ✅ | ✅ | 另有「卸载并移除配置」 |
| **卸载整个工具** | ✅ `use --global --remove` + `uninstall --all` | ✅ 工具页新增“卸载整个工具” | 先 `uninstall --all`，再移除全局配置 |
| 升级单工具 / 全部升级 | ◐ 只是 `install` + `use` 拼两条 | ✅ `upgrade --inactive --bump` | 本项目更正确 |
| 清理未使用版本（prune） | ❌ | ✅ 先 `ls --prunable` 预览再删 | 本项目多出 |
| 操作确认面板 | ✅ 命令 + 影响文件 + 影响范围 + 风险提示 + 复制命令 | ◐ 命令 + 真实 `--dry-run` + 复制 + 后续命令 + 影响文件 + 卸载警告 | 风险提示仍主要是卸载场景 |
| 执行进度 | ✅ 逐命令、exit code、末 80 行 | ✅ 流式输出、可停止、可清空 | |
| **失败后清理 mise 残留锁文件** | ✅ 扫描 `mise/lockfiles/`，删掉本次新增/报错里点名的锁文件 | ✅ 命令失败后清理新增/报错点名的锁文件 | |
| 工具分类 / 描述（category、description） | ◐ 显示 category；description 在模型/服务里但页面未使用 | ❌ | |
| 远端 channel 标记（rolling / 滚动版本） | ◐ 数据模型有 rolling/channel，UI 只用于过滤建议，未直接展示 | ◐ 有「含预发布」过滤和预发布徽章，未显示 rolling channel | |
| 诊断命令 `mise current` / `which` / `env -J` / `settings ls --json-extended` | ✅ | ✅ 设置页“诊断命令”面板，带输出滚动 | |

## 3. 项目页

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 扫描根管理 | ✅ 增 / 删 / **启用·暂停** / 父子目录自动去重 / 危险目录二次确认 | ✅ 增删、启用/暂停、父子去重 | |
| **危险目录风险确认** | ✅ Windows 磁盘根、UNC 根、`/`、macOS 卷根、Linux 挂载点弹确认（不检查家目录） | ✅ 上述位置 + 家目录弹确认 | 本项目多检查家目录 |
| 扫描根持久化 | ✅ `project_scan_directories.json`，保留 `enabled` | ✅ 存在 `settings.json`，用 `disabledScanDirs` 记录暂停项 | |
| 扫描深度/数量上限 | ✅ 3 层、每根 240 目录 / 80 项目 | ✅ `project.DefaultLimits()` 为 6 层、全局 5000 项 | 参数口径不同 |
| 识别 `.tool-versions`、`.node-version` 等 | ✅ `mise.toml` / `mise.local.toml` / `.mise.local.toml` / `.tool-versions` / idiomatic 文件 | ✅ 另支持 `.mise.toml`、`.rust-toolchain`、`mise/config.toml`、`.mise/config.toml` | 本项目扫描面更宽 |
| 项目覆盖展示 | ✅ 5 列表格（项目/工具/项目版本/全局版本/扫描根） | ◐ 卡片 + 工具胶囊 | 缺「来自哪个扫描根」 |
| 只显示有覆盖的项目 | ✅ | ❌ 全列，按覆盖数排序 | 设计取舍 |
| 改项目里的版本 | ❌ 只读 | ✅ | 本项目多出 |
| 单项目重试 / 搜索 | ❌ 只有整页「重新扫描」 | ✅ | 本项目多出 |
| 打开目录 | ❌ | ✅ `ShowItemInFolder` | 本项目多出 |
| 文件监听自动刷新 | ✅ 监听全局 config + 所有项目配置，320ms 防抖 | ◐ 5 秒轮询检测配置变化后重读 | |

## 4. 配置页

这是差距最大的一页：参考以**结构化表单**为主，也提供整段文本编辑；本项目是**带 TOML 高亮的全文编辑器 + diff**。

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 全局 / 项目文件切换 | ✅ 下拉选项目 | ✅ 左侧文件列表 | |
| 全文编辑 | ✅ 但只是 TextField 整段文本 | ✅ 带 TOML 语法高亮 | 本项目更好 |
| 保存前 diff | ✅ 两步：预览变更 → 保存 | ✅ diff 着色 + 确认条 | |
| **运行时设置面板** | ✅ `http_timeout` / `fetch_remote_versions_timeout` / `http_retries` / `offline` / `terminal_progress` 五个专用控件（bool 用三态下拉，其余校验后写回） | ✅ 结构化设置对话框 | 写回原有 diff/确认流程 |
| **网络代理面板** | ✅ `http_proxy` / `https_proxy` / `all_proxy` / `no_proxy`，每项**同时写大小写两个变量** | ✅ 四组代理，大小写双写 | |
| **Java 别名映射** | ✅ `[tool_alias.java.versions]` 开关 + 一行一映射 + 重置默认 | ✅ 开关 + 多行映射 + 默认值 | |
| 分段「原始配置」折叠查看 | ✅ | ◐ 编辑器里就是原文 | |
| **输入校验** | ✅ 整数 ≥0、字符串不含空白、代理必须是 `scheme://…`、别名启用时至少 1 条 | ✅ 已实现同等校验 | |
| 未知键原样保留 | ✅ 只替换目标行 | ✅ 全文编辑天然保留 | |
| 文件监听自动刷新 | ✅ 父目录监听 + 320ms 防抖 + 父目录不存在时回溯 | ◐ 5 秒轮询检测变化后重读 | |

> 参考配置页**一个 mise 命令都不调**，纯 `File.writeAsString`；本项目同样不写 `mise config set`，这点一致。

## 5. 设置 / 外壳

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 主题 系统/浅/深 | ✅ | ✅ | |
| 语言 | ❌ 中文硬编码 | ✅ 中/英 | 本项目多出 |
| mise 路径固定 / 改路径 / 重检 | ◐ 缺失则锁导航 + 安装引导 | ✅ 设置页可选可清 | 本项目多出 |
| 侧栏折叠 / 窄屏 Drawer | ✅ 280↔112px，<980 变 AppBar+Drawer | ❌ 固定 292 | |
| 单实例 | ❌ | ✅ 命名互斥体 + 第二次启动聚焦事件 | 本项目多出 |
| 窗口尺寸约束 | ✅ 默认 1510×870，最小 960×640 | ✅ 最小 960×640（main.go） | 侧栏折叠/窄屏 Drawer 仍缺 |
| macOS 自绘标题栏 / 双击最大化 | ✅ | ❌ 仅 Windows 目标 | |
| 全局快捷键 | ❌ | ❌ | 两边都没有 |

## 6. 历史记录

| 能力 | 参考 | 本项目 | 说明 |
|---|---|---|---|
| 存储 | `gui_history.json`，上限 40 | `history.json`，上限 200 | |
| 字段 | command / timestamp / detail / **level** / **status(success·failure·canceled)** / **exitCode** / **durationMs** / **stdout** / **stderr** / 两行摘要 | kind / spec / dir / command / ok / canceled / level / exitCode / durationMs / err / stdout / stderr / 摘要 / 时刻 | 本项目用 label + Err 代替 detail；其余已补齐 |
| 详情对话框 | ✅ 命令可复制 + stdout/stderr 双面板 + 时间·exit·耗时 | ✅ 命令可复制 + stdout/stderr + 时间/状态/错误/exit/duration | |
| 「查看全部」列表 | ✅ 对话框 | ✅ 设置页历史列表（上限 200） | |
| 清空 / 筛选 / 导出 | ❌ 都没有 | ◐ 有清空 | 本项目多出（清空） |

## 7. 应用自身更新

| 能力 | 参考 | 本项目 |
|---|---|---|
| 检查新版本 | ✅ GitHub `tags?per_page=1` + 语义比较 + 取 release body | ✅ 仪表盘接入 MyGo Updater；`updates` 指向 Gitee 最新发行版（0.3.0 更新资产发布后生效） |
| 提示方式 | ✅ 启动后弹一次对话框，「稍后再说」/「前往 GitHub 下载」 | ◐ 仪表盘卡片，不自动弹窗 |
| 自动下载安装 | ❌ 都没有（点开浏览器） | ✅ MyGo Updater 支持 Ed25519 签名的自更新；发布包内置更新公钥 |

---

## 本项目比参考多出的

- 中英双语（参考中文硬编码）。
- 工具页搜索结果、隐藏已装、左列表右详情分栏。
- **真实 `--dry-run` 预览**（参考的预览是静态命令字符串，不调 mise）。
- 项目页可以改项目里的版本、可搜索、可单项目重试、可打开目录。
- 项目扫描支持 `mise/config.toml`、`.mise/config.toml` 及 `.local` 变体（参考只认根目录配置）。
- 项目卡片在 mise 报 untrusted 时提供 `mise trust` 入口。
- 配置页全文 TOML 高亮编辑器 + diff（参考是结构化表单 + 整段纯文本）。
- 历史记录上限 200（参考 40），且总览/设置页都能点开详情。
- mise 缺失时的安装引导页、单实例互斥 + 聚焦事件、命令可取消、系统信息卡更完整。

## 两边都没有（想拉开差距可以补）

- `mise untrust`（本项目只有项目页的 trust 入口，没有信任管理/撤销列表）。
- `mise tasks` 任务列表与运行。
- `mise registry` / `mise plugins` 浏览。
- `[tasks]` 段的编辑。
- 全局快捷键。

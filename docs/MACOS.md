# macOS 可移植性

调查日期：2026-12-15 · 对应版本 v0.2.0 · 提交 `0ba6d31`

## 结论

**代码与工具链层面已经在 macOS 上跑得通，运行时还有四处平台假设没改。**
本轮只做调查，没有改代码（临时探测脚本已删除）。下面的每一条都实测过，不是推测。

## 已验证可行

| 环节 | 结果 |
|---|---|
| 交叉编译 `darwin/arm64` | ✅ 23.6 MB |
| 交叉编译 `darwin/amd64` | ✅ 25.5 MB |
| `GOOS=darwin go vet ./...` | ✅ 0 报告 |
| 全部测试二进制在 darwin 下编译 | ✅ 通过（Windows 上不能执行，非缺陷） |
| `mygo build -platform darwin/universal` | ✅ 从 Windows 上成功产出 `mise-gui-go.app` 30.4 MB |
| app 包内容 | ✅ `Info.plist`、`AppIcon.icns`、`Contents/MacOS/`、`LSMinimumSystemVersion 13.0` |
| macOS 安装脚本 | ✅ mygo 生成 `install.sh`（装到 `/Applications`，无 `sudo`） |

MyGo 本身支持 macOS（AppKit + WKWebView），这层没有障碍。

## 跑起来会坏的四处

### 1. 找不到 mise（致命）

`internal/mise/locate.go` 的 `locateCandidates` 全用 Windows 变量拼路径：

```go
local := os.Getenv("LOCALAPPDATA")   // macOS 上不存在 → ""
profile := os.Getenv("USERPROFILE")  // macOS 上不存在 → ""
// filepath.Join("", ".local", "bin", "mise.exe")
```

macOS 上 mise 装在 `~/.local/bin/mise`（**没有 `.exe` 后缀**），拼出来的候选全是空路径。
结果：永远显示"未检测到 mise"，即使 mise 已装好。
`exec.LookPath("mise")` 只能救回 PATH 里有 mise 的情况。

### 2. 仪表盘系统卡几乎是空的

`internal/sysinfo/sysinfo_other.go` 只有一行：

```go
func Load() Info { return Info{Arch: runtime.GOARCH} }
```

系统名、处理器、内存、磁盘全空，"当前系统"卡在 Mac 上只剩一行架构。
需要写一个 macOS 版本：`sysctl` 读 CPU 与内存，`statfs` 读磁盘。

### 3. 取消操作杀不掉子进程

`internal/mise/proc_other.go` 的 `killTree` 只杀父进程；Windows 版用 `taskkill /T /F` 杀整棵树。
mise 下载时派生的辅助进程在取消后会残留。

### 4. 引导页文案是 Windows 的

`internal/i18n` 的 `setup.manual` 写死 winget 与 `%USERPROFILE%\.local\bin`。

## 分发还差一步

用 Mach-O 加载命令解析（`debug/macho` 不暴露 `LC_CODE_SIGNATURE` 类型，需手工解析）确认：

| slice | 签名段 | 后果 |
|---|---|---|
| `cpu=0x0100000C`（arm64） | ✅ 有 `LC_CODE_SIGNATURE` | Go 链接器的 ad-hoc 签名，Apple Silicon 上能启动 |
| `cpu=0x01000007`（amd64） | ❌ 无 | Intel Mac 上会被 Gatekeeper 拦 |

要在 Mac 上正常分发，需要 Developer ID 签名 + 公证（notarization）。
`mygo.json` 目前没有 `macos` 段，需要补：

```json
"macos": { "minimumSystemVersion": "13.0", "signingIdentity": "Developer ID Application: ..." }
```

公证需在 Mac 上用 `xcrun notarytool` 提交——只能在 Mac 上做。

## 建议的推进顺序

1. 先改上面 4 处平台假设：纯代码，不需要 Mac 机器，随时可做。
2. 签名与公证留到有 Mac 和 Developer ID 身份时再做。
3. `release.ps1` 目前只处理 Windows 产物（路径写死 `build\windows-amd64`），macOS 的打包与 Gitee 上传需要另写一份。

## 未改动的原因

本轮按要求"先不做"，只保留调查结论。改动会触及 `internal/mise`、`internal/sysinfo`、
`internal/i18n` 与发布脚本，属于独立的跨平台工作，与 v0.2.0 的 Windows 发布解耦。

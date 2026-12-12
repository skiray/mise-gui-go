# 交接说明（mise gui go · HANDOFF）

更新时间：2026-12-12 · 版本 v0.1.0

## 一句话状态

规格书 §1.3 的范围（MVP + v0.2）**全部实现并通过验收**；`mise-gui-go.exe` 与便携版分发包可直接使用；
唯一未完成项是"安装包端到端复测"，卡在**未签名安装包被本机系统拦下**，需要证书或另一台机器。

## 产物在哪

| 产物 | 路径 | 说明 |
|---|---|---|
| 便携版压缩包 | `build/mise-gui-go-0.1.0-portable.zip` | 5.7 MB，解压即用（exe + 图标 + README） |
| 可执行文件 | `build/windows-amd64/mise-gui-go.exe` | 13.6 MB |
| 安装包（未验证） | `build/windows-amd64/mise-gui-go-setup-0.1.0-amd64.exe` | 4.4 MB，NSIS，未签名 → 本机跑不起来 |
| 源码 | 本目录 | Go 模块 `mise-gui-go`，MyGo v1.0.0-beta.12 |

## 怎么开发

```powershell
go tool mygo dev        # 热重载开发
go test ./...           # 单元 + 视图 + 真机集成（部分测试要 mise）
go tool mygo vet        # go vet + 原生 UI 检查（必须 0）
go tool mygo build      # 打包到 build/windows-amd64/
pwsh -File scripts/package-portable.ps1   # 生成便携版 zip
```

依赖：Go ≥ 1.27.3（在 PATH）、mise（部分测试需要）。中国大陆网络注意事项见 README。

## 代码地图

```
main.go                 窗口、单实例、--version
internal/mise/          mise 进程封装 + JSON 解析（全项目唯一允许 os/exec 的包）
internal/project/       文件系统扫描（不启动进程）
internal/diff/          逐行 LCS 对比
internal/i18n/          zh/en 文案字典
internal/single/        单实例（Windows 命名互斥体 + 聚焦事件）
internal/store/         状态与全部动作（Load/Prepare/RunPrepared/Cancel/扫描/配置/历史/设置）
internal/view/          theme / shell / pages
testdata/               真机抓的 mise JSON 夹具（见其 README）
docs/                   验收记录、发布说明、截图
```

## 关键约定（改代码前请读）

1. **`internal/mise` 之外不许 `os/exec`**；OS 集成用 `mygo.Shell` / `mygo.Dialog`。
2. **所有写操作先 `Prepare`**：命令 + 真实 `--dry-run`，确认后才 `RunPrepared`；不要在按钮里直接执行。
3. **视图 body 只跑一次**：任何要跟随的信号，必须放进 `ui.Show`/`Dynamic`/`For` 或作为函数属性传入，否则 `go tool mygo vet` 会报（本项目被这条拦住 6 次）。
4. **升级要带 `--inactive`**，否则对"没被配置请求"的工具是空转。
5. 每个页面的语言相关文案走 `app.T("key")`，中英字典由测试强制键集一致。

## 已知问题 / 阻塞

| 问题 | 影响 | 下一步 |
|---|---|---|
| 安装包未签名被系统拦下（四种启动方式都无落盘） | 无法验证安装/卸载/开始菜单 | 需要代码签名证书，或在一台允许未签名安装包的机器上复测；见 `docs/acceptance-2026-12-12.md` |
| MyGo v1.0.0-beta.12 的 `RequestSingleInstanceLock` 在 Windows 上不工作 | 上游 bug，已用命名互斥体规避；第二次启动通过命名事件恢复并聚焦窗口 | 作为反馈提给 MyGo；升级 MyGo 后可以移回官方实现（`internal/single/single_other.go` 的写法） |
| `mise --dry-run` 不校验版本是否存在 | 预览不能承诺版本可达 | 已知限制，写进了发布说明 |

## 测试与验收

```powershell
go test ./...                 # 全绿
go tool mygo vet              # 0 报告
```

- 逐条验收证据：`docs/acceptance-2026-12-12.md`
- 与规格书的差异（含原因与代码位置）：规格书 **附录 E**
- 改动历史：`CHANGELOG.md`

## 想继续做的话

按价值排序（都不依赖签名）：

1. **真实旧版本升级全流程回归**：本机已用 `node 20.11.0 → 26.15.0` 验证过一次，可在 CI 里做成可选任务。
2. **断网超时的人工复测**：拔网线跑一次 `ls-remote`，确认 60s 超时提示符合预期。
3. **更多 backend 的真实夹具**：本机只有 node，java/python 的多 backend 场景是靠构造数据测的；抓到真实输出后替换。
4. **安装包签名接入**：写进 `mygo.json` 的 windows signing 配置，用 `go tool mygo build` 直接产出签名安装包。

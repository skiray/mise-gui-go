# 发布流程（0.3.0）

本文记录 Windows 版从版本号到 Gitee 发行版的步骤、签名/更新密钥和升级 MyGo 后的回归清单。

> 本文的自动化步骤目前只覆盖 Windows 发布；macOS 的签名、公证、DMG 与发布脚本见文末「macOS 发布（待补）」。

## 当前更新链路

- 更新源：`mygo.json` 的 `updates.url` 指向
  `https://gitee.com/Skiray/mise-gui-go/releases/download/latest`。
  MyGo 会读取 Gitee 最新发行版里的 `update-windows-amd64.json`，再按清单下载
  `mise-gui-go-<版本>-windows-amd64.tar.gz`（以及后续版本的 delta）。
- 更新公钥写在 `mygo.json` 的 `updates.publicKey`。
  与本机生成的私钥配对：
  `%APPDATA%\mygo\update-keys\mygo-update.key`（不提交，需备份到密码管理器）。
  若改用 CI，私钥内容放入 `MYGO_UPDATER_PRIVATE_KEY`。
- 更新文件由 `go tool mygo build` 在设置 `MYGO_UPDATER_PRIVATE_KEY` 后生成：
  `update-windows-amd64.json`、`mise-gui-go-<版本>-windows-amd64.tar.gz`、
  后续版本的 `*.delta`、`install.ps1` 和 `SHA256SUMS`。
  Gitee 上必须把这些文件连同安装包传到**最新**（非预发布）发行版。

## 版本与变更记录

1. 同时改 `mygo.json` 与 `version.go` 的版本号，测试
   `TestVersionMatchesMygoConfig` 会检查两者一致。
2. 在 `CHANGELOG.md` 增加 `## <版本号> ...` 小节。MyGo 会把这个小节写进更新清单的
   `notes`；没有该小节且启用了更新签名时，构建会失败。
3. 构建会生成 `build/windows-amd64/`、`build/SHA256SUMS`；
   `scripts/release.ps1` 还会调用 `scripts/package-portable.ps1` 生成便携版 zip。

## 发布命令

最简单的本地发布：

```powershell
# 私钥默认从 %APPDATA%\mygo\update-keys\mygo-update.key 读取
$env:GITEE_TOKEN = '<Gitee 私人令牌>'
$env:WINDOWS_CERTIFICATE_FILE = 'C:\secure\codesign.pfx'
$env:MYGO_WINDOWS_CERTIFICATE_PASSWORD = '<证书密码>'
pwsh -File scripts/release.ps1
```

脚本会：

1. 跑 `go test ./...` 与 `go tool mygo vet`；
2. 临时把 `windows.certificate` 写入 `mygo.json`（构建后恢复，不提交）；
3. 用更新私钥跑 `go tool mygo build`，生成 exe、安装包、更新清单、更新归档；
4. 生成便携版 zip；
5. 若发行版已存在则复用，否则用当前提交创建 `v<版本>` 的 Gitee 发行版；
6. 上传 exe、安装包、便携版 zip、`install.ps1`、`SHA256SUMS`、更新清单和归档；
   已存在的同名附件会跳过，需替换时先在 Gitee 网页删除。

本地只验证构建（不发布、不签名）：

```powershell
pwsh -File scripts/release.ps1 -NoPublish -AllowUnsigned -SkipTests
```

这个命令会生成更新文件（需要私钥）和便携包；产物未签名，只用于本机验证。

### 签名证书

`mygo.json` 平时不写 `windows.certificate`，这样本机普通构建不需要证书。
发布脚本在构建期间临时注入，MyGo 在 Windows 上用 `signtool` 签名
（需要 Windows SDK），在 Linux 上用 `osslsigncode`。
没提供证书时脚本默认失败；只有显式 `-AllowUnsigned` 才放行。
证书密码由 MyGo 从 `MYGO_WINDOWS_CERTIFICATE_PASSWORD` 读取。

## CI（GitHub Actions）

`.github/workflows/release.yml` 在推送 `v*` 标签时运行，校验
`github.ref_name == "v" + mygo.json.version`，然后在 `windows-latest` 上依次：

1. 用 `WINDOWS_CERTIFICATE`（base64 的 .pfx）解码临时证书文件；
2. 调 `scripts/release.ps1` 构建、签名、打包并发布到 Gitee。

需要配置的仓库 Secrets：

| Secret | 用途 |
|---|---|
| `WINDOWS_CERTIFICATE` | `.pfx` 的 base64（`[Convert]::ToBase64String([IO.File]::ReadAllBytes('codesign.pfx'))`） |
| `WINDOWS_CERTIFICATE_PASSWORD` | `.pfx` 密码 |
| `MYGO_UPDATER_PRIVATE_KEY` | `mygo-update.key` 的完整内容 |
| `GITEE_TOKEN` | 可写 Gitee 发行版的私人令牌（需要 repo/发行版权限） |

注意：仓库当前托管在 Gitee。GitHub Actions 只有在存在 GitHub 镜像、标签和提交已同步到
Gitee 对应提交后才可用；否则请在 Windows 本机/自托管 Windows Runner 上直接运行
`scripts/release.ps1`。给 Gitee 建发行版时标签必须已存在于 Gitee 仓库。

## 发布后检查

1. 在 Gitee 发行版页面确认 `update-windows-amd64.json` 与
   `mise-gui-go-<版本>-windows-amd64.tar.gz` 已上传，且该发行版是最新、非预发布
   （`latest` 路径依赖这一点）。
2. 打开 `https://gitee.com/Skiray/mise-gui-go/releases/download/latest/update-windows-amd64.json`
   确认返回清单 JSON，且 `version` / `url` 正确。
3. 从上一版本启动应用，在总览页点击检查更新，确认能下载并安装到新版本；
   同时确认应用内 `--version` 显示新版本。
4. 安装包：在干净环境安装、启动、卸载并检查开始菜单/注册表项。

## MyGo 升级后的回归清单

MyGo 固定在 `v1.0.0-beta.12`。升级后至少运行：

```powershell
go test ./...
go vet ./...
go tool mygo vet
go tool mygo build
pwsh -File scripts/check-single-instance.ps1   # 需要桌面会话
```

并人工确认：

- 双击两次只留下一个进程，第二次启动会把已有窗口带到前台（Windows 命名互斥体 +
  聚焦事件，`internal/single`）；
- 托盘/窗口关闭行为、深/浅色切换和语言切换正常；
- 工具安装、切换全局/项目版本、卸载、项目扫描、配置保存各走一遍；
- 更新包能被上一版本发现、验签、安装并重启（至少用预发布或测试源验证一次）。

## macOS 发布（待补）

macOS 运行时已适配，本地分包与启动方式见 README 与 [PROJECT-STATUS.md](PROJECT-STATUS.md)。
对外发布前还需要：

1. **签名与公证**：在 `mygo.json` 配置 `macos.signingIdentity`（Developer ID Application）与
   `macos.notarize`，并准备公证凭据。当前本机构建是 ad-hoc 签名，分发给其他 Mac 时会被 Gatekeeper 拦。
2. **验证完整应用包与 DMG**：在正常桌面会话运行 `go tool mygo build`
   （或 `-platform darwin/universal` 出通用包），确认 `build/mise-gui-go-<版本>-arm64.dmg`
   能生成、挂载、拖入 Applications 并启动；本轮在受限会话里 `hdiutil create` 被拒绝，未完成验证。
3. **扩展发布脚本**：`scripts/release.ps1` 与 `.github/workflows/release.yml` 目前只处理 Windows 产物。
   需要另写或在脚本里补 macOS 分支：构建 → 签名/公证 → 打包 → 上传 Gitee 发行版，
   并附上 `MYGO_UPDATER_PRIVATE_KEY` 生成的 `update-darwin-arm64.json` 等更新文件。
4. **验证更新链路**：从上一版本在 macOS 上检查更新、验签、下载、重启，确认 Gitee 的 darwin 更新清单可达。

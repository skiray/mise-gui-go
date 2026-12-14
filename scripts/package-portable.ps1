# 打一个便携版分发包：exe + 图标 + 一页说明，压成 zip。
#
# 用法（仓库根目录 = mise-gui/）：
#   pwsh -File scripts/package-portable.ps1
# 先跑 go tool mygo build，脚本只负责收集与压缩。

$ErrorActionPreference = 'Stop'

$root    = Split-Path -Parent $PSScriptRoot
$version = (Get-Content (Join-Path $root 'mygo.json') -Raw | ConvertFrom-Json).version
$bin     = Join-Path $root "build\windows-amd64"
$exe     = Join-Path $bin 'mise-gui-go.exe'

if (-not (Test-Path $exe)) {
    throw "没有找到 $exe，先跑 go tool mygo build"
}

$stage = Join-Path $root "build\mise-gui-go-$version-portable"
if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
New-Item -ItemType Directory -Force -Path $stage | Out-Null

Copy-Item $exe (Join-Path $stage 'mise-gui-go.exe')
$icon = Join-Path $bin 'icon.png'
if (Test-Path $icon) { Copy-Item $icon (Join-Path $stage 'icon.png') }

$readme = @"
mise gui go $version · 便携版
================================

怎么用
------
1. 把 mise-gui-go.exe 放在你想放的位置（不需要安装，不需要管理员权限）。
2. 双击运行。如果本机还没装 mise，界面会显示安装引导。

需要什么
--------
- Windows 10/11 x64
- mise（应用会引导安装：winget install --id jdx.mise --exact，
  或下载 zip 把 mise.exe 与 mise-shim.exe 放进 %USERPROFILE%\.local\bin）
- 安装/升级工具时 mise 需要联网

数据放在哪
----------
%APPDATA%\mise-gui\settings.json   主题、语言、mise 路径、扫描目录
%APPDATA%\mise-gui\history.json    操作历史（最多 200 条，每个输出流最多 32 KiB）

删除该文件夹即恢复初始状态。

查版本
------
mise-gui-go.exe --version

已知问题
--------
- 通过 scripts\release.ps1 并配置证书后才签名安装包；未签名时系统可能拦下，请用这个便携版。
- 双击多次只会有一个进程（应用自己做了单实例保护）。
- 应用更新读取 Gitee 最新发行版的 update-windows-amd64.json；发布后可用。

完整说明：仓库 docs/PROJECT-STATUS.md 与 docs/RELEASE.md
"@
Set-Content -Path (Join-Path $stage 'README.txt') -Value $readme -Encoding utf8

$zip = Join-Path $root "build\mise-gui-go-$version-portable.zip"
if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $zip -CompressionLevel Optimal

$size = [math]::Round((Get-Item $zip).Length / 1MB, 1)
"portable package: $zip ($size MB)"
Get-ChildItem $stage | ForEach-Object { "  " + $_.Name }

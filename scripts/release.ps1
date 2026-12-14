# 构建并发布一个版本到 Gitee 发行版。
#
# 本地无证书冒烟（会生成未签名产物，不要上传）：
#   pwsh -File scripts/release.ps1 -NoPublish -AllowUnsigned
#
# 正式发布需要这些环境变量（或对应的参数）：
#   GITEE_TOKEN                       Gitee 私人令牌，能写仓库发行版
#   MYGO_UPDATER_PRIVATE_KEY          更新私钥内容；未设置时读取
#                                     %APPDATA%\mygo\update-keys\mygo-update.key
#   WINDOWS_CERTIFICATE_FILE          .pfx 代码签名证书路径
#   MYGO_WINDOWS_CERTIFICATE_PASSWORD 证书密码
#
# 脚本会临时把 windows.certificate 写入 mygo.json，构建后恢复；它不提交任何密钥。

param(
    [string]$Owner = 'Skiray',
    [string]$Repo = 'mise-gui-go',
    [string]$Token = $env:GITEE_TOKEN,
    [string]$CertificatePath = $env:WINDOWS_CERTIFICATE_FILE,
    [string]$CertificatePassword = $env:MYGO_WINDOWS_CERTIFICATE_PASSWORD,
    [string]$UpdaterKeyPath = '',
    [switch]$NoPublish,
    [switch]$AllowUnsigned,
    [switch]$SkipTests
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

function Invoke-Checked {
    param([string]$Label, [scriptblock]$Action)
    & $Action
    if ($LASTEXITCODE -ne 0) { throw "$Label failed (exit $LASTEXITCODE)" }
}

$config = Get-Content (Join-Path $root 'mygo.json') -Raw | ConvertFrom-Json
$version = $config.version
if (-not $version) { throw 'mygo.json has no version' }
if (-not $config.updates -or -not $config.updates.publicKey -or -not $config.updates.url) {
    throw 'mygo.json 缺少 updates.publicKey / updates.url，构建不会生成更新文件'
}

$tag = "v$version"
$isPrerelease = $version.Contains('-')
if (-not $NoPublish -and -not $Token) { throw '发布需要 GITEE_TOKEN 或 -Token。' }

$versionSource = Get-Content (Join-Path $root 'version.go') -Raw
if ($versionSource -notmatch ('const version = "' + [regex]::Escape($version) + '"')) {
    throw "version.go 与 mygo.json 版本 $version 不一致"
}

if (-not $SkipTests) {
    Invoke-Checked 'go test ./...' { go test ./... }
    Invoke-Checked 'go tool mygo vet' { go tool mygo vet }
}

if (-not $env:MYGO_UPDATER_PRIVATE_KEY) {
    if (-not $UpdaterKeyPath) {
        $UpdaterKeyPath = Join-Path $env:APPDATA 'mygo\update-keys\mygo-update.key'
    }
    if (-not (Test-Path $UpdaterKeyPath)) {
        throw "更新私钥不存在：$UpdaterKeyPath。先运行 go tool mygo keygen，或设置 MYGO_UPDATER_PRIVATE_KEY。"
    }
    $env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content $UpdaterKeyPath -Raw).Trim()
}

$certPath = $null
if ($CertificatePath) {
    $certPath = (Resolve-Path $CertificatePath).Path
} elseif (-not $AllowUnsigned) {
    throw '发布需要 Windows 代码签名证书：设置 WINDOWS_CERTIFICATE_FILE 与 MYGO_WINDOWS_CERTIFICATE_PASSWORD；只做本地验证请加 -AllowUnsigned。'
}
if ($CertificatePassword) { $env:MYGO_WINDOWS_CERTIFICATE_PASSWORD = $CertificatePassword }

if (-not $certPath) {
    Write-Warning '未配置签名证书，产物未签名（仅用于本地验证，不要发布）。'
} else {
    Write-Host "Signing with $certPath"
}

$configPath = Join-Path $root 'mygo.json'
$backup = $null
try {
    if ($certPath) {
        $backup = Join-Path ([IO.Path]::GetTempPath()) ('mygo-' + [guid]::NewGuid().ToString('N') + '.json')
        Copy-Item $configPath $backup -Force
        $cfg = Get-Content $configPath -Raw | ConvertFrom-Json
        $windows = if ($cfg.PSObject.Properties.Name -contains 'windows') { $cfg.windows } else { [pscustomobject]@{} }
        $windows | Add-Member -NotePropertyName certificate -NotePropertyValue $certPath -Force
        $cfg | Add-Member -NotePropertyName windows -NotePropertyValue $windows -Force
        $cfg | ConvertTo-Json -Depth 10 | Set-Content $configPath -Encoding utf8
    }
    Invoke-Checked 'go tool mygo build' { go tool mygo build }
} finally {
    if ($backup -and (Test-Path $backup)) {
        Copy-Item $backup $configPath -Force
        Remove-Item $backup -Force
    }
}

$win = Join-Path $root 'build\windows-amd64'
$manifestPath = Join-Path $win 'update-windows-amd64.json'
$archivePath = Join-Path $win "mise-gui-go-$version-windows-amd64.tar.gz"
if (-not (Test-Path $manifestPath) -or -not (Test-Path $archivePath)) {
    throw '构建没有生成更新文件；检查 MYGO_UPDATER_PRIVATE_KEY 与 mygo.json 的 updates 配置。'
}
$manifest = Get-Content $manifestPath -Raw | ConvertFrom-Json
if ($manifest.version -ne $version) {
    throw "更新清单版本 $($manifest.version) 与 $version 不一致"
}

Invoke-Checked 'package-portable.ps1' {
    pwsh -NoProfile -File (Join-Path $root 'scripts\package-portable.ps1')
}

$assetFiles = @(
    (Join-Path $win 'mise-gui-go.exe'),
    (Join-Path $win "mise-gui-go-setup-$version-amd64.exe"),
    $archivePath,
    $manifestPath,
    (Join-Path $win 'install.ps1'),
    (Join-Path $root 'build\SHA256SUMS'),
    (Join-Path $root "build\mise-gui-go-$version-portable.zip")
)
$deltaFiles = @(Get-ChildItem $win -Filter '*.delta' -File -ErrorAction SilentlyContinue | ForEach-Object FullName)
if ($deltaFiles.Count -gt 0) { $assetFiles += $deltaFiles }
foreach ($p in $assetFiles) {
    if (-not (Test-Path $p)) { throw "缺少发布产物：$p" }
}
$assets = $assetFiles | ForEach-Object { Get-Item $_ }

Write-Host 'Release assets:'
$assets | ForEach-Object { Write-Host ("  {0} ({1} bytes)" -f $_.Name, $_.Length) }

if ($NoPublish) {
    Write-Host '跳过发布（-NoPublish）。'
    return
}
if (-not $Token) { throw '发布需要 GITEE_TOKEN 或 -Token。' }

function Get-ChangelogSection {
    param([string]$Version)
    $lines = Get-Content (Join-Path $root 'CHANGELOG.md')
    $pattern = '^##\s+\[?v?' + [regex]::Escape($Version) + '\]?(\s|$)'
    $start = -1
    for ($i = 0; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match $pattern) { $start = $i; break }
    }
    if ($start -lt 0) { return '' }
    $out = [System.Collections.Generic.List[string]]::new()
    for ($i = $start + 1; $i -lt $lines.Count; $i++) {
        if ($lines[$i] -match '^##\s') { break }
        $out.Add($lines[$i])
    }
    return ($out -join "`n").Trim()
}

$api = "https://gitee.com/api/v5/repos/$Owner/$Repo"
$tagEncoded = [uri]::EscapeDataString($tag)
$release = $null
try {
    $release = Invoke-RestMethod -Method Get -Uri "$api/releases/tags/$tagEncoded?access_token=$([uri]::EscapeDataString($Token))"
} catch {
    $status = $null
    try { $status = [int]$_.Exception.Response.StatusCode } catch {}
    if ($status -ne 404) { throw }
}

if ($null -eq $release) {
    $notes = Get-ChangelogSection -Version $version
    if (-not $notes) { $notes = "Release $version" }
    $sha = (& git -C $root rev-parse HEAD).Trim()
    if ($LASTEXITCODE -ne 0) { throw 'git rev-parse HEAD failed' }
    $body = @{
        access_token     = $Token
        tag_name         = $tag
        name             = "mise gui go $version"
        body             = $notes
        target_commitish = $sha
        prerelease       = $isPrerelease
    }
    $release = Invoke-RestMethod -Method Post -Uri "$api/releases" -Body $body
    Write-Host "Created Gitee release $tag"
} else {
    Write-Host "Using existing Gitee release $tag"
}

$existing = @{}
if ($release.assets) {
    foreach ($a in $release.assets) { $existing[$a.name] = $true }
}
foreach ($asset in $assets) {
    if ($existing.ContainsKey($asset.Name)) {
        Write-Warning "跳过已存在附件 $($asset.Name)（如需替换请先在 Gitee 发行版中删除）"
        continue
    }
    $form = @{
        access_token = $Token
        file         = Get-Item $asset.FullName
    }
    Invoke-RestMethod -Method Post -Uri "$api/releases/$($release.id)/attach_files" -Form $form | Out-Null
    Write-Host "Uploaded $($asset.Name)"
}
Write-Host "Published $tag → https://gitee.com/$Owner/$Repo/releases/tag/$tag"

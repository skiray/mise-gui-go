# 手工验收单实例：启动一次，再启动一次，第二次应立刻退出且进程数保持 1。
#
# 用法：先跑 go tool mygo build，然后
#   pwsh -File scripts/check-single-instance.ps1
# 脚本需要桌面会话，CI 的无窗口环境不适合使用。

param(
    [string]$Exe = (Join-Path (Split-Path -Parent $PSScriptRoot) 'build\windows-amd64\mise-gui-go.exe'),
    [int]$StartupSeconds = 5
)

$ErrorActionPreference = 'Stop'

if (-not (Test-Path $Exe)) { throw "没有找到 $Exe，先跑 go tool mygo build" }
$exePath = (Resolve-Path $Exe).Path
$name = (Get-Item $exePath).BaseName

$running = @(Get-Process -Name $name -ErrorAction SilentlyContinue)
if ($running.Count -gt 0) {
    throw "已有 $($running.Count) 个 $name 进程在运行，请先关闭后再验收"
}

$first = Start-Process -FilePath $exePath -PassThru
$second = $null
try {
    Start-Sleep -Seconds $StartupSeconds
    if ($first.HasExited) { throw "第一个实例启动后退出（exit $($first.ExitCode)）" }

    $second = Start-Process -FilePath $exePath -PassThru
    if (-not $second.WaitForExit(10000)) {
        throw '第二个实例 10 秒内没有退出'
    }
    if ($second.ExitCode -ne 0) {
        throw "第二个实例退出码是 $($second.ExitCode)，预期 0"
    }

    $count = @(Get-Process -Name $name -ErrorAction SilentlyContinue).Count
    if ($count -ne 1) { throw "进程数 = $count，预期 1" }
    Write-Host "OK：第二次启动已退出，进程数保持 1（PID $($first.Id)）"
} finally {
    if ($second -and -not $second.HasExited) { Stop-Process -Id $second.Id -Force -ErrorAction SilentlyContinue }
    if ($first -and -not $first.HasExited) { Stop-Process -Id $first.Id -Force -ErrorAction SilentlyContinue }
}

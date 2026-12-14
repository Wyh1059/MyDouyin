#Requires -Version 7.0
# 本地自编译（不是发布包）：GUI 子系统（不弹终端窗口）+ 内嵌图标资源
# （固定到任务栏后快捷方式也有图标）。发布构建请用 build-windows.ps1。
param(
    [string]$Out = 'build/mydouyin.exe',
    [switch]$NoIcon
)
$ErrorActionPreference = 'Stop'
$repo = Split-Path $PSScriptRoot
$arch = if ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq [Runtime.InteropServices.Architecture]::Arm64) { 'arm64' } else { 'amd64' }
if (-not $NoIcon) {
    $syso = Join-Path $repo "scripts/winres/rsrc_windows_$arch.syso"
    if (Test-Path $syso) {
        Copy-Item -Force $syso (Join-Path $repo "rsrc_windows_$arch.syso")
    } else {
        Write-Warning "missing $syso; building without the embedded icon"
    }
}
$outPath = if ([IO.Path]::IsPathRooted($Out)) { $Out } else { Join-Path $repo $Out }
New-Item -ItemType Directory -Force -Path (Split-Path $outPath) | Out-Null
Push-Location $repo
try {
    & go build -ldflags '-H=windowsgui' -o $outPath .
    if ($LASTEXITCODE -ne 0) { throw 'build failed' }
} finally { Pop-Location }
Write-Host "Built $outPath"
